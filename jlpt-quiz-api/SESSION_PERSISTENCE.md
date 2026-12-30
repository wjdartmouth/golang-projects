# JLPT quiz session snapshots (Sprint 11)

The JLPT API can optionally checkpoint in-memory quiz sessions to a local JSON file:

```sh
mkdir -p .local
JLPT_SESSION_SNAPSHOT=.local/jlpt-sessions.json go run .
```

The snapshot is restored on startup (if present), and saved every 30 seconds. The containing directory must already exist and be writable. Snapshots are written to a temporary file, synced, then renamed into place. The snapshot file is private (0600) on POSIX systems. Expired sessions are excluded from save and restore. An invalid snapshot version or corrupt JSON stops startup rather than silently discarding saved sessions.

**Limitations:** This is a single-process, single-writer checkpoint, **not a production database**. A crash can lose progress since the last successful checkpoint. Graceful shutdown waits for the periodic writer to stop and attempts one final checkpoint. Do not run multiple API instances against one snapshot file. For strict durability, multi-instance deployments, and transactions, use the optional PostgreSQL backend described in [README.md](./README.md). Snapshot files and PostgreSQL cannot be enabled together. The snapshot includes quiz session data and should be kept out of source control.

Validate from the `jlpt-quiz-api` directory:

```sh
go test -race ./...
go vet ./...
```
