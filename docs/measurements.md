# Go measurements

`go version go1.26.12 linux/amd64`

## Statement coverage

| Module | Statements covered |
|---|---:|
| `holidays-api` | 83.1% |
| `invoice-gen` | 85.3% |
| `postal-api` | 80.4% |
| `jlpt-quiz-api` | 78.9% |
| `kintai-api` | 83.7% |
| `price-tracker` | 77.9% |
| `furigana` | 78.2% |
| `httpkit` | 65.4% |

## Microbenchmarks

Median of three runs on one logical CPU with a 300 ms target per run.

| Module | Benchmark | ns/op | B/op | allocs/op |
|---|---|---:|---:|---:|
| `holidays-api` | BenchmarkCalendar2026 | 19546 | 8992 | 67 |
| `invoice-gen` | BenchmarkInvoiceWithHTML | 19614 | 24713 | 219 |
| `postal-api` | BenchmarkPostalLookup | 95.49 | 8 | 1 |
| `jlpt-quiz-api` | BenchmarkFilterN5 | 267876 | 293488 | 11 |
| `kintai-api` | BenchmarkEveningShift | 365.9 | 192 | 1 |
| `price-tracker` | BenchmarkSummarize500 | 2412 | 0 | 0 |
| `furigana` | BenchmarkInjectFurigana | 30269 | 24024 | 165 |

## Reproducing this run

Run `bash scripts/report-go.sh` at the repository root with Go 1.26, Bash, awk and sort.
Open `reports/<module>.html` to inspect uncovered lines. The [verification workflow](../.github/workflows/go-verify.yml)
writes a fresh summary on each run and publishes the HTML, profiles, raw benchmark output and summary in the
`go-reports` artifact.

This baseline used an Intel Xeon Platinum 8573C. Coverage measures statements reached by the
default tests in each module, excluding the separate PostgreSQL integration runs. CI enforces a 70% minimum for Price Tracker and 75% for JLPT, Kintai and Furigana.
Price Tracker tests use offline fixtures for all four supported marketplaces. Live page layouts
may change independently of the fixtures. The benchmark table retains the original Phase 3 baseline.

## What each benchmark measures

| Service | Operation timed |
|---|---|
| Holidays | Generate one full calendar for 2026. |
| Invoice | Calculate a four-line invoice across both tax rates and render HTML. |
| Postal | Normalize a hyphenated key and look it up in a synthetic 100,000-code index. |
| JLPT | Filter the embedded vocabulary across all five levels for N5 words. |
| Kintai | Calculate one 13:00–23:00 JST shift with a 60-minute break. |
| Price tracker | Summarize 500 hourly price observations for one listing. |
| Furigana | Annotate a short Japanese HTML paragraph and skip a code element. |

Fixture construction happens before the timed loop. No benchmark performs HTTP or database I/O.
The memory columns show bytes and allocations for the run with the median time.
Compare repeated runs on similar hardware. Shared runner load can move these numbers, so CI
uses them for observation without imposing a timing threshold.
