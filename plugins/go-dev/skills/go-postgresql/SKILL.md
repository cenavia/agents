---
name: go-postgresql
description: "Aplicar ingeniería Go en postgresql durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://www.postgresql.org/docs/"
---
# go-postgresql

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Define constraints, índices por consultas y aislamiento; analiza EXPLAIN antes de optimizar.
3. Valida: Prueba integridad y plan de consulta.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://www.postgresql.org/docs/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
