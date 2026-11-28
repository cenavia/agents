---
name: go-migrations
description: "Aplicar ingeniería Go en migrations durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://www.postgresql.org/docs/"
---
# go-migrations

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Versiona migraciones; separa cambios destructivos; usa estrategia expand-contract para despliegues compatibles.
3. Valida: Prueba migración desde versión anterior y recuperación.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://www.postgresql.org/docs/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
