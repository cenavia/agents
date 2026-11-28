---
name: go-http-client
description: "Aplicar ingeniería Go en http client durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://pkg.go.dev/net/http"
---
# go-http-client

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Reutiliza cliente y transporte; define timeout, cierra body y limita respuesta; retries solo seguros.
3. Valida: Prueba servidor lento y respuesta inválida.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://pkg.go.dev/net/http. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
