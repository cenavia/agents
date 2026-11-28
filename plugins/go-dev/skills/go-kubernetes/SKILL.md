---
name: go-kubernetes
description: "Aplicar ingeniería Go en kubernetes durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://kubernetes.io/docs/concepts/"
---
# go-kubernetes

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Define recursos, probes, seguridad de pod y rollout; no asumas cluster disponible.
3. Valida: Valida manifiestos y prueba rollout autorizado.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://kubernetes.io/docs/concepts/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
