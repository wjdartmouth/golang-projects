# Go × 日本 — Japanese Market Go Portfolio

Seven Go HTTP services for real Japanese-domain problems:
national holidays, qualified invoices (インボイス制度), Japan Post lookup,
JLPT quizzes, labor-law attendance (労働基準法), e-commerce
price tracking, and furigana injection middleware.

Each service is a stdlib-first `net/http` app (Go 1.26), exposes a JSON
REST API and `/health`, and can be run with `go run .` or Docker.

[Portfolio and browser demos](https://wjdartmouth.github.io/golang-projects/) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/)

This is a personal portfolio collection, not a single deployable
microservices platform. Data is in-memory unless noted. Kintai supports PostgreSQL with bearer authentication and role-based access. The JLPT quiz supports JSON snapshots and PostgreSQL.

[![Go Version](https://img.shields.io/badge/Go-1.26-00AED8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-gold)](./LICENSE)
[![Services](https://img.shields.io/badge/Services-7-crimson)](#projects)
[![CGO](https://img.shields.io/badge/CGO-free-brightgreen)](#tech-stack)

---

[Architecture and engineering decisions](docs/architecture.md) · [OpenAPI reference](docs/openapi/README.md) · [Coverage and benchmarks](docs/measurements.md)

## Browser demos

Try the [Furigana editor](https://wjdartmouth.github.io/golang-projects/furigana/demo.html) or open a dashboard below. The [JLPT quiz](jlpt-quiz-api/README.md) requires a running Go service.

| [Kintai attendance](https://wjdartmouth.github.io/golang-projects/kintai-api/dashboard.html) | [Price tracker](https://wjdartmouth.github.io/golang-projects/price-tracker/dashboard.html) |
|---|---|
| [![Kintai attendance, employee hours and leave dashboard](docs/screenshots/kintai-api.png)](docs/screenshots/kintai-api.png) | [![Price tracker with marketplace comparisons and recent alerts](docs/screenshots/price-tracker.png)](docs/screenshots/price-tracker.png) |

Both dashboards run locally with embedded sample data. Select a screenshot to view it full size.

## Table of Contents

- [Projects](#projects)
- [Repository Structure](#repository-structure)
- [Quick Start](#quick-start)
- [Verification](#verification)
- [Tech Stack](#tech-stack)
- [Design Principles](#design-principles)
- [License](#license)

---

## Projects

| # | Service | Folder | Port | Deps | Docs |
|---|---------|--------|------|------|------|
| 01 | 祝日 API | [holidays-api](./holidays-api/) | 8080 | stdlib | [README](./holidays-api/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=holidays-api) |
| 02 | 請求書 API | [invoice-gen](./invoice-gen/) | 8081 | stdlib | [README](./invoice-gen/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=invoice-gen) |
| 03 | 郵便番号 API | [postal-api](./postal-api/) | 8082 | x/text | [README](./postal-api/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=postal-api) |
| 04 | JLPT クイズ | [jlpt-quiz-api](./jlpt-quiz-api/) | 8083 | stdlib; optional lib/pq | [README](./jlpt-quiz-api/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=jlpt-quiz-api) |
| 05 | 勤怠管理 API | [kintai-api](./kintai-api/) | 8084 | lib/pq | [README](./kintai-api/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=kintai-api) · [dashboard](https://wjdartmouth.github.io/golang-projects/kintai-api/dashboard.html) |
| 06 | 価格追跡 | [price-tracker](./price-tracker/) | 8085 | x/net, x/text | [README](./price-tracker/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=price-tracker) · [dashboard](https://wjdartmouth.github.io/golang-projects/price-tracker/dashboard.html) |
| 07 | 振仮名 MW | [furigana](./furigana/) | 8086 | x/net | [README](./furigana/README.md) · [Swagger UI](https://wjdartmouth.github.io/golang-projects/api/?service=furigana) · [demo](https://wjdartmouth.github.io/golang-projects/furigana/demo.html) |

### 01 — 祝日 API (Japanese Holidays)

Models Japan’s national holidays using fixed dates, Happy Monday rules, equinox approximations and 振替休日 chaining. Verify exceptional dates against the official calendar. Check whether a date is a business day, or ask for the next working day after weekends and holidays.

See [holidays-api/README.md](./holidays-api/README.md) for endpoints. Run with `cd holidays-api && go run .` (port 8080).

### 02 — 請求書 API (Invoice Generator)

Builds sample invoices for the **インボイス制度** with 10% standard and 8% reduced consumption tax, per-line itemization, registration-number display, and tax-rate subtotals. Returns JSON or print-ready HTML (Noto Sans JP, `@media print`).

See [invoice-gen/README.md](./invoice-gen/README.md) for the request body and endpoints. Run with `cd invoice-gen && go run .` (port 8081), then open `/api/v1/invoice/preview`.

### 03 — 郵便番号 API (Postal Code Lookup)

Looks up addresses by Japan Post postal code. Accepts hyphenated or 7-digit codes, searches address and kana fields, and protects the in-memory map with `sync.RWMutex`. Starts with 15 built-in sample records when `KEN_ALL.CSV` is not present; set `POSTAL_CSV` to load the official dataset at startup.

See [postal-api/README.md](./postal-api/README.md) for endpoints and CSV setup. Run with `cd postal-api && go run .` (port 8082).

### 04 — JLPT クイズ (JLPT Quiz API)

A quiz engine for JLPT N5–N1 with **7,811 vocabulary items, 2,383 kanji, and 526 grammar points** adapted from [OpenJLPT](https://github.com/evanclan/OpenJLPT). Supports vocabulary, kanji, and grammar quiz modes with server-side scoring. The process serves the browser demo at `/`. **Start the Go server and open `http://localhost:8083`**. The adapted dataset is **CC BY-SA 4.0**, separately from the MIT-licensed application code; see [data attribution](./jlpt-quiz-api/data/NOTICE.md).

Default sessions stay in memory. Optional JSON snapshots (`JLPT_SESSION_SNAPSHOT`) checkpoint a single process. Optional PostgreSQL persistence requires a `-tags postgres` build, `JLPT_SESSION_BACKEND=postgres`, and `JLPT_DATABASE_URL`. Expired sessions return HTTP 410.

See [jlpt-quiz-api/README.md](./jlpt-quiz-api/README.md) for the quiz flow, snapshots, and PostgreSQL setup. Run with `cd jlpt-quiz-api && go run .` (port 8083).

### 05 — 勤怠管理 API (Attendance Management)

Attendance, overtime, and paid-leave workflows aligned with **労働基準法** articles 32, 34, 37, and 39, plus 36協定-style monthly overtime alerts. Includes clock-in/out, leave approval, and monthly summaries. Daily overtime is hours worked beyond 8. `dashboard.html` is a standalone browser mock with embedded sample data; open the file directly.

See [kintai-api/README.md](./kintai-api/README.md) for endpoints and the tenure table. Run with `cd kintai-api && KINTAI_DEMO=1 go run .` (port 8084).

### 06 — 価格追跡 (Price Tracker)

Monitors product prices on 楽天市場, Yahoo!ショッピング, Amazon.co.jp and メルカリ. The au PAYマーケット entry has metadata only. Handles Shift-JIS / EUC-JP pages, polite delays, target-price / drop / all-time-low / back-in-stock alerts, and a CLI scrape mode. Also available as a [standalone repository](https://github.com/wjdartmouth/price-tracker); the copy in this collection lives at `price-tracker/`. `dashboard.html` is a standalone browser mock; open the file directly.

See [price-tracker/README.md](./price-tracker/README.md) for API, CLI, and environment variables. Run with `cd price-tracker && go run .` (port 8085, overridable with `PORT`).

### 07 — 振仮名ミドルウェア (Furigana Injection)

HTTP middleware and a small demo server that wrap kanji in HTML with `<ruby>` annotations. Ships with a built-in dictionary and a pluggable `Annotator` interface (MeCab or Kuromoji can be swapped in). The code is `package main` in one file — copy the types into your own service, or run this directory as a server; it is not a separately importable library module. `demo.html` is a standalone browser demo that runs without the Go process.

See [furigana/README.md](./furigana/README.md) for API, CLI, and skip rules. Start the server with `cd furigana && go run . serve` (port 8086, overridable with `PORT`).

---

## Repository Structure

```
golang-projects/
│
├── holidays-api/          # 01 — 祝日 API
│   ├── main.go
│   ├── main_test.go
│   ├── go.mod
│   ├── Dockerfile
│   └── README.md
│
├── invoice-gen/           # 02 — 請求書 API
│   ├── main.go
│   ├── main_test.go
│   ├── go.mod
│   ├── Dockerfile
│   └── README.md
│
├── postal-api/            # 03 — 郵便番号 API
│   ├── main.go
│   ├── main_test.go
│   ├── go.mod
│   ├── Dockerfile
│   └── README.md
│
├── jlpt-quiz-api/         # 04 — JLPT クイズ
│   ├── main.go            # HTTP サーバー・クイズエンジン
│   ├── demo.html          # / で配信されるデモ UI
│   ├── data/              # OpenJLPT 由来の埋め込み JSON
│   ├── migrations/        # PostgreSQL スキーマ
│   ├── scripts/           # データ更新・PostgreSQL テスト
│   ├── SESSION_PERSISTENCE.md
│   ├── go.mod
│   ├── go.sum
│   ├── Dockerfile
│   └── README.md
│
├── kintai-api/            # 05 — 勤怠管理 API
│   ├── main.go
│   ├── dashboard.html     # スタンドアロンのモック UI
│   ├── go.mod
│   ├── Dockerfile
│   └── README.md
│
├── price-tracker/         # 06 — 価格追跡サービス
│   ├── main.go
│   ├── dashboard.html     # スタンドアロンのモック UI
│   ├── go.mod
│   ├── go.sum
│   ├── Dockerfile
│   └── README.md
│
├── furigana/              # 07 — 振仮名ミドルウェア
│   ├── main.go
│   ├── demo.html          # サーバー不要のデモ UI
│   ├── go.mod
│   ├── go.sum
│   ├── Dockerfile
│   └── README.md
│
├── httpkit/                # HTTP limits, logging, errors and shutdown
├── api/                   # Swagger UI for all seven services
├── assets/                # Portfolio styles and illustrations
├── docs/                  # API specifications, diagrams, measurements and screenshots
├── scripts/               # Verify modules and generate coverage and benchmark reports
├── .github/workflows/     # Go verify, JLPT PostgreSQL, Jekyll
├── docker-compose.yml     # Starts all 7 services; optional JLPT PostgreSQL profile
├── index.html             # GitHub Pages overview
├── .gitattributes
├── .gitignore
├── README.md              # This file
└── LICENSE
```

---

## Quick Start

### Run everything with Docker Compose

```bash
git clone https://github.com/wjdartmouth/golang-projects.git
cd golang-projects
docker compose up --build
```

All seven services start on consecutive ports. Kintai runs in unauthenticated demo mode on host loopback. See [Kintai access and storage](kintai-api/README.md#configuring-access-and-storage) for the authenticated PostgreSQL profile. The default JLPT service keeps sessions in memory.

| Service | Port | Path |
|---------|------|------|
| 祝日 API | 8080 | `http://localhost:8080` |
| 請求書 API | 8081 | `http://localhost:8081` |
| 郵便番号 API | 8082 | `http://localhost:8082` |
| JLPT クイズ | 8083 | `http://localhost:8083` |
| 勤怠管理 API | 8084 | `http://localhost:8084` |
| 価格追跡 | 8085 | `http://localhost:8085` |
| 振仮名 MW | 8086 | `http://localhost:8086` |

To run the JLPT quiz against PostgreSQL, use the `jlpt-postgres` profile. That profile binds the same host port 8083, so start it in place of the default JLPT service:

```bash
docker compose --profile jlpt-postgres up --build \
  holidays-api invoice-gen postal-api kintai-api price-tracker furigana \
  jlpt-db jlpt-quiz-postgres
```

### Run a single service

```bash
# Most services
cd holidays-api
go run .

# Furigana needs the serve subcommand
cd furigana
go run . serve

# JLPT with PostgreSQL (schema first)
cd jlpt-quiz-api
psql -X -v ON_ERROR_STOP=1 -d jlpt_quiz -f migrations/001_sessions.sql
JLPT_SESSION_BACKEND=postgres \
JLPT_DATABASE_URL='postgres://localhost/jlpt_quiz?sslmode=disable' \
go run -tags postgres .
```

Keep the sibling `httpkit/` module in the checkout. Go downloads external dependencies on the first build. Docker builds use the repository root as their context, for example `docker build -f postal-api/Dockerfile -t postal-api .`. PostgreSQL sessions require `go run -tags postgres .`; the default `go run .` build keeps the in-memory store.

### Health checks

```bash
for port in 8080 8081 8082 8083 8084 8085 8086; do
  echo -n "Port $port: "
  curl -s "http://localhost:$port/health" | jq -r '.status // .service'
done
```

---

## HTTP behavior

All seven services share [httpkit](httpkit/). It emits structured JSON logs with Go's `log/slog`, omitting raw request paths, queries, bodies and tokens from request logs. Servers limit headers to 64 KiB and request bodies to 2 MiB. Read-header, read, write and idle timeouts are 5, 15, 30 and 60 seconds. On SIGINT or SIGTERM, each server allows up to 20 seconds for active requests to finish.

JSON handlers expect one object with known fields. API errors use `{"error":"code","message":"description"}`. Kintai protects employee data with role-based access. The six other services expose public demo APIs. Use a trusted gateway for access control, TLS and rate limiting before exposing them externally.

## Verification

Requires Go 1.26 or newer and Bash. From the repository root:

```bash
bash scripts/verify-go.sh
```

The script runs `go build ./...`, `go test ./...`, and `go vet ./...` in all seven service modules and the shared HTTP module. Every module includes automated tests. The price tracker uses a simulated HTTP response for its scheduler test.

GitHub Actions checks formatting with `gofmt` and runs the tests with the Go race detector. To run those tests locally, use a supported platform with cgo enabled and a C compiler installed.

```bash
VERIFY_RACE=1 bash scripts/verify-go.sh
```

Generate HTML coverage for each module and run the seven [benchmarks](docs/measurements.md) locally.

```bash
bash scripts/report-go.sh
cat reports/summary.md
```

[GitHub Actions](https://github.com/wjdartmouth/golang-projects/actions/workflows/go-verify.yml) publishes the summary and a downloadable `go-reports` artifact with profiles, HTML and raw benchmark results. CI also validates all seven [OpenAPI specifications](docs/openapi/README.md).

CI requires 70% statement coverage for Price Tracker and 75% for Furigana, JLPT and Kintai. The [security workflow](.github/workflows/go-security.yml) runs on pull requests, pushes to main and weekly. It checks every Go module and the optional JLPT PostgreSQL build. [Dependabot](.github/dependabot.yml) checks Go dependencies, Docker base images and GitHub Actions weekly.

Run the same vulnerability checks locally with the Go binary directory on your path.

```bash
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
PATH="$(go env GOPATH)/bin:$PATH" bash scripts/scan-go.sh
```

CI also exercises Kintai against a disposable PostgreSQL 17 database. A separate JLPT PostgreSQL workflow runs when `jlpt-quiz-api/` or `httpkit/` changes. Run the JLPT adapter tests against a disposable, migrated database.

```bash
cd jlpt-quiz-api
TEST_DATABASE_URL='postgres://...' bash scripts/test-postgres.sh
```

---

## Tech Stack

| Component | Detail |
|-----------|--------|
| **Language** | Go 1.26 |
| **HTTP** | `net/http` standard library — no web framework |
| **JSON** | `encoding/json` standard library |
| **Concurrency** | `sync.RWMutex` in-memory stores; JLPT PostgreSQL sessions use compare-and-swap revisions |
| **Persistence** | Kintai and JLPT support PostgreSQL. JLPT also supports JSON checkpoints |
| **HTML parsing** | `golang.org/x/net/html` (furigana middleware, price tracker) |
| **Charset decoding** | `golang.org/x/text` — Shift-JIS (postal API and price tracker), EUC-JP (price tracker) |
| **Containers** | Multi-stage Docker builds; non-root scratch images |
| **CGO** | None — all services compile with `CGO_ENABLED=0` |
| **Docs** | Bilingual README (Japanese + English) in every project folder |

External dependencies are intentionally minimal. Default builds of three services use only the Go standard library. Kintai uses `github.com/lib/pq`. The price tracker and furigana middleware use `golang.org/x/net`. The postal API and price tracker use `golang.org/x/text`. `jlpt-quiz-api` stays stdlib-only unless it is built with `-tags postgres`, which adds `github.com/lib/pq` for optional session storage.

---

## Design Principles

**Stdlib first.** The default answer to "should I add a package?" is no. Every external dependency is a deployment constraint, a security surface, and a maintenance burden. This portfolio shows that HTTP routing, JSON serialization and concurrency are available in the Go standard library without a framework.

**Japanese law as code.** Three projects model selected Japanese rules in Go. The attendance API encodes 労働基準法 articles 32, 34, 37, and 39 as calculation functions; the invoice generator itemizes 10% and 8% rates for the 2023 インボイス制度; the holiday API derives public holiday dates from 国民の祝日に関する法律. Verify the applicable rules and exceptions before using these examples for payroll, invoicing or business calendars.

**Interface-driven extensibility.** The furigana middleware's `Annotator` interface lets you substitute MeCab, Kuromoji, or a cloud NLP API without touching the HTTP layer. The price tracker's platform scrapers share a common `ScrapeProduct` dispatcher. JLPT quiz sessions go through a `SessionRepository` so memory, snapshots, and PostgreSQL can share the same HTTP handlers.

**Encoding awareness.** Legacy Japanese systems frequently produce Shift-JIS and EUC-JP output. The price tracker detects the charset from the `Content-Type` response header and decodes it before HTML parsing — a real-world problem that most scraping tutorials skip over.

**Concurrency safety.** In-memory stores use `sync.RWMutex` with explicit lock discipline: read operations hold `RLock`, write operations hold the full `Lock`. The postal code API is designed for concurrent lookups on a single instance without data races. JLPT PostgreSQL sessions use revision compare-and-swap so concurrent answers cannot silently overwrite each other.

**Bilingual documentation.** Every project has a Japanese + English README, and API field names and error messages are written to be readable by both Japanese- and English-speaking developers.

---

## License

MIT License — see [LICENSE](./LICENSE) for details.

---

*Published on [GitHub](https://github.com/wjdartmouth)*
