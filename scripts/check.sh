#!/usr/bin/env bash
# All quality and security gates of terraform-provider-opngw. There is deliberately no CI: run this
# before every push.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
step() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }

step "format"
unformatted="$(gofmt -l .)"
[ -z "$unformatted" ] || { echo "not formatted: $unformatted" >&2; exit 1; }
step "vet"
go vet ./...
step "tests"
go test ./...
step "Secret scan"
gitleaks dir --no-banner --redact .
go clean -testcache

printf '\n\033[1;32mAll gates green.\033[0m\n'
