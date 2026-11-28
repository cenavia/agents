---
name: go-interfaces
description: "Aplicar ingeniería Go en interfaces durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/effective_go"
---
# go-interfaces

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Define interfaces pequeñas en consumidores; devuelve tipos concretos salvo motivo; evita typed nil.
3. Valida: Prueba sustitución por fake y nil.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/effective_go. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
