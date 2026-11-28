---
name: go-openapi
description: "Aplicar ingeniería Go en openapi durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://spec.openapis.org/oas/latest.html"
---
# go-openapi

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Mantén contrato OpenAPI con schemas, status codes, auth y ejemplos; evita divergencia del handler.
3. Valida: Valida especificación y pruebas de contrato.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://spec.openapis.org/oas/latest.html. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
