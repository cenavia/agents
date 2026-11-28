#!/usr/bin/env bash
set -u
status=0
run(){ printf '\n> %s\n' "$*"; "$@" || status=1; }
if [[ ! -f go.mod ]]; then echo 'Ejecutar desde la raíz de un módulo'; exit 2; fi
if ! formatted=$(gofmt -l .); then status=1; elif [[ -n "$formatted" ]]; then printf '%s\n' "$formatted"; status=1; fi
run go mod verify
run go vet ./...
run go build ./...
run go test -cover ./...
run go test -race ./...
for tool in golangci-lint govulncheck; do
 if ! command -v "$tool" >/dev/null; then echo "BLOQUEADO: $tool no instalado"; status=1; continue; fi
 if [[ $tool == golangci-lint ]]; then run golangci-lint run; else run govulncheck ./...; fi
done
exit "$status"
