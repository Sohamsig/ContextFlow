# Context Retrieval API Specification



## 1. Overview



The Context Retrieval API provides a standardized interface for AI agents and applications to search context records stored in ContextFlow.



It builds on the existing Go, Chi, and PostgreSQL backend and defines how clients can retrieve relevant records using search queries, filters, and pagination.



**Status:** Proposed - M3.1

**Milestone:** Context Retrieval Engine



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



The initial retrieval implementation is planned to use PostgreSQL Full-Text Search.



Proposed components:



- `tsvector` for indexed searchable content.

- GIN index for efficient text search.

- `websearch_to_tsquery` for interpreting user search input.

- `ts_rank` for relevance scoring.



The initial search configuration will use PostgreSQL's `simple` text-search configuration.



Search will initially operate on the record's `content` field. Metadata search is outside the initial implementation scope.



## 8. Pagination and Ordering



- Default page size: 20 records.

- Maximum page size: 100 records.

- Default offset: 0.

- Results will be ordered by relevance score.

- A deterministic secondary ordering will be used when relevance scores are equal.



## 9. Scope of M3.1



This milestone establishes the API contract only.



**Included:**

- Endpoint definition.

- Query parameter definitions.

- Validation rules.

- Response schema.

- Error response structure.

- Pagination behavior.

- Proposed search architecture.



**Not included:**

- Database migrations.

- PostgreSQL search indexes.

- Retrieval SQL queries.

- Repository implementation.

- HTTP search handler.

- Search performance optimization.



These will be implemented in subsequent M3 milestones.



## 10. Implementation Roadmap



| Milestone | Deliverable |

|---|---|

| M3.1 | Retrieval API design and contracts |

| M3.2 | PostgreSQL full-text search migration |

| M3.3 | Context retrieval repository |

| M3.4 | Context search API handler |

| M3.5 | Retrieval testing and reliability |

| M3.6 | Documentation and release |



---



**Design principle:** Define the retrieval contract first, then implement the storage, ranking, and API layers independently.
