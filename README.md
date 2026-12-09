# ContextFlow

**Open-source enterprise context infrastructure for AI applications.**

Connect your data. Govern your knowledge. Power your AI.

ContextFlow aims to connect enterprise data sources, ingest and organize information, enforce access policies, and provide reliable context to AI applications.

> **Project status:** Backend foundation, context data storage, and PostgreSQL full-text retrieval are implemented. Connectors, ingestion pipelines, governance, and frontend capabilities remain future work.

## Vision

AI applications need more than raw data. They need reliable, structured, permission-aware context.

ContextFlow is being designed to provide:

- Data source connectors.
- Reliable ingestion and processing.
- Context storage and metadata management.
- Access control and governance.
- Context retrieval APIs.
- Pipeline monitoring and observability.

These are project goals. Not all capabilities are implemented yet.

## Architecture

### Intended architecture

```text
External Data Sources
        |
        v
Connector Framework
        |
        v
Ingestion and Processing Engine
        |
        v
Context Storage
        |
        v
Governance and Access Control
        |
        v
Context Retrieval API
        |
        v
AI Applications and Agents
```

### Implemented backend foundation

```text
AI Applications and Agents
          |
          v
     Go HTTP API (Chi)
          |
          v
  Source and Record APIs
          |
          v
 Context Retrieval Repository
          |
          v
 PostgreSQL Full-Text Search
   (tsvector + GIN + ts_rank)
          |
          v
      PostgreSQL 17
```

The implemented backend uses Go, Chi, pgx/pgxpool, and PostgreSQL. Database migrations run during API startup. Context retrieval supports ranked full-text search, source and content-type filters, and pagination.

## Technology Stack

| Component | Technology |
|---|---|
| Backend | Go |
| HTTP router | Chi |
| Database | PostgreSQL 17 |
| Database driver | pgx v5 |
| Connection pooling | pgxpool |
| Local infrastructure | Docker |
| Container orchestration | Docker Compose |
| Frontend | Planned: React and TypeScript |

## Repository Structure

```text
ContextFlow/
|-- backend/
|   |-- cmd/
|   |   `-- server/
|   |       `-- main.go
|   |-- internal/
|   |   |-- config/
|   |   |   `-- config.go
|   |   |-- database/
|   |   |   |-- migrations.go
|   |   |   `-- postgres.go
|   |   |-- records/
|   |   |   |-- handler.go
|   |   |   |-- handler_test.go
|   |   |   |-- repository.go
|   |   |   |-- search.go
|   |   |   |-- search_integration_test.go
|   |   |   `-- search_test.go
|   |   `-- sources/
|   |       |-- handler.go
|   |       `-- repository.go
|   |-- migrations/
|   |   |-- 000001_create_sources_and_context_records.down.sql
|   |   |-- 000001_create_sources_and_context_records.up.sql
|   |   |-- 000002_add_context_search.down.sql
|   |   `-- 000002_add_context_search.up.sql
|   |-- go.mod
|   `-- go.sum
|-- docs/
|-- .env.example
|-- .gitignore
|-- docker-compose.yml
|-- LICENSE
`-- README.md
```
## Getting Started

### Prerequisites

- Go 1.26.4 or a compatible toolchain.
- Docker Desktop.
- Docker Compose.

### 1. Clone the repository

```powershell
git clone https://github.com/Sohamsig/ContextFlow.git
Set-Location .\ContextFlow
```

### 2. Configure environment variables

Create your local environment file:

```powershell
Copy-Item .env.example .env
```

Update the placeholder password in `.env` with a local development password.

Keep `.env` private. Never commit real credentials.

### 3. Start PostgreSQL

```powershell
docker compose up -d
```

Check the database container:

```powershell
docker compose ps
```

PostgreSQL uses a persistent Docker volume and a container health check.

### 4. Configure the Go backend

Set `DATABASE_URL` in the PowerShell terminal where you will run the API.

Replace `YOUR_PASSWORD` with the same password configured in `.env`.

```powershell
$env:DATABASE_URL = "postgres://contextflow:YOUR_PASSWORD@127.0.0.1:55432/contextflow?sslmode=disable"
```

The current Go configuration reads `DATABASE_URL` from the process environment. It does not automatically load `.env`.

### 5. Start the API

```powershell
Set-Location .\backend
go run .\cmd\server
```

The server listens on port `8081`.

### 6. Check API health

Open another PowerShell terminal:

```powershell
Invoke-RestMethod http://localhost:8081/api/v1/health
```

The health endpoint reports:

