# Disposable PostgreSQL schema regression

This test validates the SQL-level insert, revision compare-and-swap, stale-revision rejection, expiry rejection, and cleanup contract introduced in Sprints 12A–12B. It does **not** validate the Go adapter against a live database.

Requires PostgreSQL 14+ and `psql`. Use a **disposable** database; do not point these commands at production.

```sh
createdb jlpt_quiz_test
psql -X -v ON_ERROR_STOP=1 -d jlpt_quiz_test -f migrations/001_sessions.sql
psql -X -v ON_ERROR_STOP=1 -d jlpt_quiz_test -f migrations/test_sessions.sql
dropdb jlpt_quiz_test
```

The regression uses a transaction that always rolls back, including fixture inserts. The schema migration persists in the disposable database until it is dropped.

Next: add a PostgreSQL driver and integration tests invoking the actual Go repository adapter; only then consider a feature-flagged handler migration.
