---
name: go-api-security
description: "Aplicar ingeniería Go en api security durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://owasp.org/API-Security/"
---
# go-api-security

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Autoriza por objeto y operación, limita tamaños y tasa, evita asignación masiva y SSRF.
3. Valida: Prueba acceso cruzado, payload excesivo y permisos.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://owasp.org/API-Security/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
