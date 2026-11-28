---
description: Set up or improve Go testing (unit, integration, race, fuzz) for the current module. Use when a project lacks a coherent test strategy.
argument-hint: "[unit|integration|fuzz|race] focus"
---

Set up Go testing for: **$ARGUMENTS**

## Instructions

1. Detect module root, existing `_test.go` patterns, and CI test commands.
2. Establish table-driven unit tests for critical packages; add integration tests only when dependencies are available or testcontainers-style helpers already exist.
3. Document recommended commands:

```bash
go test ./...
go test -race ./...
go test -fuzz=FuzzName -fuzztime=10s ./path
```

4. Add mocks/fakes only at package boundaries that already use interfaces.
5. Optionally point to `scripts/quality-gates.sh` for full gates — do not install missing tools automatically; report blockers.

## Deliver

- Test layout and naming conventions used
- Commands to run
- Observed results for any tests executed
- Gaps still open (E2E, contract, load)
