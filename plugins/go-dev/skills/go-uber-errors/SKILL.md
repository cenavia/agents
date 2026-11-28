---
name: go-uber-errors
description: "Aplicar ingeniería Go en uber errors durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://github.com/uber-go/guide"
---
# go-uber-errors

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Decide si el consumidor necesita distinguir errores; evita registrar y retornar el mismo error repetidamente.
3. Valida: Prueba clasificación y logging único.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://github.com/uber-go/guide. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
