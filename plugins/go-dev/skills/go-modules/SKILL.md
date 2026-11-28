---
name: go-modules
description: "Aplicar ingeniería Go en modules durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/ref/mod"
---
# go-modules

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Respeta go.mod y go.sum; evita replace local en releases; revisa dependencias directas e indirectas.
3. Valida: go mod verify; revisa diff de go.mod y go.sum.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/ref/mod. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
