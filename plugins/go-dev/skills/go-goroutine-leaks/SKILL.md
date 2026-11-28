---
name: go-goroutine-leaks
description: "Aplicar ingeniería Go en goroutine leaks durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://github.com/uber-go/goleak"
---
# go-goroutine-leaks

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Cancela trabajo y espera goroutines; usa goleak si está aprobado.
3. Valida: Prueba repetida de inicio y cierre.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://github.com/uber-go/goleak. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
