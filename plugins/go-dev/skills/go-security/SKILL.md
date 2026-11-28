---
name: go-security
description: "Aplicar ingeniería Go en security durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/security/"
---
# go-security

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Minimiza superficie, actualiza toolchain soportada, valida datos y evita secretos en logs.
3. Valida: govulncheck y revisión de fronteras.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/security/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
