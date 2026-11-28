---
name: go-race-detection
description: "Aplicar ingeniería Go en race detection durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/articles/race_detector"
---
# go-race-detection

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Ejecuta detector en plataforma soportada con CGO y tests que ejerciten concurrencia.
3. Valida: go test -race ./...; informa limitaciones.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/articles/race_detector. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
