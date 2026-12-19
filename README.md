# Nexus Commerce

A full-stack, microservice-based e-commerce platform:

- **Storefront** — Next.js 15 App Router + TypeScript + Tailwind CSS + shadcn/ui, TanStack Query, React Hook Form + Zod, served through a secure Next.js BFF layer.
- **Backend** — ten Go services behind a Gin REST API gateway, communicating internally over gRPC, with PostgreSQL, Redis, and NATS JetStream.
- **Contracts** — a single OpenAPI 3.0 contract generates the frontend TypeScript client; protobuf definitions generate Go gRPC stubs.
- **Platform** — Docker Compose for local development; Kustomize overlays, Helm chart, Istio policies, and Prometheus/Grafana monitoring for Kubernetes; GitHub Actions CI/CD with independent frontend/backend releases.

Demo admin account: **`admin@nexus.local` / `admin12345`**

---

## Architecture

```text
                           ┌──────────────────────────────┐
                           │         Browser / SSR        │
                           └──────────────┬───────────────┘
                                          │
                           ┌──────────────▼───────────────┐
                           │  Next.js storefront (:3000)  │
                           │  Server Components + BFF     │
                           │  /api/auth/*  /api/backend/* │
                           │  httpOnly cookie sessions    │
                           └──────────────┬───────────────┘
                                          │ REST /api/v1
                           ┌──────────────▼───────────────┐
                           │   api-gateway (Gin, :8080)   │
                           │  JWT validation, RBAC/admin  │
                           └──────────────┬───────────────┘
                                          │ gRPC (9101–9109)
     ┌────────────┬───────────┬───────────┼────────────┬────────────┬───────────┬──────────────┬─────────────┐
     ▼            ▼           ▼           ▼            ▼            ▼           ▼              ▼             ▼
 auth-service  user-service  catalog   inventory   cart-service  order-service payment-service notification  search
 :9001/9101   :9002/9102   :9003/9103 :9004/9104  :9005/9105   :9006/9106    :9007/9107     :9008/9108   :9009/9109
     │            │           │           │            │            │             │              ▲             │
     │            │           │           │            │            │             │              │             │
     └────────────┴───────────┴───────────┴────────────┴────────────┴─────────────┴─────────┐    │             │
                                           │                                                │    │             │
                                  ┌────────▼────────┐   ┌──────────┐   ┌──────────┐          │    │             │
                                  │   PostgreSQL    │   │  Redis   │   │  NATS    │──────────┘    │             │
                                  │  (per-service   │   │ carts,   │   │ JetStream│               │             │
                                  │   schemas)      │   │ sessions │   │ events   │               │             │
                                  └─────────────────┘   └──────────┘   └──────────┘               │             │
                                                                                                 │             │
                                                                    catalog-service ◄────────────┴─────────────┘
```

Key flows:

- **Authentication** — the storefront talks only to its own Next.js route handlers. These call the gateway and store access/refresh tokens in `httpOnly`, `SameSite=Lax` cookies; raw tokens never reach browser JavaScript. The gateway validates JWTs with `auth-service` over gRPC on every protected request and enforces admin-only routes.
- **Cart & checkout** — `cart-service` stores guest/authenticated carts in Redis (in-memory fallback) and reads catalog/inventory over gRPC. `order-service` orchestrates cart, inventory reservation, payment, and user lookups to create orders, then publishes `orders.*` and `inventory.*` events to NATS JetStream.
- **Notifications** — `notification-service` subscribes to `orders.>` and `inventory.>` JetStream subjects and records/logs mock email notifications exposed to customers.
- **Resilience** — services fall back to in-memory stores and an in-process event bus when `DATABASE_URL`, `REDIS_URL`, or `NATS_URL` are unset, which makes unit testing and single-process demos easy. With NATS configured, events flow across processes.

---

## Repository layout

```text
.
├── .github/workflows/       # frontend-ci, backend-ci, docker-build, deploy
├── Makefile                 # developer and deployment entry points
├── backend/
│   ├── go.work              # Go workspace wiring all modules
│   ├── api/                 # protobuf definitions + generated Go stubs + OpenAPI contract
│   │   ├── openapi/nexus.yaml
│   │   ├── proto/<domain>/v1/*.proto
│   │   └── gen/go/...
│   ├── pkg/                 # shared auth, config, database, events, grpcx, httpx, ids, kv, logger, seed
│   └── services/            # 10 independently buildable Go modules
├── frontend/
│   ├── apps/storefront/     # Next.js App Router app, BFF routes, feature modules
│   ├── packages/ui/         # shared shadcn/ui-style components and utilities
│   ├── packages/types/      # OpenAPI-generated types + shared domain aliases
│   └── packages/api-client/ # typed `openapi-fetch` client wrapper
├── infrastructure/
│   ├── docker/              # backend/frontend Dockerfiles + docker-compose.yml
│   ├── kubernetes/
│   │   ├── base/            # namespace, config, infra, 10 services, frontend, ingress
│   │   └── overlays/{local,production}
│   ├── istio/               # strict mTLS, authz policies, gateway, virtual service, destination rule
│   ├── helm/nexus-commerce/ # Helm chart (values + values-production)
│   └── monitoring/          # Prometheus scrape/alerts + Grafana provisioning & dashboard
└── README.md
```

