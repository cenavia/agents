---
name: go-modular-monolith
description: "Aplicar ingeniería Go en modular monolith durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/modules/layout"
---
# go-modular-monolith

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Separa módulos por capacidad de negocio, controla imports y evita shared genérico.
3. Valida: Revisa ciclos y límites de paquetes.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/modules/layout. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
