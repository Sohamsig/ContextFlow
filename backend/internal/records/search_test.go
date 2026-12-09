package records

import (
	"strings"
	"testing"
)

func TestValidateSearchParams(t *testing.T) {
	validUUID := "97abb98c-b761-46e0-915f-204e13a55b83"

	tests := []struct {
		name      string
		params    SearchParams
		wantErr   bool
		wantLimit int
	}{
		{
			name:      "valid query with defaults",
			params:    SearchParams{Query: " payment gateway "},
			wantLimit: defaultSearchLimit,
		},
		{
			name:    "empty query",
			params:  SearchParams{Query: "   "},
			wantErr: true,
		},
		{
			name:    "invalid source UUID",
			params:  SearchParams{Query: "payment", SourceID: "invalid"},
			wantErr: true,
		},
		{
			name: "valid source UUID",
			params: SearchParams{
				Query:    "payment",
				SourceID: validUUID,
			},
			wantLimit: defaultSearchLimit,
		},
		{
			name: "content type at maximum length",
			params: SearchParams{
				Query:       "payment",
				ContentType: strings.Repeat("a", 100),
			},
			wantLimit: defaultSearchLimit,
		},
		{
			name: "content type exceeds maximum length",
			params: SearchParams{
				Query:       "payment",
				ContentType: strings.Repeat("a", 101),
			},
			wantErr: true,
		},
		{
			name: "unicode content type at maximum length",
			params: SearchParams{
				Query:       "payment",
				ContentType: strings.Repeat("\u754c", 100),
			},
			wantLimit: defaultSearchLimit,
		},
		{
			name: "unicode content type exceeds maximum length",
			params: SearchParams{
				Query:       "payment",
				ContentType: strings.Repeat("\u754c", 101),
			},
			wantErr: true,
		},
		{
			name: "minimum valid limit",
			params: SearchParams{
				Query: "payment",
				Limit: 1,
			},
			wantLimit: 1,
		},
		{
			name: "maximum valid limit",
			params: SearchParams{
				Query: "payment",
				Limit: 100,
			},
			wantLimit: 100,
		},
		{
			name: "limit exceeds maximum",
			params: SearchParams{
				Query: "payment",
				Limit: 101,
			},
			wantErr: true,
		},
		{
			name: "negative limit",
			params: SearchParams{
				Query: "payment",
				Limit: -1,
			},
			wantErr: true,
		},
		{
			name: "negative offset",
			params: SearchParams{
				Query:  "payment",
				Offset: -1,
			},
			wantErr: true,
		},
		{
			name: "valid pagination",
			params: SearchParams{
				Query:  "payment",
				Limit:  25,
				Offset: 50,
			},
			wantLimit: 25,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			params := test.params

			err := validateSearchParams(&params)

			if (err != nil) != test.wantErr {
				t.Fatalf("expected error: %v, got: %v", test.wantErr, err)
			}

			if err == nil && params.Limit != test.wantLimit {
				t.Errorf("expected limit %d, got %d", test.wantLimit, params.Limit)
			}
		})
	}
}
