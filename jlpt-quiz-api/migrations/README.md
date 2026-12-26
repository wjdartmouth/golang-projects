# JLPT PostgreSQL schema

Apply this schema to a disposable or dedicated database before starting the quiz API with `JLPT_SESSION_BACKEND=postgres`. The application does **not** run migrations automatically.

Requires PostgreSQL 14+.

```sh
createdb jlpt_quiz
psql -X -v ON_ERROR_STOP=1 -d jlpt_quiz -f migrations/001_sessions.sql
```

`002_session_cas.sql` is a parameterized compare-and-swap example, not executable DDL.

## Disposable SQL regression

This test validates insert, revision compare-and-swap, stale-revision rejection, expiry rejection, and cleanup. Use a **disposable** database; do not point these commands at production.

```sh
createdb jlpt_quiz_test
psql -X -v ON_ERROR_STOP=1 -d jlpt_quiz_test -f migrations/001_sessions.sql
psql -X -v ON_ERROR_STOP=1 -d jlpt_quiz_test -f migrations/test_sessions.sql
dropdb jlpt_quiz_test
```

The regression uses a transaction that always rolls back, including fixture inserts. The schema migration persists in the disposable database until it is dropped.

Live Go adapter and HTTP tests: `TEST_DATABASE_URL=... bash scripts/test-postgres.sh` or `bash scripts/test-postgres-docker.sh`.
