# Context Retrieval API Specification



## 1. Overview



The Context Retrieval API provides a standardized interface for AI agents and applications to search context records stored in ContextFlow.



It builds on the existing Go, Chi, and PostgreSQL backend and defines how clients can retrieve relevant records using search queries, filters, and pagination.



**Status:** Implemented

**Milestone:** M3 - Context Retrieval Engine



## 2. API Endpoint



`GET /api/v1/records/search`



Searches stored context records and returns results ranked by relevance.



## 3. Query Parameters



| Parameter | Type | Required | Default | Description |

|---|---|---|---|---|

| `q` | string | Yes | - | Search query |

| `source_id` | UUID | No | - | Restricts results to a source |

| `content_type` | string | No | - | Filters by record content type |

| `limit` | integer | No | 20 | Maximum number of results |

| `offset` | integer | No | 0 | Number of results to skip |



### Validation Rules



- `q` must not be empty or whitespace-only.

- `source_id`, when provided, must be a valid UUID.

- `content_type`, when provided, must not exceed 100 characters.

- `limit` must be between 1 and 100.

- `offset` must be zero or greater.

- Invalid parameters return HTTP `400 Bad Request`.



## 4. Example Requests



### Basic search



`GET /api/v1/records/search?q=payment+gateway`



### Search with pagination



`GET /api/v1/records/search?q=payment+gateway&limit=20&offset=0`



### Search with source filter



`GET /api/v1/records/search?q=payment&source_id=SOURCE_UUID`



### Search with content type



`GET /api/v1/records/search?q=authentication&content_type=text`



## 5. Successful Response



**HTTP 200 OK**



```json

{

  "query": "payment gateway",

  "limit": 20,

  "offset": 0,

  "results": [

    {

      "id": "RECORD_UUID",

      "source_id": "SOURCE_UUID",

      "external_id": "document-123",

      "content": "The payment gateway handles transaction processing.",

      "content_type": "text",

      "metadata": {

        "category": "payments"

      },

      "score": 0.75

    }

  ]

}

```



### Response Fields



- `query`: Original search query.

- `limit`: Requested page size.

- `offset`: Requested pagination offset.

- `results`: Matching context records.

- `score`: Search relevance score returned by the retrieval engine.



The score is intended for ranking results, not as a probability or confidence percentage.



## 6. Error Responses



### Invalid request



**HTTP 400 Bad Request**



```json

{

  "error": "search query is required"

}

```



### Internal retrieval failure



**HTTP 500 Internal Server Error**



```json

{

  "error": "failed to search context records"

}

```



Error responses must not expose database credentials, SQL statements, or internal implementation details.



## 7. Search and Ranking Strategy

The retrieval implementation uses PostgreSQL Full-Text Search.

Implemented components:

- `tsvector` generated column for searchable record content.
- GIN index on the search vector.
- `websearch_to_tsquery` to interpret search input.
- `ts_rank` to calculate relevance scores.
- PostgreSQL's `simple` text-search configuration.

Search operates on the record's `content` field. Metadata is returned in matching records but is not included in the search query.

The relevance score is a ranking signal used to order results. It is not a probability or confidence percentage.

## 8. Pagination and Ordering

The implemented pagination behavior is:

- Default page size: 20 records.
- Maximum page size: 100 records.
- Minimum page size: 1 record.
- Default offset: 0.
- Negative offsets are rejected.
- Results are ordered by relevance score descending.
- Record ID ascending provides deterministic ordering when scores are equal.

The API returns an empty `results` array when no records match.

## 9. Implementation Status

The Context Retrieval Engine implementation includes:

**Implemented:**

- API endpoint and request contract.
- Query parameter validation.
- PostgreSQL full-text search migration.
- Generated search vector and GIN index.
- Repository search implementation.
- Relevance ranking and filtering.
- Pagination and deterministic ordering.
- HTTP search handler.
- Integration and reliability tests.
- Automated CI checks.

**Outside the current retrieval scope:**

- Searching record metadata.
- Semantic or vector search.
- Permission-aware retrieval and enterprise RBAC.
- External data-source connectors.
- Ingestion pipelines and background workers.

These capabilities should not be considered implemented by the current retrieval engine.

## 10. Implementation Roadmap

| Milestone | Deliverable | Status |
|---|---|---|
| M3.1 | Retrieval API design and contracts | Completed |
| M3.2 | PostgreSQL full-text search migration | Completed |
| M3.3 | Context retrieval repository | Completed |
| M3.4 | Context search API handler | Completed |
| M3.5 | Retrieval testing and reliability | Completed |
| M3.6 | Documentation and release | In progress |
| M3.7 | GitHub Actions CI and branch protection | Completed |

---

**Design principle:** Define the retrieval contract first, then implement the storage, ranking, and API layers independently.
