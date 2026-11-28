---
name: go-context
description: "Aplicar ingeniería Go en context durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://pkg.go.dev/context"
---
# go-context

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Propaga context como primer parámetro, no lo almacenes normalmente; llama cancel.
3. Valida: Prueba deadline y cancelación.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://pkg.go.dev/context. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
