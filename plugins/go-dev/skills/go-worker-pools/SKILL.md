---
name: go-worker-pools
description: "Aplicar ingeniería Go en worker pools durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/blog/pipelines"
---
# go-worker-pools

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Limita concurrencia y colas; propaga cancelación; cierra canales desde productor propietario.
3. Valida: Prueba saturación y cierre sin deadlock.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/blog/pipelines. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
