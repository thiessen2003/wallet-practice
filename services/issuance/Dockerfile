# ── Stage 1: Build ────────────────────────────────────────────────────────────
FROM golang:1.24-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY gen/       gen/
COPY internal/  internal/
COPY services/issuance/ services/issuance/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
      -trimpath \
      -ldflags="-s -w -extldflags=-static" \
      -o /out/issuance \
      ./services/issuance

# ── Stage 2: Run ──────────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/issuance /issuance

EXPOSE 50051

ENTRYPOINT ["/issuance"]
