# CredVault

CredVault is a multi-service Go backend that models the **issuer–holder–verifier credential trust triangle** — the same model used by systems like Google Wallet and W3C Verifiable Credentials.

It is built to practice Go, gRPC, PostgreSQL, Redis, Kubernetes, and CI/CD.

---

## The Core Idea

The system lets an **issuer** (e.g., an employer, university, or government body) create and sign a digital credential about a **subject** (a person or entity). A **verifier** (e.g., a bank or border agent) can then independently validate that credential without contacting the issuer again — they just check the signature and the revocation status.

The three roles:

| Role | What they do |
|------|-------------|
| **Issuer** | Creates and cryptographically signs credentials |
| **Holder** | Receives and holds credentials (the subject) |
| **Verifier** | Validates a credential's authenticity and current status |

---

## Data Model

A **Credential** is the core data structure:

```
Credential {
  id              — UUIDv7, unique identifier
  subject_id      — who the credential is about
  issuer_id       — who issued it
  credential_type — e.g. "EmploymentCredential", "AgeCredential"
  claims          — map<string, string> of arbitrary facts about the subject
  status          — ACTIVE | REVOKED | EXPIRED
  jwt             — the signed JWT encoding of the credential
  issued_at       — timestamp
  expires_at      — timestamp
  revoked_at      — timestamp (zero if not revoked)
}
```

`claims` is intentionally flexible — different credential types carry different facts. For example, an `EmploymentCredential` might carry `{"employer": "Acme Corp", "title": "Engineer"}` while an `AgeCredential` carries `{"over_18": "true"}`.

The `jwt` field is the signed encoding of those claims. The signature is what allows a verifier to trust the credential without calling the issuer — they just verify the ECDSA signature against the issuer's public key.

---

## Services

The system is split into four services that communicate over gRPC, with a public-facing HTTP gateway.

```
                  HTTP (8080)
  Client ──────► Gateway
                    │
          ┌─────────┼──────────┐
          ▼         ▼          ▼
      Issuance  Verification  Worker
      (50051)    (50052)     (50053)
          │                    │
       Postgres              Redis
```

### Gateway (port 8080)
The only public-facing service. Accepts HTTP/REST requests and routes them to the appropriate downstream gRPC service. Also exposes `/healthz` and `/readyz` endpoints for Kubernetes probes.

### Issuance (port 50051)
Handles the full lifecycle of credential creation:
- `IssueCredential` — creates, signs (ECDSA), and persists a new credential to PostgreSQL
- `GetCredential` — fetches a credential by ID
- `RevokeCredential` — marks a credential as revoked
- `ListCredentials` — paginated list of credentials for a subject

### Verification (port 50052)
Validates credentials without contacting the issuer:
- `VerifyCredential` — checks signature validity, expiry, and revocation status (lookup by ID or raw JWT)
- `BatchVerifyCredentials` — verify multiple credentials in a single call

Verification results: `VALID | INVALID_SIGNATURE | EXPIRED | REVOKED | NOT_FOUND`

### Worker (port 50053)
Handles async background jobs via a Redis-backed queue (Asynq):
- `EnqueueJob` — submit a background job
- `GetJobStatus` — check the current state of a job

Job types: credential expiry notifications, bulk revocations, audit log flushes.

---

## Tech Stack

| Concern | Technology |
|---------|-----------|
| Language | Go |
| Inter-service communication | gRPC + Protocol Buffers |
| Public API | HTTP/REST (chi router) |
| Credential signing | ECDSA + JWT |
| Primary storage | PostgreSQL |
| Cache / job queue | Redis (Asynq) |
| Containerization | Docker (distroless images) |
| Orchestration | Kubernetes (kind for local dev) |
| Logging | zerolog (structured JSON) |
| Proto tooling | buf |

---

## Common Commands

```bash
make tools          # install buf and golangci-lint (once per machine)
make proto          # regenerate Go stubs from proto/
make build          # compile all four service binaries to bin/
make test           # go test -race ./...
make lint           # golangci-lint
make docker-build   # build all four Docker images
make k8s-up         # create kind cluster and deploy everything
make k8s-status     # watch pods and services in the credvault namespace
make k8s-logs       # tail logs from all pods
```

---

## Project Status

| Phase | Status | Description |
|-------|--------|-------------|
| 1 | done | Scaffold, protos, health-check stubs, Dockerfiles, K8s manifests |
| 2 | pending | Issuance logic: ECDSA signing, JWT, PostgreSQL |
| 3 | pending | Security: gRPC interceptors, rate limiting, secure headers |
| 4 | pending | OAuth: Google OAuth 2.0 on the gateway |
| 5 | pending | Verification (Redis cache) + Worker (Asynq queue) |
| 6 | pending | Observability: structured logging, correlation IDs, K8s probes |
| 7 | pending | Testing and CI/CD |
| 8 | stretch | SD-JWT, streaming, Helm, mTLS, Prometheus |
