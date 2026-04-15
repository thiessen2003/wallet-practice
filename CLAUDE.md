# CLAUDE.md — CredVault Project Context

CredVault is a multi-service Go backend that models the issuer–holder–verifier credential trust triangle (similar to Google Wallet). It is built to practice Go, gRPC, PostgreSQL, Redis, Kubernetes, and CI/CD before a Google Digital ID/Wallet APM internship.

## Module and Layout

Module: `github.com/gabrielthiessen/credvault`

```
services/        — one directory per service (gateway, issuance, verification, worker)
internal/        — shared packages importable only within this module
  telemetry/     — zerolog logger factory
  grpcutil/      — gRPC health server helper
proto/           — .proto source files (edit here)
gen/go/          — buf-generated Go stubs (do NOT hand-edit; run make proto)
deploy/k8s/      — Kubernetes manifests
```

## Service Ports

| Service      | Port  | Protocol |
|--------------|-------|----------|
| gateway      | 8080  | HTTP/REST |
| issuance     | 50051 | gRPC     |
| verification | 50052 | gRPC     |
| worker       | 50053 | gRPC     |

## Common Commands

```bash
make tools          # install buf and golangci-lint (once per machine)
make proto          # regenerate Go stubs from proto/
make build          # compile all four service binaries to bin/
make test           # go test -race ./...
make lint           # golangci-lint
make docker-build   # build all four Docker images
make kind-load      # load images into the local kind cluster
make k8s-up         # create kind cluster and deploy everything
make k8s-status     # watch pods and services in the credvault namespace
make k8s-logs       # tail logs from all pods
```

## Working with Protos

- Edit `.proto` files in `proto/credvault/`.
- Run `make proto` to regenerate `gen/go/` via buf.
- Never edit files under `gen/go/` — they are overwritten on every `make proto`.
- Before changing an existing message or service field, run `make proto-breaking` to check for wire-breaking changes.

## Code Conventions

- **Errors**: wrap with `fmt.Errorf("context: %w", err)`; never discard.
- **Logging**: use `internal/telemetry.New("service-name")`; never use `log` stdlib or `fmt.Println` for operational output.
- **gRPC servers**: always embed `Unimplemented*Server` and add a compile-time interface assertion: `var _ SomeServiceServer = (*Server)(nil)`.
- **Config**: all config via environment variables loaded at startup with `envconfig`; no config files at runtime.
- **Context**: all I/O functions must accept `context.Context` as first parameter.
- **No `init()`**: explicit initialization in `main()` only.

## Testing Patterns

- Unit tests alongside source (`foo_test.go`), table-driven.
- Integration tests tagged `//go:build integration` using `testcontainers-go` for Postgres and Redis.
- Run integration tests: `make test-integration`.

## Phase Status

| Phase | Status | Description |
|-------|--------|-------------|
| 1 | ✅ done | Scaffold, protos, health-check stubs, Dockerfiles, K8s manifests |
| 2 | pending | Issuance logic: ECDSA signing, JWT, PostgreSQL |
| 3 | pending | Security: gRPC interceptors, rate limiting, secure headers |
| 4 | pending | OAuth: Google OAuth 2.0 on the gateway |
| 5 | pending | Verification (Redis cache) + Worker (Asynq queue) |
| 6 | pending | Observability: structured logging, correlation IDs, K8s probes |
| 7 | pending | Testing and CI/CD |
| 8 | stretch | SD-JWT, streaming, Helm, mTLS, Prometheus |

## Common Pitfalls

- **Distroless has no shell** — `kubectl exec` will not work. Use ephemeral debug containers:
  `kubectl debug -it <pod> --image=busybox --target=<container-name>`.
- **kind does not auto-pull host images** — always run `make kind-load` after `make docker-build`.
- **Minikube alternative** — run `eval $(minikube docker-env)` before `make docker-build`; no `kind-load` step needed.
- **buf remote plugins need internet** — in CI, cache `~/.cache/buf` keyed on `buf.gen.yaml` + `proto/` hash.
- **gRPC health probe requires k8s ≥ 1.24** — if using an older cluster, switch to `exec`-based probe with a `grpc_health_probe` binary in the image.
