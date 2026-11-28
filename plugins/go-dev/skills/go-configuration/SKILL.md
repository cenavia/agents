---
name: go-configuration
description: "Aplicar ingeniería Go en configuration durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://pkg.go.dev/os"
---
# go-configuration

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Lee configuración al arrancar, valida rangos y usa defaults seguros; no imprimas secretos.
3. Valida: Prueba variables faltantes e inválidas.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://pkg.go.dev/os. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
