#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v docker >/dev/null
command -v go >/dev/null
docker info >/dev/null
# Never use an inherited database URL. Docker assigns a free loopback port.
cid=""
cleanup() {
  if [[ -n "$cid" ]]; then docker rm -fv "$cid" >/dev/null; fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
cid="$(docker run -d -e POSTGRES_USER=jlpt -e POSTGRES_PASSWORD=local_test_only -e POSTGRES_DB=jlpt_test -p 127.0.0.1::5432 postgres:16)"
ready=0
for ((i=0;i<60;i++)); do
  if docker exec "$cid" pg_isready -h 127.0.0.1 -U jlpt -d jlpt_test >/dev/null 2>&1; then ready=1; break; fi
  sleep 1
done
if [[ "$ready" != 1 ]]; then docker logs "$cid" >&2; exit 1; fi
for sql in migrations/001_sessions.sql migrations/test_sessions.sql; do
  docker exec -i "$cid" psql -X -v ON_ERROR_STOP=1 -U jlpt -d jlpt_test < "$sql"
done
binding="$(docker port "$cid" 5432/tcp)"
[[ "$binding" =~ ^127\.0\.0\.1:([0-9]+)$ ]] || { echo "Unexpected port binding: $binding" >&2; exit 1; }
TEST_DATABASE_URL="postgres://jlpt:local_test_only@127.0.0.1:${BASH_REMATCH[1]}/jlpt_test?sslmode=disable" bash scripts/test-postgres.sh
