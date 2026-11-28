# REST Engineering Framework
Perfil principal Gin (https://gin-gonic.com/docs/); alternativa sin dependencias net/http. Ambos starters ilustran GET/POST de tareas, validación, errores JSON, concurrencia segura y apagado ordenado. Almacenamiento en memoria no persistente; no son aplicaciones listas para producción. Añade autenticación/autorización, PostgreSQL, migraciones, observabilidad, límites de tasa y pruebas según requisitos. No expongas los starters públicamente sin esos controles.

1. Copia `gin/` o `stdlib/` a un directorio nuevo autorizado. Cambia el module path si corresponde.
2. Gin: `go mod tidy` (requiere red), `go test -race ./...`, `go run ./cmd/api`. Stdlib: mismos comandos sin dependencias externas.
3. `curl http://localhost:8080/healthz` y `curl -H 'Content-Type: application/json' -d '{"title":"Primera tarea"}' http://localhost:8080/api/v1/tasks`.
4. Contrato en openapi.yaml; adapta antes de añadir operaciones. Usa `internal/tasks` para lógica y almacenamiento; `internal/httpapi` para transporte; `cmd/api` para composición y ciclo de vida.
5. Ejecuta gates desde raíz del módulo. En producción configura proxies de confianza, TLS, auth, límites de recursos y persistencia. No uses este ejemplo como garantía de seguridad.
