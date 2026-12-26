#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
: "${TEST_DATABASE_URL:?Set TEST_DATABASE_URL to a disposable migrated PostgreSQL database}"
# lib/pq is a module dependency, but the driver is imported only by tagged
# integration tests and -tags postgres server builds.
go test -tags postgres_integration -race -count=1 -run '^(TestPostgresSessionRepositoryIntegration|TestPostgresHTTPQuizLifecycle)$' .
