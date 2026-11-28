---
name: go-clean-architecture
description: "Aplicar ingeniería Go en clean architecture durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://go.dev/doc/modules/layout"
---
# go-clean-architecture

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Mantén reglas de negocio independientes de HTTP y SQL; adopta capas solo si aportan valor.
3. Valida: Comprueba que dominio no importa adaptadores.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://go.dev/doc/modules/layout. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
