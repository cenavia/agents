---
name: go-rest-api
description: "Aplicar ingeniería Go en rest api durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/tutorial/web-service-gin"
---
# go-rest-api

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Diseña recursos y métodos HTTP; usa Gin o net/http según proyecto; valida entradas y traduce errores.
3. Valida: httptest para éxito, 400, 404, 409 y 500 aplicables.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/tutorial/web-service-gin. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