---

## Backend

### Services and ports

| Service | Role | HTTP | gRPC | Primary store |
| --- | --- | --- | --- | --- |
| `api-gateway` | Public REST `/api/v1`, JWT auth, admin RBAC, CORS, OpenAPI serving | `8080` | — | — |
| `auth-service` | Registration, login, token refresh/rotation, JWT validation, admin seed | `9001` | `9101` | PostgreSQL + Redis (KV) |
| `user-service` | Profile and saved addresses | `9002` | `9102` | PostgreSQL |
| `catalog-service` | Categories, products, demo seed | `9003` | `9103` | PostgreSQL |
| `inventory-service` | Stock levels, reservations, low-stock events | `9004` | `9104` | PostgreSQL + NATS |
| `cart-service` | Cart management for guests and users | `9005` | `9105` | Redis (KV) |
| `order-service` | Checkout orchestration, order status, timeline | `9006` | `9106` | PostgreSQL + NATS |
| `payment-service` | Mock payment authorization/capture records | `9007` | `9107` | PostgreSQL |
| `notification-service` | Consumes order/inventory events; notification inbox | `9008` | `9108` | NATS + in-memory |
| `search-service` | Product search delegated through catalog | `9009` | `9109` | — |

Every service exposes:

- `GET /healthz` — liveness
- `GET /readyz` — readiness
- `GET /metrics` — Prometheus metrics

### API contract

- **OpenAPI source of truth:** `backend/api/openapi/nexus.yaml` (also served by the gateway at `GET /openapi.yaml`).
- **REST surface** under `/api/v1`: auth, users/addresses, products, categories, search, cart, orders, notifications, and admin (`stats`, `products`, `categories`, `inventory`, `orders`).
- **Generated frontend types:** `frontend/packages/types/src/generated.ts` is produced by `openapi-typescript` via `make frontend-generate`. Do not hand-edit it; update the OpenAPI contract and regenerate.
- **Protobuf:** `backend/api/proto/<domain>/v1/*.proto` with Go stubs in `backend/api/gen/go/`. Regenerate with `make proto-gen` (requires `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`).

### Configuration

Services read environment variables through `backend/pkg/config`:

| Variable | Purpose | Default |
| --- | --- | --- |
| `DATABASE_URL` | PostgreSQL DSN (empty ⇒ in-memory repositories) | — |
| `REDIS_URL` | Redis URL for carts/refresh tokens (empty ⇒ memory KV) | — |
| `NATS_URL` | NATS URL for JetStream (empty/unreachable ⇒ in-process bus) | — |
| `JWT_SECRET` | HS256 signing secret | `dev-secret-change-me` |
| `ACCESS_TOKEN_TTL` / `REFRESH_TOKEN_TTL` | Access/refresh token lifetimes | `15m` / `168h` |
| `SEED_DEMO_DATA` | Seed deterministic catalog/inventory demo data | `true` |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` / `ADMIN_NAME` | Seeded admin account | `admin@nexus.local` / `admin12345` / `Nexus Admin` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed browser origins at the gateway | `http://localhost:3000` |
| `HTTP_PORT` / `GRPC_PORT` | Service ports | see table above |
| `PORT` | Gateway HTTP port | `8080` |
| `*_GRPC_ADDR` | Upstream gRPC addresses (e.g. `AUTH_GRPC_ADDR`) | `localhost:91xx` |
| `OPENAPI_FILE` | Path to OpenAPI spec used by gateway | `api/openapi/nexus.yaml` |

Each service owns an idempotent schema migration executed on startup against PostgreSQL. Schema/table prefixes are per service in the `nexus` database.

### Running the backend manually

Prerequisites: Go 1.26+, Docker (optional for database/Redis/NATS).

```bash
# Optional infrastructure only
make dev-infra

# Build modules and binaries into ./bin
make backend-build

# Run services (in-memory fallback works without make dev-infra)
for svc in auth-service user-service catalog-service inventory-service \
           payment-service notification-service search-service cart-service \
           order-service api-gateway; do
  ./bin/$svc &
done

# Example: gateway on http://localhost:8080
curl http://localhost:8080/healthz
```

Useful checks:

```bash
make backend-fmt          # gofmt -w backend
make backend-fmt-check
make backend-vet
make backend-test
```

---

## Frontend

### Workspace

