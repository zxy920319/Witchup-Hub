package main

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMissingDatabaseIsTheOnlyFallbackCondition(t *testing.T) {
	if !missingDatabase(&pgconn.PgError{Code: "3D000"}) {
		t.Fatal("missing database was not recognized")
	}
	for _, err := range []error{
		errors.New("connection refused"),
		&pgconn.PgError{Code: "28P01"},
		&pgconn.PgError{Code: "53300"},
	} {
		if missingDatabase(err) {
			t.Fatalf("fallback allowed for %v", err)
		}
	}
}
