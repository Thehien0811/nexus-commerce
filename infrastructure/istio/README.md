# Istio for local k3s

This profile adds Istio to the existing k3s cluster for east-west service traffic. It uses the minimal profile, which installs istiod without an Istio ingress gateway. Traefik remains the cluster ingress for local testing.

## Install

Install a supported istioctl release for the Kubernetes version reported by kubectl version, then run from the repository root:

    istioctl install --set profile=minimal -y
    kubectl apply -k infrastructure/kubernetes/overlays/local
    kubectl rollout status deployment --all -n nexus --timeout=180s
    kubectl apply -k infrastructure/istio

The application Deployments opt into sidecar injection individually. PostgreSQL, Redis, and NATS remain outside the mesh. Istio automatic mTLS secures connections between injected application workloads; connections to those data pods remain direct.

The mesh enforces STRICT mTLS on pods labeled mesh=nexus. The API gateway accepts the existing Traefik HTTP ingress on port 8080 in PERMISSIVE mode; its outbound service calls still use Envoy and automatic mTLS. Frontend and data workloads are not injected. Per-service Kubernetes identities are available for telemetry and future narrow AuthorizationPolicies.

## Check

    kubectl get pods -n nexus
    kubectl get peerauthentication -n nexus
    kubectl logs -n istio-system deployment/istiod

Injected application pods should show 2/2 containers. To disable the mesh locally, remove the Istio resources and re-apply the local Kubernetes overlay after removing the sidecar.istio.io/inject pod-template labels from the application Deployments.
