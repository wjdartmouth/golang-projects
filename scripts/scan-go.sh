#!/usr/bin/env bash
# Report findings from every module even when an earlier scan failed.
set -euo pipefail
cd "$(dirname "$0")/.."
command -v govulncheck >/dev/null || { echo "Install govulncheck and add it to PATH" >&2; exit 1; }
status=0
for module in */go.mod; do
  echo "Scanning ${module%/*}"
  (cd "${module%/*}" && govulncheck ./...) || status=1
done
echo "Scanning the JLPT PostgreSQL build"
(cd jlpt-quiz-api && govulncheck -tags postgres ./...) || status=1
exit "$status"
