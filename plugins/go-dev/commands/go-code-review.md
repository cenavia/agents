---
description: Review Go code for correctness, idioms, API design, concurrency, and tests. Produces severity-ranked findings. Use for PRs or local diffs.
argument-hint: "[path or PR description]"
---

Review the following Go code: **$ARGUMENTS**

If no target is specified, review the current git diff or ask which path/PR to review.

## Review dimensions

Report only real issues — skip clean dimensions.

### 1. Correctness
- Logic errors, nil risks, ignored errors
- Context cancellation respected on I/O and fan-out
- Transaction and lock boundaries

### 2. Idiomatic Go
- Naming, package API surface, error wrapping
- Interfaces accepted at use site; avoid premature interfaces
- Google/Uber style conflicts called out with preference for project conventions

### 3. Concurrency
- Goroutine leaks, unbounded workers, races on shared state
- Channel ownership and lifetime clear

### 4. API & security (if HTTP/gRPC)
- Status codes, validation, authz gaps, secret leakage in logs

### 5. Tests
- Behavior assertions vs implementation detail
- Missing failure-path coverage for changed rules

## Output format

```
[HIGH|MEDIUM|LOW] Title
  Location: <file>:<line>
  Problem: ...
  Fix: concise suggestion or snippet
```

End with totals by severity, the single most important fix first, and overall: ready / minor changes / significant issues.
