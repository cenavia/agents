---
name: go-testing
description: "Aplicar ingeniería Go en testing durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://pkg.go.dev/testing"
---
# go-testing

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Crea pruebas table-driven, subtests y casos límite; no dependas de orden o tiempo real.
3. Valida: go test ./... y cobertura de reglas críticas.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://pkg.go.dev/testing. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
