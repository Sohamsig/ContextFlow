package records

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositorySearchIntegration(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not configured; skipping PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	var sourceA, sourceB string
	err = pool.QueryRow(
		ctx,
		`INSERT INTO sources (name, type)
 VALUES ($1, $2)
 RETURNING id`,
		"Search Integration A "+suffix,
		"integration-test",
	).Scan(&sourceA)
	if err != nil {
		t.Fatalf("create first test source: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()

		_, cleanupErr := pool.Exec(
			cleanupCtx,
			`DELETE FROM sources WHERE id = $1::uuid`,
			sourceA,
		)
		if cleanupErr != nil {
			t.Errorf("clean up first integration test source: %v", cleanupErr)
		}

		if sourceB != "" {
			_, cleanupErr = pool.Exec(
				cleanupCtx,
				`DELETE FROM sources WHERE id = $1::uuid`,
				sourceB,
			)
			if cleanupErr != nil {
				t.Errorf("clean up second integration test source: %v", cleanupErr)
			}
		}
	})

	err = pool.QueryRow(
		ctx,
		`INSERT INTO sources (name, type)
 VALUES ($1, $2)
 RETURNING id`,
		"Search Integration B "+suffix,
		"integration-test",
	).Scan(&sourceB)
	if err != nil {
		t.Fatalf("create second test source: %v", err)
	}
	repo := NewRepository(pool)
	token := "ctxflowintegration" + suffix

	testRecords := []struct {
		sourceID    string
		externalID  string
		content     string
		contentType string
	}{
		{
			sourceID:    sourceA,
			externalID:  "integration-a1-" + suffix,
			content:     token + " payment gateway context",
			contentType: "article",
		},
		{
			sourceID:    sourceA,
			externalID:  "integration-a2-" + suffix,
			content:     token + " " + token + " " + token + " payment gateway",
			contentType: "article",
		},
		{
			sourceID:    sourceB,
			externalID:  "integration-b1-" + suffix,
			content:     token + " customer support context",
			contentType: "note",
		},
	}

	for _, item := range testRecords {
		_, err := repo.Upsert(
			ctx,
			item.sourceID,
			item.externalID,
			item.content,
			item.contentType,
			json.RawMessage(`{"test":true}`),
		)
		if err != nil {
			t.Fatalf("insert integration test record %s: %v", item.externalID, err)
		}
	}

	t.Run("search returns matching records with descending scores", func(t *testing.T) {
		t.Run("equal scores use deterministic ID ordering", func(t *testing.T) {
			tieToken := "ctxflowtie" + suffix
			identicalContent := tieToken + " identical ranking content"

			_, err := repo.Upsert(
				ctx,
				sourceA,
				"tie-a-"+suffix,
				identicalContent,
				"article",
				json.RawMessage(`{"test":true}`),
			)
			if err != nil {
				t.Fatalf("insert first tie record: %v", err)
			}

			_, err = repo.Upsert(
				ctx,
				sourceA,
				"tie-b-"+suffix,
				identicalContent,
				"article",
				json.RawMessage(`{"test":true}`),
			)
			if err != nil {
				t.Fatalf("insert second tie record: %v", err)
			}

			results, err := repo.Search(ctx, SearchParams{
				Query: tieToken,
			})
			if err != nil {
				t.Fatalf("search equal-score records: %v", err)
			}

			if len(results) != 2 {
				t.Fatalf("expected 2 equal-score results, got %d", len(results))
			}

			if results[0].Score != results[1].Score {
				t.Fatalf("expected equal scores, got %f and %f",
					results[0].Score, results[1].Score)
			}

			if results[0].ID > results[1].ID {
				t.Errorf("expected ascending ID order, got %s before %s",
					results[0].ID, results[1].ID)
			}
		})
		results, err := repo.Search(ctx, SearchParams{
			Query: token,
		})
		if err != nil {
			t.Fatalf("search records: %v", err)
		}

		if len(results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(results))
		}

		for i, result := range results {
			if result.Score <= 0 {
				t.Errorf("result %d has non-positive score: %f", i, result.Score)
			}

			if i > 0 && results[i-1].Score < result.Score {
				t.Errorf("results are not ordered by descending score")
			}
		}
	})

	t.Run("source filter", func(t *testing.T) {
		results, err := repo.Search(ctx, SearchParams{
			Query:    token,
			SourceID: sourceA,
		})
		if err != nil {
			t.Fatalf("search by source: %v", err)
		}

		if len(results) != 2 {
			t.Fatalf("expected 2 results for source A, got %d", len(results))
		}

		for _, result := range results {
			if result.SourceID != sourceA {
				t.Errorf("expected source %s, got %s", sourceA, result.SourceID)
			}
		}
	})

	t.Run("content type filter", func(t *testing.T) {
		results, err := repo.Search(ctx, SearchParams{
			Query:       token,
			ContentType: "article",
		})
		if err != nil {
			t.Fatalf("search by content type: %v", err)
		}

		if len(results) != 2 {
			t.Fatalf("expected 2 article results, got %d", len(results))
		}

		for _, result := range results {
			if result.ContentType != "article" {
				t.Errorf("expected article, got %s", result.ContentType)
			}
		}
	})

	t.Run("combined source and content type filters", func(t *testing.T) {
		results, err := repo.Search(ctx, SearchParams{
			Query:       token,
			SourceID:    sourceA,
			ContentType: "article",
		})
		if err != nil {
			t.Fatalf("search with combined filters: %v", err)
		}

		if len(results) != 2 {
			t.Fatalf("expected 2 matching records, got %d", len(results))
		}

		for _, result := range results {
			if result.SourceID != sourceA {
				t.Errorf("expected source %s, got %s", sourceA, result.SourceID)
			}

			if result.ContentType != "article" {
				t.Errorf("expected content type article, got %s", result.ContentType)
			}
		}
	})
	t.Run("combined filters return no results when filters match different records", func(t *testing.T) {
		sourceResults, err := repo.Search(ctx, SearchParams{
			Query:    token,
			SourceID: sourceA,
		})
		if err != nil {
			t.Fatalf("search by source before combining filters: %v", err)
		}
		if len(sourceResults) != 2 {
			t.Fatalf("expected 2 source-filtered results, got %d", len(sourceResults))
		}

		contentTypeResults, err := repo.Search(ctx, SearchParams{
			Query:       token,
			ContentType: "note",
		})
		if err != nil {
			t.Fatalf("search by content type before combining filters: %v", err)
		}
		if len(contentTypeResults) != 1 {
			t.Fatalf("expected 1 content-type-filtered result, got %d", len(contentTypeResults))
		}

		results, err := repo.Search(ctx, SearchParams{
			Query:       token,
			SourceID:    sourceA,
			ContentType: "note",
		})
		if err != nil {
			t.Fatalf("search with disjoint combined filters: %v", err)
		}

		if len(results) != 0 {
			t.Fatalf("expected 0 results for disjoint combined filters, got %d", len(results))
		}
	})
	t.Run("pagination", func(t *testing.T) {
		firstPage, err := repo.Search(ctx, SearchParams{
			Query: token,
			Limit: 1,
		})
		if err != nil {
			t.Fatalf("search first page: %v", err)
		}

		secondPage, err := repo.Search(ctx, SearchParams{
			Query:  token,
			Limit:  1,
			Offset: 1,
		})
		if err != nil {
			t.Fatalf("search second page: %v", err)
		}

		if len(firstPage) != 1 || len(secondPage) != 1 {
			t.Fatalf("expected one result per page; got %d and %d", len(firstPage), len(secondPage))
		}

		if firstPage[0].ID == secondPage[0].ID {
			t.Error("expected different records on consecutive pages")
		}
	})

	t.Run("no matching records", func(t *testing.T) {
		results, err := repo.Search(ctx, SearchParams{
			Query: token + "nomatch",
		})
		if err != nil {
			t.Fatalf("search for unmatched query: %v", err)
		}

		if len(results) != 0 {
			t.Fatalf("expected 0 results, got %d", len(results))
		}
	})
}
