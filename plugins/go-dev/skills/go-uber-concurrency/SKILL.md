---
name: go-uber-concurrency
description: "Aplicar ingeniería Go en uber concurrency durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://github.com/uber-go/guide"
---
# go-uber-concurrency

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Controla vida de goroutines; documenta propietario y señal de cierre.
3. Valida: go test -race y prueba cancelación.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://github.com/uber-go/guide. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
