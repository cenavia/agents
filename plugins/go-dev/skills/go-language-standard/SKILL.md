---
name: go-language-standard
description: "Aplicar ingeniería Go en language standard durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/ref/spec"
---
# go-language-standard

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Verifica versión de go.mod; usa semántica de tipos, zero values y conversiones explícitas; evita depender del orden de mapas.
3. Valida: Compila con la versión objetivo y prueba límites de tipos.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/ref/spec. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
