package compat

import (
	"net/url"
	"strings"
)

const (
	DatabaseName       = "wumode"
	LegacyDatabaseName = "witchup"
)

// DatabaseDSNCandidates prefers the configured DSN. When it names the WuMode
// database, the legacy Witchup database is tried next so existing installs keep
// working until an operator rename.
func DatabaseDSNCandidates(dsn string) []string {
	if dsn == "" {
		return nil
	}
	if legacy := LegacyDatabaseDSN(dsn); legacy != dsn {
		return []string{dsn, legacy}
	}
	return []string{dsn}
}

// LegacyDatabaseDSN rewrites a WuMode database name to the Witchup name.
// Other DSNs are returned unchanged.
func LegacyDatabaseDSN(dsn string) string {
	if rewritten, ok := rewriteKeywordDB(dsn, DatabaseName, LegacyDatabaseName); ok {
		return rewritten
	}
	if rewritten, ok := rewriteURLDB(dsn, DatabaseName, LegacyDatabaseName); ok {
		return rewritten
	}
	return dsn
}

func rewriteKeywordDB(dsn, from, to string) (string, bool) {
	fields := strings.Fields(dsn)
	changed := false
	for i, field := range fields {
		key, value, ok := strings.Cut(field, "=")
		if !ok || !strings.EqualFold(key, "dbname") {
			continue
		}
		if strings.Trim(value, `"'`) != from {
			continue
		}
		fields[i] = key + "=" + to
		changed = true
	}
	if !changed {
		return dsn, false
	}
	return strings.Join(fields, " "), true
}

func rewriteURLDB(dsn, from, to string) (string, bool) {
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return dsn, false
	}
	name := strings.TrimPrefix(u.Path, "/")
	if name != from {
		return dsn, false
	}
	u.Path = "/" + to
	return u.String(), true
}
