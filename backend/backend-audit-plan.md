# Backend Audit and Migration Plan

## Audit snapshot

The backend is a Go workspace with nine independently built service modules under `services/`, shared libraries in `pkg/`, and protobuf/OpenAPI contracts in `api/`. The service set is API gateway, auth, user, catalog, inventory, cart, order, payment, notification, and search. Each service currently keeps `main.go`, `service.go`, and (where applicable) `store.go` at the module root. Several services also carry tests at the root. SQL schema definitions are embedded in Go source, so there is no migration history yet.

Existing patterns include gRPC for internal calls, Gin health/metrics endpoints, slog JSON logging, pgx/PostgreSQL stores, Redis-backed KV with in-memory development fallback, and a shared NATS JetStream event package. The workspace includes generated protobuf code and an OpenAPI document. PostgreSQL is configured as one shared database in the current local infrastructure, with per-service schema/table ownership rather than database-per-service isolation.

The root checkout already contains user changes: `README.md` is modified; `.github/`, `.gitignore`, `Makefile`, `frontend/`, and `infrastructure/` are untracked. These are preserved. The existing infrastructure includes Docker Compose, Kubernetes, Helm, Istio, and Prometheus/Grafana resources. In the inspected inventory, there are no per-service Dockerfiles, Terraform definitions, Linkerd configuration, or explicit service migration directories. CI workflows exist in the untracked `.github/` tree and need validation before any edits there.

## Findings to address incrementally

1. Service internals are not separated into command, application, domain, infrastructure, and transport packages; tests and implementation files share package roots.
2. HTTP and gRPC server startup is duplicated. Most service mains exit the process on signal instead of gracefully shutting down both servers; HTTP readiness currently reports ready without checking dependencies.
3. SQL migrations are inline constants and do not have versioned files or migration tooling.
4. The event abstraction has an in-memory fallback, but consumers currently acknowledge messages even when handlers cannot report failure; there is no outbox or explicit idempotency store.
5. Deployment infrastructure is broad but inconsistent with the requested Linkerd/Terraform targets; some infrastructure is present only as untracked user work.
6. Go modules are split per service and share `pkg` and `api`; `go.work` is the intended local build entry point. Moving module paths or service files before validating this graph would create avoidable risk.

## Migration plan (before file moves)

### Phase 1: Establish a verified baseline

- Keep the existing workspace/module layout and public gRPC/HTTP contracts.
- Run formatting, module validation, tests, vet, and service builds to identify pre-existing failures.
- Validate the already-present Docker Compose, Kubernetes, Helm, workflows, and Go workspace without changing the frontend or unrelated user changes.
- Document environment/configuration, service boundaries, current operational gaps, and test results.

### Phase 2: Standardize runtime lifecycle and configuration

- Introduce small shared runtime helpers only where they remove real duplication.
- Make HTTP and gRPC servers participate in context cancellation and bounded graceful shutdown.
- Add dependency-aware readiness checks while keeping liveness independent of optional downstream services.
- Preserve environment variable names and default ports to keep existing deployment behavior.

### Phase 3: Establish versioned persistence and messaging patterns

- Extract each existing schema into that service's `migrations/` directory without changing its schema semantics.
- Add transactional outbox and consumer idempotency only for workflows whose current behavior and event contracts can be preserved and verified.
- Keep each service's repository boundary; do not share service databases or add cross-service database access.

### Phase 4: Reshape internals safely

- Move one service at a time to `cmd/` and `internal/` subpackages, keeping generated contracts and module import paths stable.
- Re-run the full Go validation matrix after each move; retain a service-specific test package boundary.
- Avoid placeholder service implementations and do not add unused service abstractions.

### Phase 5: Align infrastructure and CI

- Add or update only backend-owned Docker/build/deployment assets after validating current untracked infrastructure as user-provided input.
- Consolidate Go checks at the workspace level; keep frontend workflow/source untouched.
- Add Terraform or Linkerd only with concrete deployment targets, provider choices, and operational configuration rather than placeholder manifests.

## Change guardrails

- Keep this migration plan as the review checklist and update it with completed work and remaining debt.
- Do not modify frontend paths or rewrite existing API/business behavior.
- Treat generated protobuf code as generated output; edit the `.proto` source and regenerate only when a contract change is required.
- Report checks as executed or not executed; never infer success.

## Progress and validation

- Phase 1 baseline completed: all modules formatted, listed, tested, vetted, and built before edits. The workspace uses Go 1.26 modules.
- Phase 2 completed for runtime lifecycle: shared HTTP and gRPC serving now reacts to context cancellation and uses bounded graceful shutdown; the gateway now shuts down cleanly on server errors or signals. Persistent services expose PostgreSQL connectivity through `/readyz` when configured.
- Service commands now live in `cmd/<service>/`, with implementation, migrations, and unit tests under `internal/app/`. Persistent services select unique logical database names via `DATABASE_NAME` defaults.
- Added focused HTTP readiness and database selection tests and current architecture documentation with a service dependency diagram.
- Post-change non-race unit tests, `go vet`, and `go build` pass across all Go modules. Docker Compose configuration and 40 non-Helm infrastructure YAML files parse successfully. The backend Dockerfile check could not reach the Docker daemon.
- Race tests could not run because the environment has no C compiler; a focused gRPC shutdown test was also omitted because the sandbox denies local TCP binds. Helm templates could not be rendered because Helm is not installed. `golangci-lint`, Terraform, and Linkerd CLIs are also unavailable.
- Versioned SQL files and a per-service migration history runner have been added for auth, user, catalog, inventory, order, payment, and notification services. The existing schema statements remain unchanged.
- Per-service database provisioning in Compose/Kubernetes/Helm, outbox/idempotency, deeper internal layer separation, OpenTelemetry tracing, and infrastructure consolidation remain open work.