- `frontend/apps/storefront` — Next.js App Router application (`pnpm dev` on `:3000`).
- `frontend/packages/ui` — shared UI primitives, `cn()` helper, Tailwind-based components.
- `frontend/packages/types` — generated OpenAPI path/component types plus friendly aliases.
- `frontend/packages/api-client` — `createNexusClient()` around `openapi-fetch` with bearer/cart headers and error helpers.

Server Components are the default. Data is fetched server-side through `lib/api.ts` (`getServerApi`, `getSession`, `requireUser`, `requireAdmin`); interactive areas are client components using TanStack Query and React Hook Form + Zod.

### Routes

- `(store)` — home `/`, `/products`, `/products/[slug]`, `/categories`, `/categories/[slug]`, `/cart`
- `(auth)` — `/login`, `/register`
- `/checkout`, `/checkout/success`
- `/orders`, `/orders/[id]`
- `/account` (profile + addresses)
- `/admin`, `/admin/products`, `/admin/categories`, `/admin/inventory`, `/admin/orders`
- Route-level loading, error, and not-found UI, plus empty states throughout.

Feature code lives under `frontend/apps/storefront/features/{auth,products,cart,checkout,orders,admin}` with `components/`, `hooks/`, and `schemas.ts`.

### Auth BFF and proxy

Next.js route handlers keep tokens server-side:

- `POST /api/auth/login`, `/register`, `/logout`, `/refresh`
- `GET /api/auth/session`
- `/api/backend/[...path]` — forwards browser requests to the gateway, attaching `Authorization: Bearer` from the access cookie and `X-Cart-Id` from the cart cookie; rotates refresh tokens on `401`; strips raw tokens from auth responses and writes `httpOnly` cookies.

Environment variables (server-side only):

- `API_GATEWAY_URL` — gateway base URL used by the BFF and Server Components (default `http://localhost:8080`). No secrets or tokens use `NEXT_PUBLIC_*`.

```bash
make frontend-install
make frontend-dev          # http://localhost:3000
make frontend-typecheck
make frontend-lint
make frontend-build
make frontend-generate     # regenerate types from backend/api/openapi/nexus.yaml
```

---

## Local development

### Option A — full stack with Docker Compose

```bash
make dev          # docker compose -f infrastructure/docker/docker-compose.yml up --build
# or detached: make dev-detached
make dev-down
```

Endpoints:

- Storefront: <http://localhost:3000>
- API gateway: <http://localhost:8080/api/v1>
- PostgreSQL: `localhost:5432` (`nexus` / `nexus`)
- Redis: `localhost:6379`
- NATS: `localhost:4222`, monitoring `:8222`

The compose stack includes PostgreSQL, Redis, NATS, all 10 backend services, and the storefront. Admin credentials are seeded automatically (`admin@nexus.local` / `admin12345`).

### Option B — hybrid local dev

```bash
make dev-infra            # Postgres, Redis, NATS only
make backend-build
# start services locally as shown above with defaults pointing at localhost:5432/6379/4222
make frontend-install
make frontend-dev
```

---

## Kubernetes deployment

### Components

- **Base (`infrastructure/kubernetes/base`)** — `nexus` namespace, ConfigMap/Secret, PostgreSQL, Redis, NATS, and one Deployment + Service per backend service plus the storefront. Deployments use non-root security contexts, probes, and resource requests/limits.
- **Overlays**
  - `overlays/local` — single replicas, `dev` image tag.
  - `overlays/production` — 3 replicas, larger resource limits, HPA objects, `1.0.0` image tags.
- **Ingress** — `nexus.local` → frontend `:3000`; `api.nexus.local` → `api-gateway:8080`.
- **Istio (`infrastructure/istio`)** — namespace-wide STRICT mTLS, allow-list AuthorizationPolicies, ingress Gateway, VirtualService for `nexus.local`/`api.nexus.local`, and DestinationRule.
- **Helm (`infrastructure/helm/nexus-commerce`)** — optional full-stack chart with infra dependencies, backend services, frontend, ingress, HPA, and Istio templates. Toggle with `istio.enabled` and override with `values-production.yaml`.
- **Monitoring (`infrastructure/monitoring`)** — `monitoring` namespace with Prometheus scraping all service `/metrics`, alert rules (`NexusServiceDown`, high goroutines/memory, no healthy instances), and Grafana with provisioned datasource, dashboard provider, and Nexus overview dashboard (`admin` / `admin`).

### Deploy with Kustomize

Prerequisites: a cluster (kind/minikube/EKS/GKE), `kubectl`, an ingress controller, and for Istio features an Istio-enabled cluster. `kustomize` can be used via `kubectl kustomize`.

