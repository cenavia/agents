---
name: go-naming
description: "Aplicar ingeniería Go en naming durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/wiki/CodeReviewComments"
---
# go-naming

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Usa nombres de paquetes cortos, evita stutter y usa inicialismos consistentes; documenta símbolos exportados.
3. Valida: Revisa API pública y go doc.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/wiki/CodeReviewComments. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
