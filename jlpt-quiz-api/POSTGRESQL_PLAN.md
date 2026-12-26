# Sprint 12 — PostgreSQL session persistence foundation

This sprint adds **schema and compare-and-swap SQL only**. The running JLPT API continues using in-memory sessions and optional JSON checkpoints. No database driver, connection, or automatic migration has been added.

## Design

- `session_id` is the primary key; `payload` stores the complete session including cached question and opaque choice tokens.
- `revision` is an optimistic-concurrency token. Answer updates must match the previously read revision, preventing two requests from both advancing the same question.
- `updated_at` and `expires_at` support the existing 24-hour inactivity TTL.
- The expiry index supports scheduled cleanup: `DELETE FROM jlpt_quiz_sessions WHERE expires_at <= now();`.
- Migrations are explicit, not run on application startup. Take a backup before applying to any nonempty database.

## Local inspection (requires PostgreSQL)

```sh
createdb jlpt_quiz_dev
psql -v ON_ERROR_STOP=1 -d jlpt_quiz_dev -f migrations/001_sessions.sql
psql -d jlpt_quiz_dev -c '\d+ jlpt_quiz_sessions'
```

## Next increment

Add a PostgreSQL adapter behind a session repository interface, transactional answer updates with revision conflicts, Docker-based integration tests, and a safe migration path from snapshot files. Do not switch production persistence until tests and rollback are verified.


## Sprint 12B — SQL repository adapter

`postgres_sessions.go` now provides an opt-in `database/sql` adapter with `Insert`, `Load`, revision-checked `UpdateCAS`, and `DeleteExpired`. An update using a stale revision returns `ErrSessionConflict`.

**Not wired to HTTP handlers.** The application continues using in-memory sessions and optional JSON snapshots. A PostgreSQL driver, disposable database integration tests, and handler migration are still required. No production data or configuration is modified. Do not run snapshot and PostgreSQL writers for the same sessions without a migration strategy.

Run `go test ./...` and `go vet ./...` from `jlpt-quiz-api` to check compilation. These tests do not establish database integration correctness.

## Sprint 12D — opt-in adapter integration test

Use a disposable PostgreSQL database only. Apply migration 001 with psql, then run from the JLPT module:

```sh
TEST_DATABASE_URL='postgres://localhost/jlpt_quiz_test?sslmode=disable' bash scripts/test-postgres.sh
```

The script pins lib/pq v1.10.9 in a temporary module file, leaving normal builds stdlib-only. It requires network access or a cached driver, Go with race-detector support, and a running migrated database. The test exercises actual adapter calls, two concurrent writers, expiry and cleanup. It is not automatically executed by normal CI. Never use a shared or production database: cleanup deletes expired rows. No HTTP handler wiring is changed.

## Sprint 12E — disposable Docker runner

From the JLPT module, run `bash scripts/test-postgres-docker.sh`. Requires a local Docker daemon, Go with race-detector support, and access to the PostgreSQL 16 image and pinned Go driver (or cached copies). The runner creates a fresh database on an automatically assigned loopback port, applies schema 001, runs the SQL regression and live adapter tests, then removes its container and anonymous volumes. Migration 002 is a parameterized example, not executable DDL. No existing database URL is used. Do not expose the test container publicly. Live execution remains to be verified before handler migration.

## Sprint 12F — targeted live integration CI

The JLPT PostgreSQL integration workflow runs the disposable Docker runner on JLPT-related pull requests or manual dispatch. It does not use production credentials or modify runtime persistence. Require a successful integration job before proceeding with handler wiring. Standard Go verification remains separate.

## Sprint 12G — handler persistence boundary

Introduce the SessionRepository interface and a single-attempt load/mutate/CAS helper with unit tests. Conflicts propagate without retrying an answer. HTTP handlers and startup remain unchanged. Next: extract answer mutation logic and integrate a feature-flagged backend only after contract and handler tests pass. No database or snapshot migration is performed.

## Sprint 12H — answer mutation extraction

The in-memory handler retains its lock, expiry checks and response mapping. Answer validation and progression now live in applyQuizAnswer, which requires exclusive ownership of a session. Regression tests cover rejected answers leaving state unchanged. Existing handler tests remain the success-path regression suite. No backend switch or migration.

## Sprint 12I.1 — repository-backed answer service

Compose the existing CAS helper and answer mutation into an opt-in service. Map missing rows, revision conflicts and storage failures to safe HTTP errors; never return an accepted answer before commit. The SQL adapter cannot distinguish expired from absent rows. Runtime routing remains unchanged until start/current/summary and backend configuration are implemented together. No migration or driver activation.

## Sprint 12I.2 — repository lifecycle services

Add start/current/summary service functions and share summary formatting with the existing HTTP handler. Start requires an initialized cached question and returns only after insert. Reads never regenerate choice tokens or write revisions. Missing and expired SQL rows remain indistinguishable; missing cached questions fail closed. Runtime routing and default backend remain unchanged. Next: explicit backend configuration and endpoint wiring.

## Sprint 12I.3 — opt-in HTTP routing

Route start, answer, current, and summary through the configured repository. Default memory mode is unchanged. PostgreSQL requires `JLPT_SESSION_BACKEND=postgres`, `JLPT_DATABASE_URL`, and a `-tags postgres` build.

## Finish — runnable PostgreSQL backend

The tagged build now registers `github.com/lib/pq`, checks that migration 001 has been applied, and serves the quiz HTTP API from PostgreSQL. Expired SQL sessions return HTTP 410, matching the in-memory API. A background cleanup deletes expired rows. `/health` and `/api/v1/stats` report `session_backend` and `active_sessions`. Live adapter and HTTP tests run from `scripts/test-postgres.sh`. Migrations remain explicit; the process does not apply schema on startup. Default `go run .` and `docker compose up` still use in-memory sessions.
