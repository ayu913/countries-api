# Countries Search API (Golang + Fiber) 🚀

Lightweight REST service that returns country metadata using the public Rest Countries API with a custom in-memory cache.

---

## Quick start

### Run the service

**Non-Docker (local development):**

```bash
go run ./cmd/server
```

Server listens on `http://localhost:8000`

Example request:

```bash
curl -s "http://localhost:8000/api/countries/search?name=India" | jq
```

**With Docker:**

```bash
docker build -t countries-api:local .
docker run -d --name countries-api-local -p 8000:8000 countries-api:local
curl -s "http://localhost:8000/api/countries/search?name=India" | jq
```

---

### Run tests (with coverage)

```bash
go test ./... -race -coverprofile=coverage.out && go tool cover -func coverage.out
```

Generate HTML coverage report:

```bash
go test ./... -coverprofile=coverage.out && go tool cover -html coverage.out -o coverage.html
```

Open `coverage.html` in your browser to view detailed coverage.

**Coverage requirement:** >= 90% (CI enforces this) — **Current: 95.9% overall, 100% for all packages**

---

## Architecture

- **Transport:** `internal/handlers` — HTTP request/response handling
- **Service:** `internal/service` — business logic (cache-first strategy)
- **Cache:** `internal/cache` — thread-safe in-memory cache
- **Client:** `internal/client` — REST Countries API calls
- **Routes:** `internal/routes` — centralized route registration
- **Helpers:** `internal/helpers`, `internal/utils`, `internal/constants` — reusable utilities

---

## Key features

- GET `/api/countries/search?name={name}`
- Custom in-memory cache (thread-safe)
- Context-aware HTTP client with timeouts
- Graceful shutdown
- Unit tests with race detection
- Generated mocks for easy testing


