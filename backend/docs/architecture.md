# Nexus Commerce Backend Architecture

This document describes the current backend and the boundaries used while it is being standardized. It does not describe an aspirational replacement architecture.

## Service map

```mermaid
flowchart LR
  Client[Storefront / API clients] --> Gateway[API gateway]
  Gateway --> Auth[Auth service]
  Gateway --> User[User service]
  Gateway --> Catalog[Catalog service]
  Gateway --> Inventory[Inventory service]
  Gateway --> Cart[Cart service]
  Gateway --> Order[Order service]
  Gateway --> Payment[Payment service]
  Gateway --> Search[Search service]
  Gateway --> Notification[Notification service]

  Cart -->|gRPC| Catalog
  Cart -->|gRPC| Inventory
  Search -->|gRPC| Catalog
  Order -->|gRPC| Cart
  Order -->|gRPC| Inventory
  Order -->|gRPC| Payment
  Order -->|gRPC| User

  Order -. events .-> NATS[NATS JetStream]
  Inventory -. events .-> NATS
  NATS -. subscriptions .-> Notification

  Auth --> PostgreSQL[(PostgreSQL)]
  User --> PostgreSQL
  Catalog --> PostgreSQL
  Inventory --> PostgreSQL
  Order --> PostgreSQL
  Payment --> PostgreSQL
  Notification --> PostgreSQL
  Auth --> Redis[(Redis)]
  Cart --> Redis
```

The diagram shows current process dependencies. The local compose and Kubernetes setups currently supply one PostgreSQL instance and a shared `DATABASE_URL`; repositories and tables are service-owned, but database-per-service isolation is not yet enforced. Cart storage and auth refresh-token storage can use Redis, with process memory fallback for local development. Search, gateway, and user currently use in-memory state where no persistent store is wired.

## Contracts and runtime

- Public HTTP endpoints are exposed by the API gateway and service HTTP servers. The canonical OpenAPI document is `api/openapi/nexus.yaml`.
- Internal synchronous calls use protobuf contracts in `api/proto/` and generated Go clients in `api/gen/go/`.
- Inventory and order publish domain events through `pkg/events`; notification subscribes to order and inventory subjects. `pkg/events` currently falls back to an in-process bus when NATS is not configured or reachable.
- `pkg/httpx` standardizes health, readiness, Prometheus metrics, request IDs, access logging, and CORS. Readiness can check service dependencies.
- `pkg/grpcx` provides shared gRPC dialing, request logging, and context-aware graceful shutdown.
- Persistent service schemas are stored in each service's `migrations/001_initial.sql`. The shared migration runner records service/version pairs and serializes concurrent startup migrations.

## Local Kubernetes service mesh

The local k3s profile uses Istio with Envoy sidecars for backend service-to-service traffic. Application calls continue to use Kubernetes Service DNS and the existing HTTP/gRPC contracts; Envoy intercepts those connections transparently and negotiates automatic mTLS between injected workloads.

```mermaid
flowchart LR
  Client[Local client] --> Traefik[Traefik ingress]
  Traefik -->|HTTP, port 8080| Gateway[API gateway + Envoy]
  Gateway -->|mTLS via Envoy| Services[Backend services + Envoy]
  Services <-->|mTLS via Envoy| Services
  Services -->|direct, outside mesh| Data[PostgreSQL / Redis / NATS]
  Frontend[Frontend, outside mesh] -->|via cluster Service| Gateway
```

The local setup keeps Traefik as the ingress controller and installs the Istio `minimal` profile without an Istio ingress gateway. The namespace does not enable automatic injection globally: backend Deployment templates opt in, while frontend and data workloads stay outside the mesh. A STRICT `PeerAuthentication` applies to pods labeled `mesh: nexus`; the API gateway's HTTP port 8080 is PERMISSIVE so Traefik can continue to reach it. Gateway outbound calls to injected services use Envoy and automatic mTLS.

Per-service Kubernetes ServiceAccounts give each backend a distinct Istio workload identity. The current local profile does not apply `AuthorizationPolicy` rules yet; service-level allow lists need to follow the actual caller/dependency map. The Istio manifests and k3s install steps are in `../infrastructure/istio/README.md`.

## Service internals today

Each service is a Go module under `services/<service>/`. Executables now live in `cmd/<service>/`; service behavior, stores, migrations, and their unit tests live under `internal/app/`. Shared technical packages live in `pkg/`; API contracts and generated code live in `api/`. Module paths and the Go workspace remain unchanged.

Persistent services select their logical PostgreSQL database independently, even when they share a PostgreSQL server:

| Service | Database |
| --- | --- |
| auth-service | `nexus_auth` |
| user-service | `nexus_user` |
| catalog-service | `nexus_catalog` |
| inventory-service | `nexus_inventory` |
| order-service | `nexus_order` |
| payment-service | `nexus_payment` |
| notification-service | `nexus_notification` |

`DATABASE_NAME` can override the service default. Cart and search do not persist state to PostgreSQL today.

## Migration records

- Audit and phased migration checklist: `backend-audit-plan.md`.
- Current changes: command and internal package boundaries, service-specific PostgreSQL database selection, shared HTTP/gRPC shutdown, PostgreSQL readiness checks, versioned migrations, and focused readiness/database selection tests.
- Runtime provisioning must create the seven named databases. Compose, Kubernetes, Helm, and the shared Docker build file still need corresponding changes; these files are in the repository root infrastructure tree.
- Remaining work includes transactional outbox and idempotency, deeper domain/application/infrastructure package separation, full OpenTelemetry tracing, and infrastructure updates that require write access to the repository root infrastructure tree.
