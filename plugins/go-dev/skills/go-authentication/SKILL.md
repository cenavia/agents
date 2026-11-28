---
name: go-authentication
description: "Aplicar ingeniería Go en authentication durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://openid.net/developers/specs/"
---
# go-authentication

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Usa proveedor OIDC y librería aprobada; verifica firma, issuer, audiencia, expiración y algoritmo.
3. Valida: Prueba tokens inválidos, expirados y audiencia incorrecta.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://openid.net/developers/specs/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
