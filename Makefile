MODULE   := github.com/gabrielthiessen/credvault
SERVICES := gateway issuance verification worker
REGISTRY := credvault
TAG      ?= latest

# ── Proto ─────────────────────────────────────────────────────────────────────

.PHONY: proto
proto: ## Lint protos and regenerate Go stubs via buf
	buf lint
	buf generate

.PHONY: proto-breaking
proto-breaking: ## Check for breaking proto changes against main
	buf breaking --against ".git#branch=main"

# ── Build ─────────────────────────────────────────────────────────────────────

.PHONY: build
build: ## Compile all service binaries to bin/
	@mkdir -p bin
	$(foreach svc,$(SERVICES),CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/$(svc) ./services/$(svc);)

# ── Docker ────────────────────────────────────────────────────────────────────

.PHONY: docker-build
docker-build: ## Build Docker images for all services
	$(foreach svc,$(SERVICES),docker build -f services/$(svc)/Dockerfile -t $(REGISTRY)/$(svc):$(TAG) .;)

.PHONY: kind-load
kind-load: ## Load Docker images into the kind cluster
	$(foreach svc,$(SERVICES),kind load docker-image $(REGISTRY)/$(svc):$(TAG) --name credvault;)

# ── Kubernetes ────────────────────────────────────────────────────────────────

.PHONY: k8s-up
k8s-up: ## Create kind cluster and deploy all services
	kind create cluster --name credvault || true
	kubectl apply -f deploy/k8s/namespace.yaml
	kubectl apply -f deploy/k8s/issuance/
	kubectl apply -f deploy/k8s/verification/
	kubectl apply -f deploy/k8s/worker/
	kubectl apply -f deploy/k8s/gateway/

.PHONY: k8s-down
k8s-down: ## Destroy the kind cluster
	kind delete cluster --name credvault

.PHONY: k8s-status
k8s-status: ## Show pod and service status in the credvault namespace
	kubectl get pods,svc -n credvault

.PHONY: k8s-logs
k8s-logs: ## Tail logs from all credvault pods
	kubectl logs -n credvault -l app.kubernetes.io/part-of=credvault --all-containers --follow

.PHONY: k8s-restart
k8s-restart: ## Rolling restart all deployments
	$(foreach svc,$(SERVICES),kubectl rollout restart deployment/$(svc) -n credvault;)

# ── Test ──────────────────────────────────────────────────────────────────────

.PHONY: test
test: ## Run unit tests with race detector
	go test -race -count=1 ./...

.PHONY: test-integration
test-integration: ## Run integration tests (requires Docker)
	go test -race -count=1 -tags=integration ./...

.PHONY: cover
cover: ## Generate HTML coverage report
	go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# ── Lint ──────────────────────────────────────────────────────────────────────

.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

# ── Utilities ─────────────────────────────────────────────────────────────────

.PHONY: tidy
tidy: ## Tidy and verify Go modules
	go mod tidy
	go mod verify

.PHONY: tools
tools: ## Install buf and golangci-lint
	bash scripts/setup-tools.sh

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf bin/ coverage.out coverage.html

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | sort \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
