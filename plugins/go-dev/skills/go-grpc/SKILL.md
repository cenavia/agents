---
name: go-grpc
description: "Aplicar ingeniería Go en grpc durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://grpc.io/docs/languages/go/"
---
# go-grpc

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Diseña proto con evolución compatible, deadlines y status gRPC; no reutilices números de campos.
3. Valida: Prueba cliente-servidor y cancelación.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://grpc.io/docs/languages/go/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
