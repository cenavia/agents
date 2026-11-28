---
description: Scaffold a new Go service from the plugin Gin or net/http starters. Use when starting a new Go API or microservice.
argument-hint: "<service-name> [gin|stdlib] [options]"
---

Scaffold a new Go project with these specifications: **$ARGUMENTS**

## 1. Gather requirements (ask if missing)

- Service name and Go module path
- HTTP stack: `gin` (default for new REST) or `stdlib` (`net/http`)
- Need OpenAPI contract copy? (default yes)
- Optional later: auth, PostgreSQL, observability (do not implement unless asked)

## 2. Copy starter

1. Read `framework/README.md` and copy `framework/gin/` or `framework/stdlib/` into an **authorized** new directory.
2. Update `go.mod` module path to the agreed path.
3. Keep package seams: `cmd/api` (composition), `internal/httpapi` (transport), `internal/tasks` (domain/storage example).

## 3. Verify locally

```bash
go mod tidy          # gin requires network for deps
gofmt -w .
go test ./...
go test -race ./...  # when race toolchain available
go run ./cmd/api
```

Smoke checks:

- `GET /healthz`
- `POST /api/v1/tasks` with JSON `{"title":"..."}`

## 4. Deliver

Show a summary table of created paths, how to run, and that starters are **in-memory examples** — not production-ready (no auth, durable DB, or rate limits). Do not commit, push, or expose publicly without authorization.
