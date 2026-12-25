package compat

import "testing"

func TestDatabaseDSNCandidatesFallBackFromWuMode(t *testing.T) {
	got := DatabaseDSNCandidates("host=/var/run/postgresql user=nobody dbname=wumode sslmode=disable")
	if len(got) != 2 || got[0] != "host=/var/run/postgresql user=nobody dbname=wumode sslmode=disable" || got[1] != "host=/var/run/postgresql user=nobody dbname=witchup sslmode=disable" {
		t.Fatalf("%q", got)
	}
	got = DatabaseDSNCandidates("postgres://postgres@127.0.0.1:5432/wumode?sslmode=disable")
	if len(got) != 2 || got[1] != "postgres://postgres@127.0.0.1:5432/witchup?sslmode=disable" {
		t.Fatalf("%q", got)
	}
}

func TestDatabaseDSNCandidatesKeepExplicitLegacyName(t *testing.T) {
	dsn := "host=/tmp dbname=witchup"
	got := DatabaseDSNCandidates(dsn)
	if len(got) != 1 || got[0] != dsn {
		t.Fatalf("%q", got)
	}
}
