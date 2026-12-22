SHELL := /bin/bash
.DEFAULT_GOAL := help

COMPOSE_FILE := infrastructure/docker/docker-compose.yml
COMPOSE := docker compose -f $(COMPOSE_FILE)
K8S_ENV ?= local
NAMESPACE ?= nexus
IMAGE_TAG ?= latest
REGISTRY ?= ghcr.io/nexus-commerce
KUBECTL ?= kubectl
KUSTOMIZE ?= $(KUBECTL) kustomize
K3S_CTR ?= sudo k3s ctr
DEV_IMAGE_TAG := dev
DEV_OVERLAY := infrastructure/kubernetes/overlays/local
FRONTEND_HOST ?= 127.0.0.1
FRONTEND_PORT ?= 3000
HELM ?= helm
OVERLAY := infrastructure/kubernetes/overlays/$(K8S_ENV)
HELM_CHART := infrastructure/helm/nexus-commerce

BACKEND_SERVICES := \
	api-gateway \
	auth-service \
	user-service \
	catalog-service \
	inventory-service \
	cart-service \
	order-service \
	payment-service \
	notification-service \
	search-service

BACKEND_MODULES := pkg api $(addprefix services/,$(BACKEND_SERVICES))
PROTO_FILES := $(wildcard backend/api/proto/*/v1/*.proto)

.PHONY: help \
	dev dev-infra dev-detached dev-down \
	frontend-install frontend-dev frontend-build frontend-lint frontend-typecheck frontend-generate \
	backend-build backend-test backend-vet backend-fmt backend-fmt-check \
	proto-gen test \
	docker-build docker-push docker-up docker-down \
	k8s-render k8s-deploy k8s-destroy k8s-istio k8s-dev-images k8s-dev-deploy k8s-dev-frontend k8s-dev-up monitoring-deploy helm-template helm-install \
	clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "; printf "Nexus Commerce make targets:\n\n"} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-22s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

## ---------------------------------------------------------------------------
## Local development
## ---------------------------------------------------------------------------

dev: ## Build and run the full stack locally with Docker Compose (foreground)
	$(COMPOSE) up --build

dev-infra: ## Start only PostgreSQL, Redis and NATS for manual local development
	$(COMPOSE) up -d postgres redis nats

dev-detached: ## Build and run the full stack detached with Docker Compose
	$(COMPOSE) up --build -d

dev-down: ## Stop and remove the local Docker Compose stack
	$(COMPOSE) down

## ---------------------------------------------------------------------------
## Frontend
## ---------------------------------------------------------------------------

frontend-install: ## Install pnpm workspace dependencies
	cd frontend && pnpm install --frozen-lockfile

frontend-dev: ## Run the Next.js storefront in development mode on :3000
	cd frontend && pnpm dev

frontend-build: ## Typecheck, lint and build the storefront
	cd frontend && pnpm typecheck && pnpm lint && pnpm build

frontend-lint: ## Lint the storefront
	cd frontend && pnpm lint

frontend-typecheck: ## Typecheck all frontend workspaces
	cd frontend && pnpm typecheck

frontend-generate: ## Regenerate TypeScript API types from the OpenAPI contract
	cd frontend && pnpm generate

## ---------------------------------------------------------------------------
## Backend
## ---------------------------------------------------------------------------

backend-build: ## Build all backend Go modules and service binaries into bin/
	@set -euo pipefail; mkdir -p bin; \
	cd backend; \
	for module in pkg api; do \
		echo "==> building $$module"; \
		(cd "$$module" && go build ./...); \
	done; \
	for service in $(BACKEND_SERVICES); do \
		echo "==> building services/$$service"; \
		(cd "services/$$service" && go build -o "../../../bin/$$service" .); \
	done
	@echo "Backend binaries written to ./bin"

backend-test: ## Run Go unit tests for every backend module
	@set -euo pipefail; cd backend; \
	for module in $(BACKEND_MODULES); do \
		echo "==> testing $$module"; \
		(cd "$$module" && go test ./...); \
	done

backend-vet: ## Run go vet for every backend module
	@set -euo pipefail; cd backend; \
	for module in $(BACKEND_MODULES); do \
		echo "==> vetting $$module"; \
		(cd "$$module" && go vet ./...); \
	done

backend-fmt: ## Format all Go sources with gofmt
	cd backend && gofmt -w .

backend-fmt-check: ## Verify Go sources are gofmt formatted
	@cd backend; \
	unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; echo "$$unformatted"; exit 1; \
	fi

proto-gen: ## Regenerate Go gRPC code from protobuf definitions
	@set -euo pipefail; mkdir -p backend/api/gen/go; \
	cd backend/api/proto; \
	files="$$(find . -name '*.proto' -type f | sed 's|^\./||' | sort)"; \
	protoc -I . \
		--go_out=../gen/go --go_opt=paths=source_relative \
		--go-grpc_out=../gen/go --go-grpc_opt=paths=source_relative \
		$$files

test: backend-fmt-check backend-vet backend-test frontend-typecheck frontend-lint ## Run backend and frontend checks

## ---------------------------------------------------------------------------
## Docker
## ---------------------------------------------------------------------------

docker-build: ## Build all backend service images and the frontend image
	$(COMPOSE) build

docker-up: dev-detached ## Alias for dev-detached

docker-down: dev-down ## Alias for dev-down

docker-push: ## Build and push all images to the configured registry/tag
	@set -euo pipefail; \
	for service in $(BACKEND_SERVICES); do \
		echo "==> pushing nexus-$$service:$(IMAGE_TAG)"; \
		docker build -f infrastructure/docker/backend.Dockerfile \
			--build-arg SERVICE_NAME=$$service \
			-t "$(REGISTRY)/nexus-$$service:$(IMAGE_TAG)" backend; \
		docker push "$(REGISTRY)/nexus-$$service:$(IMAGE_TAG)"; \
	done; \
	echo "==> pushing nexus-frontend:$(IMAGE_TAG)"; \
	docker build -f infrastructure/docker/frontend.Dockerfile \
		-t "$(REGISTRY)/nexus-frontend:$(IMAGE_TAG)" frontend; \
	docker push "$(REGISTRY)/nexus-frontend:$(IMAGE_TAG)"

## ---------------------------------------------------------------------------
## Kubernetes / Istio / Monitoring / Helm
## ---------------------------------------------------------------------------

k8s-render: ## Render the selected Kustomize overlay (K8S_ENV=local|production)
	$(KUSTOMIZE) $(OVERLAY)

k8s-dev-images: ## Build all dev images and import them into the local K3s containerd
	@set -euo pipefail; \
	images=(); \
	for service in $(BACKEND_SERVICES); do \
		image="$(REGISTRY)/nexus-$$service:$(DEV_IMAGE_TAG)"; \
		echo "==> building $$image"; \
		docker build -f infrastructure/docker/backend.Dockerfile \
			--build-arg SERVICE_NAME=$$service -t "$$image" backend; \
		images+=("$$image"); \
	done; \
	frontend_image="$(REGISTRY)/nexus-frontend:$(DEV_IMAGE_TAG)"; \
	echo "==> building $$frontend_image"; \
	docker build -f infrastructure/docker/frontend.Dockerfile -t "$$frontend_image" frontend; \
	images+=("$$frontend_image"); \
	archive="$$(mktemp /tmp/nexus-k3s-images.XXXXXX.tar)"; \
	trap 'rm -f "$$archive"' EXIT; \
	echo "==> exporting images for K3s"; \
	docker save -o "$$archive" "$${images[@]}"; \
	echo "==> importing images into K3s containerd"; \
	$(K3S_CTR) images import "$$archive"

k8s-dev-deploy: k8s-dev-images ## Build/load local images, deploy the full stack to K3s, and wait for rollouts
	$(KUBECTL) -n $(NAMESPACE) delete job postgres-service-databases --ignore-not-found=true --wait=true
	$(KUBECTL) apply -k $(DEV_OVERLAY)
	$(KUBECTL) -n $(NAMESPACE) wait --for=condition=complete job/postgres-service-databases --timeout=300s
	@set -euo pipefail; \
	for deployment in $(BACKEND_SERVICES) frontend; do \
		echo "==> restarting $$deployment to use imported dev image"; \
		$(KUBECTL) -n $(NAMESPACE) rollout restart "deployment/$$deployment"; \
	done
	@set -euo pipefail; \
	for deployment in $(BACKEND_SERVICES) frontend; do \
		echo "==> waiting for $$deployment"; \
		$(KUBECTL) -n $(NAMESPACE) rollout status "deployment/$$deployment" --timeout=300s; \
	done

k8s-dev-frontend: ## Forward the frontend service to http://127.0.0.1:3000 (override FRONTEND_HOST/PORT)
	@echo "Frontend: http://$(FRONTEND_HOST):$(FRONTEND_PORT)"; \
	$(KUBECTL) -n $(NAMESPACE) port-forward --address $(FRONTEND_HOST) svc/frontend $(FRONTEND_PORT):3000

k8s-dev-up: k8s-dev-deploy ## Deploy all local images then keep the frontend port-forward open
	$(MAKE) k8s-dev-frontend NAMESPACE=$(NAMESPACE) FRONTEND_HOST=$(FRONTEND_HOST) FRONTEND_PORT=$(FRONTEND_PORT) KUBECTL='$(KUBECTL)'

k8s-deploy: ## Apply the selected overlay and wait for all deployments
	$(KUBECTL) apply -k $(OVERLAY)
	@set -euo pipefail; \
	for deployment in $(BACKEND_SERVICES) frontend; do \
		echo "==> waiting for $$deployment"; \
		$(KUBECTL) -n $(NAMESPACE) rollout status "deployment/$$deployment" --timeout=180s; \
	done

k8s-destroy: ## Delete the app, Istio and monitoring resources for the selected env
	-$(KUBECTL) delete -k infrastructure/monitoring --ignore-not-found=true
	-$(KUBECTL) delete -k infrastructure/istio --ignore-not-found=true
	-$(KUBECTL) delete -k $(OVERLAY) --ignore-not-found=true

k8s-istio: ## Apply Istio mTLS, authorization, gateway and routing policies
	$(KUBECTL) apply -k infrastructure/istio

monitoring-deploy: ## Deploy Prometheus and Grafana (namespace: monitoring)
	$(KUBECTL) apply -k infrastructure/monitoring

helm-template: ## Render the Helm chart locally
	$(HELM) template nexus-commerce $(HELM_CHART) \
		--namespace $(NAMESPACE) \
		$(if $(filter production,$(K8S_ENV)),-f $(HELM_CHART)/values-production.yaml)

helm-install: ## Install/upgrade the Helm release (K8S_ENV=local|production)
	$(HELM) upgrade --install nexus-commerce $(HELM_CHART) \
		--namespace $(NAMESPACE) --create-namespace \
		$(if $(filter production,$(K8S_ENV)),-f $(HELM_CHART)/values-production.yaml) \
		--set global.imageRegistry=$(REGISTRY) \
		--set global.imageTag=$(IMAGE_TAG) \
		--wait --timeout 10m

## ---------------------------------------------------------------------------
## Cleanup
## ---------------------------------------------------------------------------

clean: ## Remove local build artifacts (bin/, .next/, tsbuildinfo)
	rm -rf bin frontend/apps/storefront/.next
	find frontend -name '*.tsbuildinfo' -not -path '*/node_modules/*' -delete