- Service status.
- Service name and version.
- Database connectivity.
- UTC timestamp.

The endpoint returns HTTP 200 when the database is reachable and HTTP 503 when the database check fails.

## API

The ContextFlow API exposes health, source management, context record, and retrieval endpoints.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/health` | Check API and database health |
| POST | `/api/v1/sources` | Create a source |
| GET | `/api/v1/sources` | List sources |
| GET | `/api/v1/sources/{sourceID}` | Get a source |
| POST | `/api/v1/sources/{sourceID}/records` | Create or update a context record |
| GET | `/api/v1/sources/{sourceID}/records?external_id={externalID}` | Get a context record by external ID |
| GET | `/api/v1/records/search` | Search context records by relevance |

### Health Check

`GET /api/v1/health`

Checks PostgreSQL connectivity using the configured connection pool.

Returns HTTP `200 OK` when the database is reachable and HTTP `503 Service Unavailable` when the database check fails.

Example healthy response:

```json
{
  "status": "healthy",
  "service": "contextflow",
  "version": "0.1.0",
  "database": "connected",
  "timestamp": "2026-11-06T12:00:00Z"
}
```

The timestamp above is illustrative.

### Context Search

`GET /api/v1/records/search`

Searches record content using PostgreSQL full-text search and returns relevance-ranked results.

Query parameters:

| Parameter | Required | Default | Description |
|---|---|---|---|
| `q` | Yes | — | Search query; cannot be empty |
| `source_id` | No | — | Filter by source UUID |
| `content_type` | No | — | Filter by content type (maximum 100 Unicode code points) |
| `limit` | No | `20` | Result count, from 1 to 100 |
| `offset` | No | `0` | Number of results to skip; must be non-negative |

Example PowerShell request:

```powershell
Invoke-RestMethod -Uri "http://localhost:8081/api/v1/records/search?q=payment+gateway&limit=20&offset=0"
```

Search results are ordered by relevance score descending, with record ID ascending as a deterministic tie-breaker. The score is a ranking signal, not a probability.

See [Context Retrieval API](docs/context-retrieval-api.md) for the full request contract, response schema, validation rules, and search implementation details.

## Engineering Principles

The project is being developed around these reliability principles:

- Explicit configuration.
- Environment-based secret management.
- Bounded database connection pools.
- Context-aware operations and timeouts.
- Idempotent ingestion.
- Checkpoint advancement after successful destination commits.
- Recoverable processing and observable failures.

These are engineering goals; the complete ingestion and recovery mechanisms are not implemented yet.

## Development Status

| Component | Status |
|---|---|
| Git repository and Go module | Initialized |
| Configuration package | Implemented |
| PostgreSQL connection pool | Implemented |
| Chi HTTP router | Implemented |
| Health endpoint | Implemented |
| PostgreSQL Docker service | Configured |
| Automated tests | Implemented |
| Database migrations | Implemented |
| Data connector framework | Planned |
| Ingestion workers and checkpoints | Planned |
| Context retrieval API | Implemented |
| Governance and RBAC | Planned |
| React dashboard | Planned |
| Metrics and distributed tracing | Planned |

## Security

- Never commit `.env` or real credentials.
- Use `.env.example` for placeholder configuration.
- Use secure database authentication and TLS in deployed environments.
- Enforce authorization before exposing enterprise context.
- Avoid logging sensitive records or credentials.

The current configuration is for local development, not production deployment.

## Roadmap

### Completed

- Backend foundation with Go, Chi, and PostgreSQL.
- Database migrations and context record storage.
- Context retrieval API with PostgreSQL full-text search.
- Automated backend tests and GitHub Actions CI.
- Retrieval documentation and API contracts.

### Planned

- External data-source connectors.
- Reliable ingestion workers, retries, and checkpoints.
- Permission-aware retrieval and enterprise RBAC.
- Pipeline monitoring and React dashboard.
- Metrics, distributed tracing, and deployment infrastructure.

The completed items describe implemented capabilities. Planned items represent future development, not existing functionality.

## Contributing

Contributions, bug reports, and technical discussions are welcome.

Please open an issue before making significant architectural changes.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).

## Database Migration Workflow

```mermaid
flowchart TD
    A([Start API]) --> B[Create schema_migrations]
    B --> C[Read migration files]
    C --> D[Sort migration files]
    D --> E{Version already applied?}
    E -->|Yes| F[Skip migration]
    E -->|No| G[Begin transaction]
    G --> H[Execute SQL]
    H --> I[Record version]
    I --> J[Commit]
    F --> K([Continue startup])
    J --> K
```
