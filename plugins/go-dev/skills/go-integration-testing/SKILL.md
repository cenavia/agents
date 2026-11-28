---
name: go-integration-testing
description: "Aplicar ingeniería Go en integration testing durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://golang.testcontainers.org/"
---
# go-integration-testing

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Usa servicios reales aislados, readiness y limpieza; evita credenciales reales.
3. Valida: Prueba integración repetible con Docker disponible.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://golang.testcontainers.org/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
