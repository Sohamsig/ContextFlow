package records

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const defaultSearchLimit = 20
const maxSearchLimit = 100
const maxContentTypeLength = 100

type SearchParams struct {
	Query       string
	SourceID    string
	ContentType string
	Limit       int
	Offset      int
}

type SearchResult struct {
	ID          string          `json:"id"`
	SourceID    string          `json:"source_id"`
	ExternalID  string          `json:"external_id"`
	Content     string          `json:"content"`
	ContentType string          `json:"content_type"`
	Metadata    json.RawMessage `json:"metadata"`
	Score       float32         `json:"score"`
}

func validateSearchParams(params *SearchParams) error {
	params.Query = strings.TrimSpace(params.Query)
	params.SourceID = strings.TrimSpace(params.SourceID)
	params.ContentType = strings.TrimSpace(params.ContentType)

	if params.Query == "" {
		return fmt.Errorf("search query must not be empty")
	}

	if params.SourceID != "" && !isUUID(params.SourceID) {
		return fmt.Errorf("source_id must be a valid UUID")
	}

	if utf8.RuneCountInString(params.ContentType) > maxContentTypeLength {
		return fmt.Errorf("content_type must not exceed 100 characters")
	}

	if params.Limit == 0 {
		params.Limit = defaultSearchLimit
	}

	if params.Limit < 1 || params.Limit > maxSearchLimit {
		return fmt.Errorf("limit must be between 1 and 100")
	}

	if params.Offset < 0 {
		return fmt.Errorf("offset must be zero or greater")
	}

	return nil
}

func (r *Repository) Search(
	ctx context.Context,
	params SearchParams,
) ([]SearchResult, error) {
	if err := validateSearchParams(&params); err != nil {
		return nil, err
	}

	var sourceID any
	if params.SourceID != "" {
		sourceID = params.SourceID
	}

	var contentType any
	if params.ContentType != "" {
		contentType = params.ContentType
	}

	const query = `
WITH search_query AS (
SELECT websearch_to_tsquery('simple', $1) AS query
)
SELECT
cr.id,
cr.source_id,
cr.external_id,
cr.content,
cr.content_type,
cr.metadata,
ts_rank(cr.search_vector, sq.query) AS score
FROM context_records cr
CROSS JOIN search_query sq
WHERE
cr.search_vector @@ sq.query
AND ($2::uuid IS NULL OR cr.source_id = $2::uuid)
AND ($3::text IS NULL OR cr.content_type = $3::text)
ORDER BY score DESC, cr.id ASC
LIMIT $4 OFFSET $5
`

	rows, err := r.pool.Query(
		ctx,
		query,
		params.Query,
		sourceID,
		contentType,
		params.Limit,
		params.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("search context records: %w", err)
	}
	defer rows.Close()

	results := make([]SearchResult, 0)

	for rows.Next() {
		var result SearchResult
		var metadata []byte

		if err := rows.Scan(
			&result.ID,
			&result.SourceID,
			&result.ExternalID,
			&result.Content,
			&result.ContentType,
			&metadata,
			&result.Score,
		); err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}

		result.Metadata = json.RawMessage(metadata)
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return results, nil
}
