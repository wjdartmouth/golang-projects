#!/usr/bin/env bash
# Build local HTML coverage reports and a reproducible benchmark summary.
set -euo pipefail
export LC_ALL=C
cd "$(dirname "$0")/.."
out="$PWD/reports"
mkdir -p "$out"
services=(holidays-api invoice-gen postal-api jlpt-quiz-api kintai-api price-tracker furigana)
printf '# Go measurements\n\n`%s`\n\n' "$(go version)" > "$out/summary.md"
printf '## Statement coverage\n\n| Module | Statements covered |\n|---|---:|\n' >> "$out/summary.md"
for module in "${services[@]}" httpkit; do
 (
  cd "$module"
  profile="$out/$module.coverprofile"
  go test -count=1 -coverprofile="$profile" ./...
  go tool cover -html="$profile" -o "$out/$module.html"
  pct=$(go tool cover -func="$profile" | awk '$1 == "total:" {print $NF}')
  test -n "$pct"
  case "$module" in
    price-tracker) floor=70 ;;
    jlpt-quiz-api|kintai-api|furigana) floor=75 ;;
    *) floor=0 ;;
  esac
  if ! awk -v value="${pct%\%}" -v floor="$floor" 'BEGIN {exit !(value >= floor)}'; then
    echo "$module coverage $pct falls below $floor%" >&2
    exit 1
  fi
  printf '| `%s` | %s |\n' "$module" "$pct" >> "$out/summary.md"
 )
done
printf '\n## Microbenchmarks\n\nMedian of three runs on one logical CPU with a 300 ms target per run.\n\n' >> "$out/summary.md"
printf '| Module | Benchmark | ns/op | B/op | allocs/op |\n|---|---|---:|---:|---:|\n' >> "$out/summary.md"
for module in "${services[@]}"; do
 (
  cd "$module"
  go test -run '^$' -bench . -benchmem -benchtime=300ms -count=3 -cpu=1 . | tee "$out/$module.bench"
  awk '/^Benchmark/ && $4=="ns/op" {print $1,$3,$5,$7}' "$out/$module.bench" | sort -k1,1 -k2,2n |
    awk -v mod="$module" '++counts[$1]==2 {printf "| `%s` | %s | %s | %s | %s |\n",mod,$1,$2,$3,$4}
    END {if(NR==0) exit 1;for(k in counts) if(counts[k]!=3) exit 1}' >> "$out/summary.md"
 )
done
cat "$out/summary.md"
