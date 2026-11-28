---
name: go-health-shutdown
description: "Aplicar ingeniería Go en health shutdown durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://pkg.go.dev/net/http"
---
# go-health-shutdown

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Distingue liveness y readiness; usa Shutdown con timeout, cierra recursos después del drenaje.
3. Valida: Prueba señales y requests en curso.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://pkg.go.dev/net/http. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
