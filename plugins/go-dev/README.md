# go-dev

Toolkit de Claude Code para ingeniería Go de producción. Cubre el ciclo: scaffolding → features → auth → observabilidad → testing → CI/CD → quality gates.

Skills derivados de documentación del Go Team, Google, Uber y mantenedores citados. No implica certificación ni afiliación. Fuentes en `CATALOG.md`.

---

## Instalación

```bash
claude --plugin-dir ./go-dev
```

En cualquier proyecto:

```bash
claude --plugin-dir /ruta/absoluta/go-dev
```

Solo skills globales (multi-cliente):

```bash
python3 scripts/install.py codex   # o claude-code | cursor | opencode
```

---

## Componentes

| Capa | Qué es | Cuándo usar |
|------|--------|-------------|
| **Commands** | Slash commands que generan o auditan | Construir o revisar algo concreto |
| **Skills** | Referencia técnica ligada a cada agent | Mientras el agent trabaja — se cargan desde su frontmatter |
| **Agents** | Subagentes con dominio único | Trabajo iterativo en un área |

Extras (no canónicos del marketplace):

| Extra | Rol |
|-------|-----|
| `framework/` | Starters REST Gin y `net/http` (ejemplo en memoria) |
| `scripts/` | `quality-gates.sh`, `install.py` |
| `CATALOG.md` | Índice de ~62 skills y fuentes |

---

## Commands

Cada command tiene un propósito único.

### `/go-dev:go-scaffold` — proyecto nuevo

Copia el starter Gin o stdlib, ajusta el module path y verifica tests básicos.

```
/go-dev:go-scaffold payments-api gin
/go-dev:go-scaffold inventory-api stdlib
```

### `/go-dev:go-add-feature` — feature sobre convenciones existentes

Lee un recurso del repo y genera handlers/dominio/tests al mismo estilo.

```
/go-dev:go-add-feature orders con user_id, items[], total, status
```

### `/go-dev:go-add-auth` — autenticación

```
/go-dev:go-add-auth JWT en rutas /api/v1 excepto /healthz
```

### `/go-dev:go-add-observability` — logs / métricas / traza

```
/go-dev:go-add-observability slog + métricas Prometheus
```

### `/go-dev:go-test-setup` — estrategia de pruebas

```
/go-dev:go-test-setup unit + race en internal/...
```

### `/go-dev:go-ci` — GitHub Actions

```
/go-dev:go-ci race govulncheck
```

### `/go-dev:go-docker` — contenedor

```
/go-dev:go-docker compose postgres
```

### `/go-dev:go-code-review` — revisión

```
/go-dev:go-code-review diff actual
```

### `/go-dev:go-quality-gates` — gates locales

```
/go-dev:go-quality-gates
```

### `/go-dev:go-security-audit` — auditoría

```
/go-dev:go-security-audit api deps secrets
```

---

## Agentes especializados

Cada agent tiene un dominio único. La tabla de decisión elimina la ambigüedad. Los skills listados viven en el frontmatter de `agents/*.md` y son los que el agent debe cargar.

### Tabla de decisión

| Tarea | Agent |
|-------|--------|
| Idioms, naming, errors, interfaces, generics | `go-pro` |
| `go.mod`, stdlib-first, estilo Google/Uber | `go-pro` |
| Context, goroutines, worker pools, leaks | `go-pro` |
| Handlers REST (Gin o net/http), OpenAPI | `go-api-engineer` |
| gRPC, HTTP clients, health/shutdown | `go-api-engineer` |
| PostgreSQL / transactions / migrations en la API | `go-api-engineer` |
| Layout de módulo, clean/hexagonal | `go-architect` |
| Modular monolith vs microservicios | `go-architect` |
| Boundaries y review de diseño | `go-architect` |
| Threat model, JWT/OIDC, secretos | `go-security-reviewer` |
| OWASP API, `govulncheck`, supply chain | `go-security-reviewer` |
| Unit/integration/contract tests, mocks | `go-test-engineer` |
| Fuzz, `-race`, quality gates | `go-test-engineer` |
| slog/OTel/Prometheus, resilience | `go-platform-engineer` |
| Docker, Kubernetes, CI/CD, GoReleaser | `go-platform-engineer` |
| Profiling / performance budgets | `go-platform-engineer` |

### Cuándo usar cada agent

**`go-pro`** — Go como lenguaje y tooling:

```
revisa este paquete contra Google Style + Uber guide:
errores, naming, interfaces y uso de context
```

Skills: `go-language-standard`, `go-idiomatic`, `go-naming`, `go-errors`, `go-interfaces`, `go-generics`, `go-modules`, `go-standard-library`, `go-google-*`, `go-uber-*`, `go-context`, `go-concurrency`, `go-goroutine-leaks`, `go-worker-pools`, `go-dependency-injection`, `go-structured-logging`, `go-configuration`, `go-orchestrator`.

**`go-api-engineer`** — implementación HTTP/gRPC:

```
agrega CRUD de tasks con Gin, OpenAPI y apagado ordenado;
respeta internal/httpapi vs internal/tasks
```

Skills: `go-rest-api`, `go-api-design`, `go-openapi`, `go-grpc`, `go-http-client`, `go-health-shutdown`, `go-database`, `go-postgresql`, `go-transactions`, `go-migrations`, `go-authentication`, `go-orchestrator`.

**`go-architect`** — diseño de estructura y boundaries:

```
propón layout clean/hexagonal para este servicio
sin partir a microservicios todavía
```

