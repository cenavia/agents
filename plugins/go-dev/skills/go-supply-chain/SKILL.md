---
name: go-supply-chain
description: "Aplicar ingeniería Go en supply chain durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://slsa.dev/"
---
# go-supply-chain

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Fija dependencias y herramientas, genera SBOM y procedencia cuando infraestructura lo permita.
3. Valida: Verifica hashes y documenta origen.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://slsa.dev/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
