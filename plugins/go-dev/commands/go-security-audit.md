---
description: Audit a Go service for API security, auth, secrets, and dependency vulnerabilities. Use before release or after auth changes.
argument-hint: "[scope: api|deps|secrets|all]"
---

Security audit for: **$ARGUMENTS**

## Instructions

1. Scope to API handlers, auth middleware, config/secrets, and `go.mod` deps as requested (default: all present areas).
2. Check OWASP API risks relevant to the code: authn/authz gaps, injection, SSRF, excessive data exposure, missing rate limits.
3. Ensure secrets are not committed; config uses env placeholders.
4. Run `govulncheck` only if available; otherwise mark vuln gate blocked and suggest installing it.
5. Produce severity-ranked findings with file references — no speculative CVE lists without evidence.

## Deliver

- Findings table (severity, location, fix)
- Tools run vs blocked
- Residual accepted risks
