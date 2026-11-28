---
name: go-idiomatic
description: "Aplicar ingeniería Go en idiomatic durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/effective_go"
---
# go-idiomatic

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Prefiere composición, retornos tempranos y código directo; evita patrones importados de Java sin necesidad.
3. Valida: Revisa complejidad y ejecuta go vet.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/effective_go. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
