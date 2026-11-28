---
name: go-transactions
description: "Aplicar ingeniería Go en transactions durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/database/execute-transactions"
---
# go-transactions

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Usa BeginTx y operaciones sobre tx; rollback en error; no mezcles DB y Tx.
3. Valida: Prueba atomicidad con fallo intermedio.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/database/execute-transactions. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
