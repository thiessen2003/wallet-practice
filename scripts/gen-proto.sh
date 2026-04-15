#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(git rev-parse --show-toplevel)"
cd "$REPO_ROOT"

echo "==> Linting protos..."
buf lint

echo "==> Checking for breaking changes against main..."
buf breaking --against ".git#branch=main" || true  # non-fatal on initial branch

echo "==> Generating Go stubs..."
buf generate

echo "==> Proto generation complete. Generated files in gen/go/"
