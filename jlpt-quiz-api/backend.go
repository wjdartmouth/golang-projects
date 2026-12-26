package main

import (
	"errors"
	"net/http"
)

var activeRepository SessionRepository

func writeRepositoryResponse(w http.ResponseWriter, status int, result interface{}, failure *answerFailure) {
	if failure != nil {
		writeError(w, failure.status, failure.code, failure.message)
		return
	}
	writeJSON(w, status, result)
}

func configureSessionBackend(mode, dsn, snapshot string) (SessionRepository, func(), error) {
	noop := func() {}
	switch mode {
	case "", "memory":
		return nil, noop, nil
	case "postgres":
		if snapshot != "" {
			return nil, noop, errors.New("postgres and snapshot persistence are mutually exclusive")
		}
		if dsn == "" {
			return nil, noop, errors.New("JLPT_DATABASE_URL is required")
		}
		return openPostgres(dsn)
	default:
		return nil, noop, errors.New("unknown JLPT_SESSION_BACKEND")
	}
}
