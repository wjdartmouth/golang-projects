//go:build !postgres

package main

import "errors"

func openPostgres(string) (SessionRepository, func(), error) {
	return nil, func() {}, errors.New("PostgreSQL backend requires building with -tags postgres")
}
