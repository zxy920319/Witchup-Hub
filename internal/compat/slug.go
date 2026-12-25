package compat

import "strings"

var slugAlias = map[string]string{
	"witchup":               "wumode",
	"witchup-hub":           "wumode-hub",
	"witchup-assistant":     "wumode-assistant",
	"witchup-home":          "wumode-home",
	"witchup-memory":        "wumode-memory",
	"witchup-messenger":     "wumode-messenger",
	"witchup-vault":         "wumode-vault",
	"witchup-cli":           "wumode-cli",
	"witchup-deck":          "wumode-deck",
	"witchup-collaboration": "wumode-collaboration",
}

var displayAlias = map[string]string{
	"Witchup Hub":       "WuMode Hub",
	"Witchup Vault":     "WuMode Vault",
	"Witchup Memory":    "WuMode Memory",
	"Witchup":           "WuMode",
	"witchup":           "WuMode",
	"Witchup Assistant": "WuMode Assistant",
	"Witchup Home":      "WuMode Home",
	"Witchup Messenger": "WuMode Messenger",
}

var repoAlias = map[string]string{
	"zxy920319/Witchup-Hub":    "zxy920319/WuMode-Hub",
	"zxy920319/Witchup-Memory": "zxy920319/WuMode-Memory",
	"zxy920319/Witchup-Client": "zxy920319/WuMode-Cli",
	"zxy920319/Witchup-Cli":    "zxy920319/WuMode-Cli",
	"zxy920319/witchup":        "zxy920319/WuMode-Deck",
	"zxy920319/Witchup":        "zxy920319/WuMode-Deck",
}

// CanonicalSlug maps a legacy project or space slug to the WuMode slug.
func CanonicalSlug(slug string) string {
	if next, ok := slugAlias[slug]; ok {
		return next
	}
	return slug
}

// SlugsMatch reports whether two slugs name the same project during upgrade.
func SlugsMatch(a, b string) bool {
	return CanonicalSlug(a) == CanonicalSlug(b)
}

// CanonicalDisplay maps leftover Witchup display names.
func CanonicalDisplay(name string) string {
	if next, ok := displayAlias[name]; ok {
		return next
	}
	return name
}

// CanonicalRepo maps a renamed GitHub full name. Numeric repository IDs stay unchanged.
func CanonicalRepo(fullName string) string {
	if next, ok := repoAlias[fullName]; ok {
		return next
	}
	if next, ok := repoAlias[strings.TrimSpace(fullName)]; ok {
		return next
	}
	return fullName
}

const (
	CoreURI               = "wumode-core://"
	LegacyCoreURI         = "witchup-core://"
	CharterDocument       = "reference:wumode-collaboration"
	LegacyCharterDocument = "reference:witchup-collaboration"
	CharterSpace          = "wumode"
	LegacyCharterSpace    = "witchup"
)

// CanonicalURI rewrites a legacy Core URI to the WuMode scheme.
func CanonicalURI(uri string) string {
	if strings.HasPrefix(uri, LegacyCoreURI) {
		return CoreURI + strings.TrimPrefix(uri, LegacyCoreURI)
	}
	return uri
}

// URIHasPrefix accepts either Core URI scheme.
func URIHasPrefix(uri, prefix string) bool {
	return strings.HasPrefix(uri, prefix) || strings.HasPrefix(CanonicalURI(uri), CanonicalURI(prefix))
}
