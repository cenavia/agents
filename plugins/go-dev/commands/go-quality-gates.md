---
description: Run Go quality gates for the current module using the plugin script and report observed results. Use before calling work done.
argument-hint: "[module path]"
---

Run quality gates for: **$ARGUMENTS**

## Instructions

1. Resolve the Go module root (argument or current workspace module).
2. From that module, run the plugin script when available:

```bash
bash <plugin-root>/scripts/quality-gates.sh
```

3. Do **not** auto-install missing tools. If a required tool is absent, mark that gate **blocked**.
4. Separate pre-existing failures from regressions when reviewing an existing repo.
5. Cross-check acceptance criteria, security-sensitive paths, API contract, and `git diff`.

## Deliver

| Gate | Result | Notes |
|------|--------|-------|
| format / vet / test / race / vuln / ... | pass/fail/blocked/skipped | evidence |

State clearly: ready or not ready — never claim unrun gates passed.
