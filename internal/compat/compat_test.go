package compat

import (
	"net/http"
	"testing"
)

func TestGetenvPrefersWuMode(t *testing.T) {
	t.Setenv("WUMODE_CORE_ADDR", "127.0.0.1:1")
	t.Setenv("WITCHUP_CORE_ADDR", "127.0.0.1:2")
	if got := Getenv("WUMODE_CORE_ADDR"); got != "127.0.0.1:1" {
		t.Fatal(got)
	}
}

func TestGetenvAcceptsWitchup(t *testing.T) {
	t.Setenv("WITCHUP_CORE_ADDR", "127.0.0.1:9")
	if got := Getenv("WUMODE_CORE_ADDR"); got != "127.0.0.1:9" {
		t.Fatal(got)
	}
	if _, ok := LookupEnv("WUMODE_CORE_ADDR"); !ok {
		t.Fatal("legacy env was ignored")
	}
}

func TestSingleHeaderAcceptsLegacyAndDual(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "https://core.test/", nil)
	r.Header.Set(LegacyVersionHeader, "1")
	if !SingleHeader(r, VersionHeader, LegacyVersionHeader, "1") {
		t.Fatal("legacy version header rejected")
	}
	r.Header.Set(VersionHeader, "1")
	if !SingleHeader(r, VersionHeader, LegacyVersionHeader, "1") {
		t.Fatal("matching dual version headers rejected")
	}
	r.Header.Set(VersionHeader, "2")
	if SingleHeader(r, VersionHeader, LegacyVersionHeader, "1") {
		t.Fatal("conflicting version headers accepted")
	}
	r.Header.Del(LegacyVersionHeader)
	r.Header.Add(VersionHeader, "1")
	if SingleHeader(r, VersionHeader, LegacyVersionHeader, "1") {
		t.Fatal("duplicate values under one name accepted")
	}
}

func TestSetHeaderWritesBothNames(t *testing.T) {
	h := make(http.Header)
	SetHeader(h, VersionHeader, LegacyVersionHeader, "1")
	if len(h.Values(VersionHeader)) != 1 || len(h.Values(LegacyVersionHeader)) != 1 {
		t.Fatalf("header aliases not both written: %#v", h)
	}
}

func TestSlugAndRepoAliases(t *testing.T) {
	if CanonicalSlug("witchup-hub") != "wumode-hub" || !SlugsMatch("witchup", "wumode") {
		t.Fatal("slug alias")
	}
	if CanonicalRepo("zxy920319/Witchup-Hub") != "zxy920319/WuMode-Hub" {
		t.Fatal("repo alias")
	}
	if CanonicalDisplay("Witchup Hub") != "WuMode Hub" {
		t.Fatal("display alias")
	}
	if CanonicalURI("witchup-core://ticket/a") != "wumode-core://ticket/a" {
		t.Fatal("uri alias")
	}
}
