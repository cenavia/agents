---
name: go-metrics
description: "Aplicar ingeniería Go en metrics durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://prometheus.io/docs/practices/instrumentation/"
---
# go-metrics

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Mide requests, errores, duración y saturación; evita IDs de usuario como labels.
3. Valida: Verifica cardinalidad y métricas bajo carga.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://prometheus.io/docs/practices/instrumentation/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
