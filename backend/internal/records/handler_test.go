package records

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeRecordRepository struct {
	searchResults []SearchResult
	searchParams  SearchParams
	searchErr     error
}

func (f *fakeRecordRepository) Upsert(
	ctx context.Context,
	sourceID string,
	externalID string,
	content string,
	contentType string,
	metadata json.RawMessage,
) (*Record, error) {
	return nil, nil
}

func (f *fakeRecordRepository) GetByExternalID(
	ctx context.Context,
	sourceID string,
	externalID string,
) (*Record, error) {
	return nil, nil
}

func (f *fakeRecordRepository) Search(
	ctx context.Context,
	params SearchParams,
) ([]SearchResult, error) {
	f.searchParams = params

	if f.searchErr != nil {
		return nil, f.searchErr
	}

	return f.searchResults, nil
}

func newTestRouterWithRepository(repo recordRepository) http.Handler {
	router := chi.NewRouter()
	handler := NewHandler(repo)
	handler.RegisterRoutes(router)
	return router
}

func newTestRouter() http.Handler {
	return newTestRouterWithRepository(nil)
}

func TestSearchHandler(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		searchErr  error
		wantStatus int
		wantError  string
	}{
		{
			name:       "zero limit",
			query:      "?q=payment&limit=0",
			wantStatus: http.StatusBadRequest,
			wantError:  "limit must be between 1 and 100",
		},
		{
			name:       "successful search",
			query:      "?q=payment",
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing query",
			query:      "",
			wantStatus: http.StatusBadRequest,
			wantError:  "search query is required",
		},
		{
			name:       "invalid source ID",
			query:      "?q=payment&source_id=invalid",
			wantStatus: http.StatusBadRequest,
			wantError:  "source_id must be a valid UUID",
		},
		{
			name:       "invalid limit",
			query:      "?q=payment&limit=abc",
			wantStatus: http.StatusBadRequest,
			wantError:  "limit must be a valid integer",
		},
		{
			name:       "limit exceeds maximum",
			query:      "?q=payment&limit=101",
			wantStatus: http.StatusBadRequest,
			wantError:  "limit must be between 1 and 100",
		},
		{
			name:       "negative offset",
			query:      "?q=payment&offset=-1",
			wantStatus: http.StatusBadRequest,
			wantError:  "offset must be zero or greater",
		},
		{
			name:       "repository failure",
			query:      "?q=payment",
			searchErr:  errors.New("database credentials must not leak"),
			wantStatus: http.StatusInternalServerError,
			wantError:  "failed to search context records",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeRecordRepository{
				searchResults: []SearchResult{},
				searchErr:     test.searchErr,
			}

			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/records/search"+test.query,
				nil,
			)

			response := httptest.NewRecorder()

			newTestRouterWithRepository(repo).ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf(
					"expected status %d, got %d; body: %s",
					test.wantStatus,
					response.Code,
					response.Body.String(),
				)
			}

			if test.wantError != "" {
				var body map[string]string

				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode error response: %v", err)
				}

				if body["error"] != test.wantError {
					t.Errorf(
						"expected error %q, got %q",
						test.wantError,
						body["error"],
					)
				}

				if strings.Contains(response.Body.String(), "database credentials") {
					t.Error("internal repository error leaked into response")
				}
			}

			if test.wantStatus == http.StatusOK {
				if repo.searchParams.Limit != defaultSearchLimit {
					t.Errorf(
						"expected default limit %d, got %d",
						defaultSearchLimit,
						repo.searchParams.Limit,
					)
				}

				if repo.searchParams.Offset != 0 {
					t.Errorf(
						"expected offset 0, got %d",
						repo.searchParams.Offset,
					)
				}

				if response.Header().Get("Content-Type") != "application/json" {
					t.Error("expected application/json content type")
				}
			}
		})
	}
}

func TestSearchHandlerReturnsResultsAndFilters(t *testing.T) {
	expectedResults := []SearchResult{
		{
			Content: "Payment gateway transaction processing",
			Score:   0.75,
		},
	}

	repo := &fakeRecordRepository{
		searchResults: expectedResults,
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/records/search?q=payment&content_type=text&limit=10&offset=5",
		nil,
	)

	response := httptest.NewRecorder()

	newTestRouterWithRepository(repo).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}

	if repo.searchParams.Query != "payment" {
		t.Errorf(
			"expected query payment, got %q",
			repo.searchParams.Query,
		)
	}

	if repo.searchParams.ContentType != "text" {
		t.Errorf(
			"expected content type text, got %q",
			repo.searchParams.ContentType,
		)
	}

	if repo.searchParams.Limit != 10 {
		t.Errorf(
			"expected limit 10, got %d",
			repo.searchParams.Limit,
		)
	}

	if repo.searchParams.Offset != 5 {
		t.Errorf(
			"expected offset 5, got %d",
			repo.searchParams.Offset,
		)
	}

	var body searchResponse

	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode search response: %v", err)
	}

	if body.Query != "payment" {
		t.Errorf(
			"expected response query payment, got %q",
			body.Query,
		)
	}

	if body.Limit != 10 {
		t.Errorf("expected response limit 10, got %d", body.Limit)
	}

	if body.Offset != 5 {
		t.Errorf("expected response offset 5, got %d", body.Offset)
	}

	if len(body.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(body.Results))
	}

	if body.Results[0].Content != expectedResults[0].Content {
		t.Errorf(
			"unexpected result content: %q",
			body.Results[0].Content,
		)
	}

	if body.Results[0].Score != expectedResults[0].Score {
		t.Errorf(
			"expected score %f, got %f",
			expectedResults[0].Score,
			body.Results[0].Score,
		)
	}
}

func TestSearchHandlerReturnsEmptyArrayWhenNoResults(t *testing.T) {
	repo := &fakeRecordRepository{
		searchResults: nil,
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/records/search?q=payment",
		nil,
	)

	response := httptest.NewRecorder()

	newTestRouterWithRepository(repo).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}

	var body map[string]json.RawMessage

	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode search response: %v", err)
	}

	if string(body["results"]) != "[]" {
		t.Errorf(
			"expected results to be [], got %s",
			body["results"],
		)
	}
}

func TestUpsertRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name       string
		sourceID   string
		body       string
		wantStatus int
	}{
		{
			name:       "invalid source ID",
			sourceID:   "not-a-uuid",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed JSON",
			sourceID:   "97abb98c-b761-46e0-915f-204e13a55b83",
			body:       `{"external_id":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unknown field",
			sourceID:   "97abb98c-b761-46e0-915f-204e13a55b83",
			body:       `{"external_id":"note-1","content":"hello","unexpected":true}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing external ID",
			sourceID:   "97abb98c-b761-46e0-915f-204e13a55b83",
			body:       `{"content":"hello"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing content",
			sourceID:   "97abb98c-b761-46e0-915f-204e13a55b83",
			body:       `{"external_id":"note-1"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "metadata must be a JSON object",
			sourceID:   "97abb98c-b761-46e0-915f-204e13a55b83",
			body:       `{"external_id":"note-1","content":"hello","metadata":[]}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "metadata must be valid JSON",
			sourceID:   "97abb98c-b761-46e0-915f-204e13a55b83",
			body:       `{"external_id":"note-1","content":"hello","metadata":"invalid"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/sources/"+test.sourceID+"/records",
				strings.NewReader(test.body),
			)

			response := httptest.NewRecorder()

			newTestRouter().ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf(
					"expected status %d, got %d; body: %s",
					test.wantStatus,
					response.Code,
					response.Body.String(),
				)
			}
		})
	}
}