```bash
# Build and publish images with your registry/tag
REGISTRY=ghcr.io/<owner> IMAGE_TAG=dev make docker-push

# Deploy local overlay
make k8s-deploy K8S_ENV=local

# Optional platform layers
make k8s-istio
make monitoring-deploy

# Production overlay
make k8s-deploy K8S_ENV=production

# Render manifests without applying
make k8s-render K8S_ENV=production

# Tear everything down
make k8s-destroy K8S_ENV=local
```

For clusters without an ingress controller, access the storefront with:

```bash
kubectl -n nexus port-forward svc/frontend 3000:3000
```

Production secret values in `infrastructure/kubernetes/base/secret.yaml` and the Helm chart are demo defaults; replace them via your secret manager (External Secrets, Sealed Secrets, etc.) and update `CORS_ALLOWED_ORIGINS`/hosts for your domain.

### Deploy with Helm

```bash
make helm-template K8S_ENV=production
make helm-install K8S_ENV=production \
  REGISTRY=ghcr.io/<owner> IMAGE_TAG=1.0.0
```

Use `--set secrets.JWT_SECRET=...` or a private values file for production overrides.

### Monitoring access

```bash
kubectl -n monitoring port-forward svc/prometheus 9090:9090
kubectl -n monitoring port-forward svc/grafana 3001:3000
```

---

## CI/CD

All workflows live in `.github/workflows` and use path filters/change detection so frontend and backend pipelines are independent.

| Workflow | Trigger | What it does |
| --- | --- | --- |
| `frontend-ci.yml` | Push/PR touching `frontend/**` or the workflow, manual dispatch | `pnpm install --frozen-lockfile`, workspace typecheck, ESLint, Next.js production build |
| `backend-ci.yml` | Push/PR touching `backend/**` or the workflow, manual dispatch | `gofmt` check, matrix build/vet/test (`-race`) for `pkg`, `api`, and all 10 service modules |
| `docker-build.yml` | Push to `main`, semver tags `v*`, manual dispatch; detects changed backend/frontend paths | Builds and pushes GHCR images via Buildx: matrix of 10 backend images (shared Dockerfile with `SERVICE_NAME`) and the frontend image |
| `deploy.yml` | Successful `Docker Build & Publish` on `main`, or manual dispatch | Detects changed components; independently rolls out backend and/or frontend via `kubectl set image` + `rollout status`; optional Helm upgrade on manual dispatch |

Image tags produced by Docker Build & Publish include `sha-<full-sha>`, branch, semver (`v1.2.3` → `1.2.3` and `1.2`), and `latest` on the default branch. The deploy workflow consumes `sha-<workflow head SHA>` on automatic runs, or a supplied `image_tag` on manual dispatch.

Required repository secret for deployment:

- `KUBE_CONFIG_B64` — base64-encoded kubeconfig for the target cluster (GitHub Environments/Secrets recommended).

Manual `Deploy` inputs: `environment` (`local`/`production`), `component` (`all`/`backend`/`frontend`), `image_tag`, and `strategy` (`kustomize`/`helm`). The Helm path performs a full-stack release with `values-production.yaml` and the selected image registry/tag.

---

## Make targets

Run `make help` for the full list. Highlights:

| Target | Description |
| --- | --- |
| `make dev` | Build and run full stack with Docker Compose |
| `make dev-detached` / `make dev-infra` / `make dev-down` | Detached full stack, dependency-only stack, stop stack |
| `make frontend-install` / `frontend-dev` / `frontend-build` | Frontend setup, dev server, typecheck+lint+build |
| `make frontend-lint` / `frontend-typecheck` / `frontend-generate` | Individual frontend checks and OpenAPI type regeneration |
| `make backend-build` / `backend-test` / `backend-vet` / `backend-fmt` | Go build, tests, vet, gofmt |
| `make proto-gen` | Regenerate Go gRPC stubs from `.proto` files |
| `make test` | gofmt check, vet, Go tests, frontend typecheck + lint |
| `make docker-build` / `docker-push` | Build Compose images / build and push to registry |
| `make k8s-render` / `k8s-deploy` / `k8s-destroy` | Kustomize render, rollout, teardown (`K8S_ENV=local\|production`) |
| `make k8s-istio` / `monitoring-deploy` | Apply Istio policies / Prometheus+Grafana |
| `make helm-template` / `helm-install` | Render or install the Helm chart |
| `make clean` | Remove `bin/`, `.next/`, and tsbuildinfo files |

---

## Tech stack summary

- **Frontend:** Next.js 15, React 19, TypeScript, Tailwind CSS, shadcn/ui components, TanStack Query v5, React Hook Form + Zod, `openapi-fetch`, pnpm workspaces.
- **Backend:** Go 1.26 workspace, Gin, gRPC/protobuf, pgx/PostgreSQL, Redis, NATS JetStream, Prometheus client.
- **Platform:** Docker/Buildx, Docker Compose, Kubernetes (Kustomize), Helm, Istio, Prometheus, Grafana, GitHub Actions.
