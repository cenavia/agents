---
description: Add structured logging, metrics, and tracing hooks to a Go service. Use when introducing production observability.
argument-hint: "<slog|otel|prometheus focus>"
---

Add observability for: **$ARGUMENTS**

## Instructions

1. Inspect existing logging (`log`/`slog`), metrics, and tracing.
2. Prefer `log/slog` for structured logs; add OpenTelemetry and/or Prometheus only if requested or already present.
3. Propagate `context.Context` request IDs; avoid logging secrets or full payloads.
4. Expose or document `/metrics` and health endpoints consistently with `go-health-shutdown`.
5. Add a minimal test or smoke check proving log/metric hooks do not break handlers.

## Deliver

- What was instrumented (handlers, DB, outbound HTTP)
- Env/config knobs
- How to verify locally
- What was intentionally deferred
