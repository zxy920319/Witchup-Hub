package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/compat"
)

// openDatabase connects with the configured DSN. A WuMode database name falls
// back to the legacy Witchup database when the new name is absent.
func openDatabase(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	candidates := compat.DatabaseDSNCandidates(dsn)
	if len(candidates) == 0 {
		return nil, errors.New("empty database configuration")
	}
	var last error
	for i, candidate := range candidates {
		config, err := pgxpool.ParseConfig(candidate)
		if err != nil {
			return nil, err
		}
		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			return nil, err
		}
		if err := pool.Ping(ctx); err != nil {
			pool.Close()
			// Only a missing database makes the next candidate meaningful.
			// Authentication, capacity, TLS and connectivity errors must not
			// silently redirect writes to the previous database.
			if i+1 < len(candidates) && missingDatabase(err) {
				last = err
				continue
			}
			return nil, err
		}
		return pool, nil
	}
	if last == nil {
		last = context.Canceled
	}
	return nil, last
}

func missingDatabase(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "3D000"
}