Skills: `go-project-layout`, `go-clean-architecture`, `go-hexagonal`, `go-modular-monolith`, `go-microservices`, `go-engineering-quality`, `go-code-review`, `go-dependency-injection`, `go-orchestrator`.

**`go-security-reviewer`** — seguridad y supply chain:

```
audita auth de /api/v1, secretos en config
y dependencias con govulncheck si está disponible
```

Skills: `go-security`, `go-api-security`, `go-authentication`, `go-secrets`, `go-vulnerability-audit`, `go-supply-chain`, `go-governance`, `go-orchestrator`.

**`go-test-engineer`** — verificación y gates:

```
arma table-driven tests + race para internal/tasks
y corre quality gates del plugin
```

Skills: `go-testing`, `go-integration-testing`, `go-contract-testing`, `go-mocking`, `go-fuzzing`, `go-race-detection`, `go-goroutine-leaks`, `go-quality-gates`, `go-orchestrator`.

**`go-platform-engineer`** — runtime y delivery:

```
Dockerfile multi-stage + workflow CI con race
y métricas Prometheus en /metrics
```

Skills: `go-observability`, `go-metrics`, `go-resilience`, `go-docker`, `go-kubernetes`, `go-ci-cd`, `go-release`, `go-performance`, `go-profiling`, `go-health-shutdown`, `go-orchestrator`.

### Command vs agent

| Quieres… | Usa |
|----------|-----|
| Un entregable concreto (scaffold, CI, Docker) | Command `/go-dev:...` |
| Iterar en un dominio con criterio | Agent `@go-...` |
| Enrutar al catálogo sin agent fijo | Skill `go-orchestrator` |

---

## Skills

Hay ~62 skills bajo `skills/`. Lista y fuentes en `CATALOG.md`.

Regla de carga (implementada en los agents): cada agent declara su lista en frontmatter; cargar **solo** los skills de esa lista que apliquen a la tarea. No cargar el catálogo completo.

| Código / tema que tocas | Skill típico |
|-------------------------|--------------|
| `go.mod`, modules | `go-modules` |
| errores `%w`, sentinels | `go-errors` / `go-uber-errors` |
| `context.Context`, cancelación | `go-context` |
| goroutines / channels | `go-concurrency` / `go-uber-concurrency` |
| Gin / `net/http` handlers | `go-rest-api` |
| OpenAPI YAML | `go-openapi` |
| gRPC | `go-grpc` |
| `database/sql`, Postgres | `go-database` / `go-postgresql` |
| JWT / auth middleware | `go-authentication` / `go-api-security` |
| `testing`, table-driven | `go-testing` |
| `-race`, leaks | `go-race-detection` / `go-goroutine-leaks` |
| `slog`, OTel, Prometheus | `go-structured-logging` / `go-observability` / `go-metrics` |
| Dockerfile / K8s / Actions | `go-docker` / `go-kubernetes` / `go-ci-cd` |
| Gates locales | `go-quality-gates` |

---

## Flujos de trabajo

### API REST en producción (desde cero)

```
1. /go-dev:go-scaffold payments-api gin
   → copia framework/gin, go.mod, openapi, tests

2. @go-architect → confirmar layout internal/ + cmd/

3. /go-dev:go-add-feature orders ...
   → handlers + dominio al estilo del starter

4. /go-dev:go-add-auth JWT ...
   → middleware y rutas públicas/protegidas

5. /go-dev:go-test-setup unit + race
   → tests + comandos recomendados

6. /go-dev:go-add-observability slog + metrics
   → logging estructurado y /metrics

7. /go-dev:go-docker compose postgres
   → imagen multi-stage + Compose

8. /go-dev:go-ci race govulncheck
   → GitHub Actions

9. /go-dev:go-quality-gates
   → veredicto listo / no listo con evidencia
```

### Mejorar proyecto Go existente

```
1. @go-pro → auditar idioms, modules y estilo
2. /go-dev:go-code-review diff actual
3. /go-dev:go-test-setup → cubrir reglas tocadas
4. /go-dev:go-add-observability → si falta telemetría
5. /go-dev:go-ci → alinear pipeline con gates locales
6. /go-dev:go-security-audit → antes de release
```

### Solo arquitectura (sin código de features)

```
1. @go-architect → layout y boundaries
2. @go-api-engineer → solo si hay que bajar a handlers
3. @go-security-reviewer → threat model del diseño
```

---

## Framework REST

Ver `framework/README.md`. Starters ilustrativos (memoria): sin auth ni DB real. No exponerlos en público sin endurecer.

---

## Referencia rápida

```bash
# Commands
/go-dev:go-scaffold
/go-dev:go-add-feature
/go-dev:go-add-auth
/go-dev:go-add-observability
/go-dev:go-test-setup
/go-dev:go-ci
/go-dev:go-docker
/go-dev:go-code-review
/go-dev:go-quality-gates
/go-dev:go-security-audit

# Agents
@go-pro                 # lenguaje, modules, estilo, concurrencia
@go-api-engineer        # REST/gRPC, OpenAPI, persistencia de API
@go-architect           # layout, clean/hexagonal, microservicios
@go-security-reviewer   # auth, API security, vulns, supply chain
@go-test-engineer       # tests, fuzz, race, quality gates
@go-platform-engineer   # observability, Docker, K8s, CI/CD, perf
```

---

## Validación

Ver `VALIDATION.md` para el estado de pruebas de starters y manifests.
