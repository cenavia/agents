---
name: go-code-review
description: "Aplicar ingeniería Go en code review durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://google.github.io/eng-practices/review/"
---
# go-code-review

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Revisa diseño, funcionalidad, complejidad, pruebas y documentación; clasifica hallazgos con archivo y línea.
3. Valida: Entrega hallazgos verificables y bloqueos.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://google.github.io/eng-practices/review/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
