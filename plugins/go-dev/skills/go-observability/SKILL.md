---
name: go-observability
description: "Aplicar ingeniería Go en observability durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://opentelemetry.io/docs/languages/go/"
---
# go-observability

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Propaga contexto de trazas, instrumenta HTTP y DB; evita atributos sensibles.
3. Valida: Prueba correlación y exportación en entorno local.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://opentelemetry.io/docs/languages/go/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
