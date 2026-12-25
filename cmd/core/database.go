package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/compat"
)

// openDatabase connects with the configured DSN. A WuMode database name falls
// back to the legacy Witchup database when the new name is absent.
func openDatabase(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	var last error
	for _, candidate := range compat.DatabaseDSNCandidates(dsn) {
		pool, err := pgxpool.New(ctx, candidate)
		if err != nil {
			last = err
			continue
		}
		if err := pool.Ping(ctx); err != nil {
			pool.Close()
			last = err
			continue
		}
		return pool, nil
	}
	if last == nil {
		last = context.Canceled
	}
	return nil, last
}
