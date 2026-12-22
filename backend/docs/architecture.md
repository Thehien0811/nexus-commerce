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
  Cart --> PostgreSQL
  Search --> PostgreSQL
  Gateway --> PostgreSQL
```

The diagram shows current process dependencies. All ten Go services must connect to the same PostgreSQL server before opening their HTTP or gRPC listeners, and each service selects its own logical database with `DATABASE_NAME`. Relational services store their domain records there; Cart stores cart state, Auth stores refresh tokens, and Search stores a catalog snapshot used to rebuild its derived in-memory index. The API gateway has no domain records but still requires its own database connection as a startup dependency. Redis remains available to infrastructure but is not a source of service state.

## Contracts and runtime

- Public HTTP endpoints are exposed by the API gateway and service HTTP servers. The canonical OpenAPI document is `api/openapi/nexus.yaml`.
- Internal synchronous calls use protobuf contracts in `api/proto/` and generated Go clients in `api/gen/go/`.
- Checkout and order cancellation use a persisted orchestration Saga in `order-service`. Saga checkpoints and an event outbox live in the order database; a worker resumes due steps after restart. Inventory reservations and payment charges/refunds are idempotent across retries.
- `order-service` publishes order events from its PostgreSQL outbox to NATS JetStream. Notification processing deduplicates by event ID. `pkg/events` can fall back to an in-process bus for other service events; order outbox rows are retained unless a durable JetStream bus is available.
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

## Service internals

Each service is a Go module under `services/<service>/`. Persistent services and domain services use this layout:

```text
services/<service>/
├── cmd/<service>/                 # configuration, dependency wiring, process lifecycle
└── internal/
    ├── domain/                    # service entities, errors, repository ports
    ├── usecase/                   # application workflows and service behavior
    ├── repository/                # PostgreSQL, Redis, memory, and gRPC client adapters
    │   └── migrations/            # service-owned SQL schema
    └── transport/grpc/            # gRPC contract registration
```

The API gateway is an HTTP edge service, so its handlers live under `services/api-gateway/internal/transport/http/`; it has no domain repository of its own. Cart's repository is Redis-backed, and search's repository adapter calls catalog over gRPC while its search index remains in memory. Shared technical packages live in `pkg/`; API contracts and generated code live in `api/`. Module paths and the Go workspace remain unchanged.

Repository interfaces and core entities have been moved to each service's `internal/domain`, implementations and SQL migrations to `internal/repository`, and business workflows to `internal/usecase`. Command packages wire these dependencies and register gRPC transport. The refactor preserves existing protobuf APIs and use case behavior.

This is a staged Clean Architecture boundary: existing use case methods still accept and return generated protobuf types, so transport DTO mapping has not yet been fully separated from application logic. The transport packages currently centralize registration rather than owning all request/response mapping. Further work can move those conversions into gRPC handlers without changing the protobuf contracts.

Persistent services select their logical PostgreSQL database independently, even when they share a PostgreSQL server:

| Service | Database |
| --- | --- |
| api-gateway | `nexus_api_gateway` |
| auth-service | `nexus_auth` |
| user-service | `nexus_user` |
| catalog-service | `nexus_catalog` |
| inventory-service | `nexus_inventory` |
| order-service | `nexus_order` |
| payment-service | `nexus_payment` |
| notification-service | `nexus_notification` |
| cart-service | `nexus_cart` |
| search-service | `nexus_search` |

`DATABASE_NAME` can override the service default. The endpoint is shared, while each service connects to its own database. A missing PostgreSQL URL, failed connection, migration, or ping prevents that service from starting. The gateway's database is a startup dependency only; it has no application data of its own.

## Migration records

- Audit and phased migration checklist: `backend-audit-plan.md`.
- Current changes: command and internal package boundaries, required service-specific PostgreSQL connections, per-service repositories and migrations, shared HTTP/gRPC shutdown, readiness checks, and focused use case/database tests.
- Remaining work includes separating protobuf transport DTOs from use cases, full OpenTelemetry tracing, and broader integration tests against PostgreSQL, Redis, and NATS.
