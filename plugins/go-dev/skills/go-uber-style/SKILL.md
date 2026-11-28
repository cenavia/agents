---
name: go-uber-style
description: "Aplicar ingeniería Go en uber style durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://github.com/uber-go/guide"
---
# go-uber-style

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Evita mutación global, protege slices y maps en fronteras, usa enums tipados cuando corresponda.
3. Valida: Revisa aliasing y go vet.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://github.com/uber-go/guide. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
