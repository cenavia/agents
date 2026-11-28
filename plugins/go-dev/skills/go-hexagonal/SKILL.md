---
name: go-hexagonal
description: "Aplicar ingeniería Go en hexagonal durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/effective_go"
---
# go-hexagonal

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Define puertos mínimos en consumidores y adaptadores externos; conecta en composition root.
3. Valida: Prueba caso de uso con fake.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/effective_go. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
