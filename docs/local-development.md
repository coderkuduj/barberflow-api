# Local development setup

This guide walks through getting BarberFlow API running locally from a clean checkout.

## Prerequisites

- Go 1.27+
- Git
- Docker and Docker Compose (for PostgreSQL and Redis)
- make (optional; all targets can be run with `go` directly)

## 1. Clone the repository

```bash
git clone https://github.com/swalihu/barberflow-api.git
cd barberflow-api
git checkout develop
```

## 2. Configure the environment

```bash
cp .env.example .env
# Edit .env with local values. All defaults work with docker-compose.
```

`.env` is ignored by Git; `.env.example` is tracked and contains only dummy values.

## 3. Start local services

PostgreSQL and Redis run via Docker Compose:

```bash
docker compose up -d
```

Wait for both health checks to pass:

```bash
docker compose ps
```

Both `barberflow-postgres` and `barberflow-redis` should show `healthy`.

## 4. Build and run the API

Using Go directly:

```bash
go build -o bin/barberflow-api ./cmd/api
./bin/barberflow-api
```

Or with make (if installed):

```bash
make build
make run
```

The API listens on `:8080` (configurable via `HTTP_ADDR`).

## 5. Verify

```bash
curl -i http://localhost:8080/health/live
```

Expected response:

```json
{"status":"ok"}
```

## 6. Run checks

```bash
gofmt -l .
go vet ./...
go build ./...
go test ./...
```

`gofmt -l .` must print nothing (clean). `go vet`, `go build`, and `go test` must all exit 0.

## 7. Stop services

```bash
docker compose down
```

## Notes

- `AGENTS.md`, `task.md`, and `secure-reliable-coding/SKILL.md` are intentionally not tracked (see `.git/info/exclude`).
- Secrets are never committed. Use `.env.example` as the template and keep real values out of version control.
- Docker daemon must be running for Compose-based services.
