---
description: Add a production-minded Dockerfile and optional Compose stack for a Go service. Use when containerizing a Go API.
argument-hint: "[compose] [postgres]"
---

Containerize the Go service for: **$ARGUMENTS**

## Instructions

1. Locate the main package (usually `./cmd/api`) and module name.
2. Write a multi-stage Dockerfile: build with official Go image, run on minimal distroless or distro image as non-root, expose service port, include health guidance.
3. If Compose requested: app service + optional Postgres with env placeholders — no real secrets.
4. Document build/run commands; do not push images without authorization.
5. Follow skill `go-docker`; keep alignment with existing project layout.

## Deliver

- Dockerfile (and Compose if requested)
- Build/run commands
- Security notes (non-root, no secrets in image)
