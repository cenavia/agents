---
description: Add authentication and authorization to a Go HTTP/gRPC service following project conventions. Use when introducing JWT/OIDC or hardening route access.
argument-hint: "<auth mechanism and protected routes>"
---

Add authentication/authorization for: **$ARGUMENTS**

## Instructions

1. Detect existing auth middleware, user context helpers, and router setup.
2. Prefer standards already in the repo; for greenfield, propose JWT/OIDC with clear public vs protected routes.
3. Wire middleware at the composition root; keep handlers free of crypto details.
4. Never hardcode secrets — use env/config placeholders; document required variables.
5. Add tests for unauthorized (401), forbidden (403), and happy-path authorized cases.
6. Load skills `go-authentication`, `go-api-security`, and `go-secrets` as needed.

## Deliver

- Route matrix (public/protected)
- Config/env keys required
- Test commands run and observed results
- Residual risks (token storage, refresh, admin roles)
