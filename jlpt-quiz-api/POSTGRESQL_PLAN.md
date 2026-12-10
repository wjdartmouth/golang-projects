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
