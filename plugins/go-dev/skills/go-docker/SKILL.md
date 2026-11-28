---
name: go-docker
description: "Aplicar ingeniería Go en docker durante diseño, implementación, revisión o pruebas."
metadata:
  provenance: derived-from-authoritative-documentation
  source-url: "https://docs.docker.com/build/building/best-practices/"
---
# go-docker

1. Inspecciona go.mod, políticas del repositorio y alcance autorizado. No impongas cambios de stack.
2. Usa build multietapa, usuario no root, imágenes fijadas y sin secretos en capas.
3. Valida: Construye y escanea imagen.
4. Reporta archivos cambiados, comandos realmente ejecutados, resultados y bloqueos. Si falta una herramienta, indica no ejecutado; no simules evidencia.

Fuente primaria: https://docs.docker.com/build/building/best-practices/. Skill propio derivado; no publicado ni avalado por la organización citada. Consulta la fuente cuando sea necesario confirmar detalles de versión.
