---
name: go-structured-logging
description: "Aplicar ingeniería Go en structured logging durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://pkg.go.dev/log/slog"
---
# go-structured-logging

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Usa campos estructurados y niveles; evita secretos, cuerpos sensibles y cardinalidad excesiva.
3. Valida: Captura logs y verifica redacción.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://pkg.go.dev/log/slog. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
