---
name: go-resilience
description: "Aplicar ingeniería Go en resilience durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://sre.google/books/"
---
# go-resilience

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Define presupuestos de timeout, retries acotados con jitter y backpressure; evita tormentas de retry.
3. Valida: Prueba degradación y recuperación.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://sre.google/books/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
