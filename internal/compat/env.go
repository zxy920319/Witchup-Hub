// Package compat reads WuMode names and still accepts Witchup names during upgrade.
package compat

import (
	"os"
	"strings"
)

func legacyEnv(key string) string {
	if strings.HasPrefix(key, "WUMODE_") {
		return "WITCHUP_" + strings.TrimPrefix(key, "WUMODE_")
	}
	return ""
}

// Getenv prefers the WuMode variable and falls back to the matching Witchup name.
func Getenv(key string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	if old := legacyEnv(key); old != "" {
		return os.Getenv(old)
	}
	return os.Getenv(key)
}

// LookupEnv reports whether either the WuMode or legacy Witchup variable is set.
func LookupEnv(key string) (string, bool) {
	if v, ok := os.LookupEnv(key); ok {
		return v, true
	}
	if old := legacyEnv(key); old != "" {
		return os.LookupEnv(old)
	}
	return "", false
}
