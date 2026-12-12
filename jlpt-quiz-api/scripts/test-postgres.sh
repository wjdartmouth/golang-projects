#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
: "${TEST_DATABASE_URL:?Set TEST_DATABASE_URL to a disposable migrated PostgreSQL database}"
# Keep the optional integration dependency out of the runtime module.
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cp go.mod "$tmp/integration.mod"
go mod edit -modfile="$tmp/integration.mod" -require=github.com/lib/pq@v1.10.9
go mod download -modfile="$tmp/integration.mod" github.com/lib/pq
go test -modfile="$tmp/integration.mod" -tags postgres_integration -race -count=1 -run '^TestPostgresSessionRepositoryIntegration$' .
