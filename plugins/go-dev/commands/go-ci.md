---
description: Generate or update a GitHub Actions CI workflow for a Go module (test, race, vet, vuln). Use when adding CI to a Go project.
argument-hint: "[race] [govulncheck] [golangci-lint]"
---

Create or update Go CI for: **$ARGUMENTS**

## Instructions

1. Detect module path, Go version from `go.mod`, and existing workflows.
2. Produce a workflow that at minimum: checkout, setup-go with cache, `gofmt` check or equivalent, `go test ./...`, and optionally `-race` / `govulncheck` / lint when requested and available.
3. Prefer official `actions/setup-go`; pin action majors reasonably.
4. Do not invent private runners or deploy jobs unless asked.
5. Align with skill `go-ci-cd` and mention `go-quality-gates` for local parity.

## Deliver

- Workflow file path and triggers
- Jobs/steps summary
- How to run the same checks locally
- Tools assumed vs optional
