---
description: Add a Go feature that matches existing project conventions (handlers, domain, tests). Use when extending an existing Go service.
argument-hint: "<entity> fields and endpoints"
---

Add the following feature to the current Go project: **$ARGUMENTS**

## Instructions

1. **Inspect** an existing resource (handlers, packages, tests, OpenAPI) and mirror its conventions — do not invent a parallel style.
2. **Design** the smallest change: transport + domain/storage + tests; update OpenAPI if the project keeps a contract.
3. **Implement** through existing package seams (`internal/...`, `cmd/...`). Prefer stdlib patterns already in the repo; do not switch Gin ↔ net/http without justification.
4. **Test** with table-driven unit tests and any integration style already used. Run focused `go test` for touched packages.
5. **Report** files changed, how to call the new endpoints, and residual risks (auth, persistence, migrations).

## Ground rules

- No commits, push, or destructive migrations without authorization.
- Do not add frameworks or ORMs unless the project already uses them.
- If conventions are unclear, ask one focused question before writing.
