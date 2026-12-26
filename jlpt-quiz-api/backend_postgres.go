//go:build postgres

package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/lib/pq"
)

func openPostgres(dsn string) (SessionRepository, func(), error) {
	noop := func() {}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, noop, errors.New("cannot initialize PostgreSQL driver")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, noop, errors.New("PostgreSQL connection failed")
	}
	repo := PostgresSessionRepository{DB: db}
	if err = repo.Ready(ctx); err != nil {
		db.Close()
		return nil, noop, errors.New("PostgreSQL schema is missing; apply migrations/001_sessions.sql")
	}
	return repo, func() { db.Close() }, nil
}
