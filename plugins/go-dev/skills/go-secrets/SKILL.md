---
name: go-secrets
description: "Aplicar ingeniería Go en secrets durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://developer.hashicorp.com/vault/docs"
---
# go-secrets

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Obtén secretos en runtime con mínimos privilegios; no guardes tokens en código ni reportes.
3. Valida: Escanea diff y prueba configuración ausente.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://developer.hashicorp.com/vault/docs. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
