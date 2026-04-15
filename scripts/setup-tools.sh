#!/usr/bin/env bash
set -euo pipefail

BUF_VERSION="1.34.0"
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
if [[ "$ARCH" == "x86_64" ]]; then
  ARCH="x86_64"
elif [[ "$ARCH" == "arm64" || "$ARCH" == "aarch64" ]]; then
  ARCH="arm64"
fi

# Capitalise first letter for buf release artifact naming (Linux -> Linux, darwin -> Darwin)
OS_CAP="$(echo "${OS:0:1}" | tr '[:lower:]' '[:upper:]')${OS:1}"

echo "==> Installing buf v${BUF_VERSION} (${OS_CAP}/${ARCH})"
curl -sSL \
  "https://github.com/bufbuild/buf/releases/download/v${BUF_VERSION}/buf-${OS_CAP}-${ARCH}" \
  -o /usr/local/bin/buf
chmod +x /usr/local/bin/buf
echo "    buf $(buf --version)"

echo "==> Installing golangci-lint"
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh \
  | sh -s -- -b "$(go env GOPATH)/bin"
echo "    golangci-lint $(golangci-lint --version 2>&1 | head -1)"

echo "==> All tools installed."
