---
name: go-ci-cd
description: "Aplicar ingeniería Go en ci cd durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://docs.github.com/actions"
---
# go-ci-cd

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Ejecuta format, build, test, lint y seguridad con versiones fijadas; no publiques sin autorización.
3. Valida: Comprueba pipeline y evidencia por gate.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://docs.github.com/actions. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
