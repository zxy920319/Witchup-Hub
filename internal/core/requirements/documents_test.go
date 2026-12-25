package requirements_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/requirements"
)

func TestRequirementsPublicationParity(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "api", "compat", "versioned-requirements.json"))
	must(t, err)
	var f struct{ OriginalTitle, OriginalBody, SecondTitle, SecondBody, NormalizedBody, OriginalSource, UpdatedSource string }
	must(t, json.Unmarshal(b, &f))
	p := requirements.NewProject("project", "Default instructions", func(id string) bool { return id == "ticket" })
	now := time.Unix(100, 0)
	ref, err := p.SaveReference(requirements.Reference{ID: "reference", Kind: requirements.URL, Title: "Source", Locator: f.OriginalSource, Provenance: "Owner source", AccessCondition: "Public", Language: "en", TicketIDs: []string{"ticket"}}, 0)
	must(t, err)
	doc, err := p.CreateSpec("spec", requirements.Draft{Title: f.OriginalTitle, Body: f.OriginalBody}, ref.ID, "original", "owner")
	must(t, err)
	first, err := p.Publish(doc.ID, doc.Version, "owner", "Initial requirements", now)
	must(t, err)
	if first.Number != 1 || first.Body != f.NormalizedBody || first.SourceReferenceID != ref.ID {
		t.Fatalf("invalid first revision: %+v", first)
	}
	ref.Locator = f.UpdatedSource
	ref.SpecIDs = []string{doc.ID}
	_, err = p.SaveReference(ref, ref.Version)
	must(t, err)
	doc, err = p.Document(doc.ID)
	must(t, err)
	doc, err = p.SaveDraft(doc.ID, doc.Version, requirements.Draft{Title: f.SecondTitle, Body: f.SecondBody})
	must(t, err)
	current, err := p.Current(doc.ID)
	must(t, err)
	if current != first {
		t.Fatal("draft edit replaced published context")
	}
	if _, err := p.Publish(doc.ID, doc.Version-1, "owner", "stale", now); !errors.Is(err, requirements.ErrVersion) {
		t.Fatalf("stale publish: %v", err)
	}
	second, err := p.Publish(doc.ID, doc.Version, "owner", "Update requirements", now.Add(time.Hour))
	must(t, err)
	preserved, err := p.Revision(doc.ID, 1)
	must(t, err)
	current, err = p.Current(doc.ID)
	must(t, err)
	if preserved != first || current != second || second.Number != 2 || second.Body != f.SecondBody || second.SHA256 == first.SHA256 {
		t.Fatal("publication failed to advance exactly once")
	}
	original, err := p.Original("original")
	must(t, err)
	if original.Source.Locator != f.OriginalSource || original.Draft.Body != f.OriginalBody || original.NormalizedSHA256 != first.SHA256 {
		t.Fatalf("original source changed: %+v", original)
	}
	original.Source.TicketIDs[0] = "tamper"
	original, err = p.Original("original")
	must(t, err)
	if original.Source.TicketIDs[0] != "ticket" {
		t.Fatal("caller mutated retained source")
	}

	instruction, err := p.Document(p.InstructionsID())
	must(t, err)
	instruction, err = p.SaveDraft(instruction.ID, instruction.Version, requirements.Draft{Body: f.OriginalBody})
	must(t, err)
	published, err := p.Publish(instruction.ID, instruction.Version, "owner", "Initial instructions", now)
	must(t, err)
	if published.Kind != requirements.Instructions || published.Body != f.NormalizedBody || published.Number != 1 {
		t.Fatalf("instruction: %+v", published)
	}
	instruction, err = p.Document(p.InstructionsID())
	must(t, err)
	instruction, err = p.SaveDraft(instruction.ID, instruction.Version, requirements.Draft{Body: f.SecondBody})
	must(t, err)
	newer, err := p.Publish(instruction.ID, instruction.Version, "owner", "Update instructions", now)
	must(t, err)
	old, err := p.Revision(instruction.ID, 1)
	must(t, err)
	if newer.Number != 2 || old != published {
		t.Fatal("instruction history changed")
	}
}

func TestToolManifestKeepsCredentialsOutAndRevisionsImmutable(t *testing.T) {
	p := requirements.NewProject("project", "", nil)
	now := time.Unix(100, 0)
	a := requirements.ToolRequirement{ID: "a", Kind: "skill", Name: "Sample", Version: "1.2.3", Source: "https://example.test/skill", Purpose: "Example", SHA256: strings.Repeat("a", 64)}
	b := a
	b.ID, b.Kind, b.Name = "b", "mcp", "Server"
	b.Adapters = []string{"link_only", "codex"}
	first, err := p.PublishManifest(0, []requirements.ToolRequirement{b, a}, "owner", now)
	must(t, err)
	if first.Revision != 1 || first.Entries[0].ID != "a" {
		t.Fatal("tool manifest did not normalize order")
	}
	b.Adapters[0] = "changed"
	first.Entries[0].Adapters[0] = "changed"
	b.Adapters = []string{"codex", "link_only"}
	replay, err := p.PublishManifest(1, []requirements.ToolRequirement{a, b}, "owner", now)
	must(t, err)
	if replay.Revision != 1 || replay.Entries[0].Adapters[0] != "codex" {
		t.Fatal("identical manifest should keep revision and history")
	}
	for _, source := range []string{"https://user:fixture@example.test/skill", "https://example.test/skill?token=fixture", "https://example.test/skill#fixture"} {
		changed := a
		changed.Source = source
		if _, err := p.PublishManifest(1, []requirements.ToolRequirement{changed}, "owner", now); !errors.Is(err, requirements.ErrInvalid) {
			t.Fatalf("unsafe tool source was accepted: %v", err)
		}
	}
	if p.CurrentManifest().Revision != 1 {
		t.Fatal("invalid source changed the current revision")
	}
}

func TestDecisionHistoryAndScopedReferences(t *testing.T) {
	p := requirements.NewProject("project", "", func(id string) bool { return id == "ticket" })
	now := time.Unix(100, 0)
	first, err := p.RecordDecision("first", "ticket", "owner", "Use the baseline", now)
	must(t, err)
	second, err := p.RecordDecision("second", "ticket", "owner", "Approve revision two", now)
	must(t, err)
	copy := p.Decisions("ticket")
	copy[0].Body = "tamper"
	actual := p.Decisions("ticket")
	if actual[0] != first || actual[1] != second || second.Version != 2 {
		t.Fatal("lost decision history")
	}
	ref := requirements.Reference{ID: "ref", Kind: requirements.URL, Title: "Link", Locator: "https://example.test/doc", Provenance: "Owner", Language: "en", AccessCondition: "Public", TicketIDs: []string{"different-project"}}
	if _, err := p.SaveReference(ref, 0); !errors.Is(err, requirements.ErrNotFound) {
		t.Fatalf("foreign ticket reference: %v", err)
	}
	ref.TicketIDs = nil
	ref.Locator = "https://example.test/doc?access_token=fixture"
	if _, err := p.SaveReference(ref, 0); !errors.Is(err, requirements.ErrInvalid) {
		t.Fatalf("secret-bearing reference: %v", err)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestToolSourceRequiresNetworkHost(t *testing.T) {
	for _, source := range []string{
		"https:////user:fixture@example.test/skill",
		"https:user:fixture@example.test/tool",
		"https://",
		"https://:443/tool",
		"ssh:/repository",
		"git:/repository",
	} {
		t.Run(source, func(t *testing.T) {
			p := requirements.NewProject("project", "", nil)
			entry := requirements.ToolRequirement{
				ID: "skill", Kind: "skill", Name: "Example", Version: "1.2.3",
				Source: source, Purpose: "Test", SHA256: strings.Repeat("a", 64),
			}
			_, err := p.PublishManifest(0, []requirements.ToolRequirement{entry}, "owner", time.Unix(100, 0))
			if !errors.Is(err, requirements.ErrInvalid) || p.CurrentManifest().Revision != 0 {
				t.Fatalf("malformed source was not rejected atomically: %v", err)
			}
		})
	}
	p := requirements.NewProject("project", "", nil)
	for index, source := range []string{"https://example.test/skill", "ssh://git@example.test/repo", "npm:example"} {
		entry := requirements.ToolRequirement{
			ID: "skill", Kind: "skill", Name: "Example", Version: "1.2.3",
			Source: source, Purpose: "Test", SHA256: strings.Repeat("a", 64),
		}
		_, err := p.PublishManifest(uint64(index), []requirements.ToolRequirement{entry}, "owner", time.Unix(100, 0))
		must(t, err)
	}
}

func TestToolVersionRejectsUnicodeWhitespace(t *testing.T) {
	for _, version := range []string{"latest\u00a0", "1.\u20032", "1.\f2", "\ufeffmain"} {
		t.Run(version, func(t *testing.T) {
			p := requirements.NewProject("project", "", nil)
			entry := requirements.ToolRequirement{
				ID: "skill", Kind: "skill", Name: "Example", Version: version,
				Source: "https://example.test/skill", Purpose: "Test", SHA256: strings.Repeat("a", 64),
			}
			_, err := p.PublishManifest(0, []requirements.ToolRequirement{entry}, "owner", time.Unix(100, 0))
			if !errors.Is(err, requirements.ErrInvalid) || p.CurrentManifest().Revision != 0 {
				t.Fatalf("whitespace version was not rejected atomically: %v", err)
			}
		})
	}
}

func TestArchivedReferenceAllowsOnlyUnchangedRestore(t *testing.T) {
	p := requirements.NewProject("project", "", func(id string) bool { return id == "old" || id == "new" })
	ref, err := p.SaveReference(requirements.Reference{
		ID: "ref", Kind: requirements.URL, Title: "Source", Locator: "https://example.test/doc",
		Provenance: "Owner", AccessCondition: "Public", Language: "en", TicketIDs: []string{"old"},
	}, 0)
	must(t, err)
	ref.Archived = true
	archived, err := p.SaveReference(ref, ref.Version)
	must(t, err)
	for _, change := range []struct {
		name string
		edit func(*requirements.Reference)
	}{
		{"archived metadata edit", func(r *requirements.Reference) { r.Title = "Changed" }},
		{"restore with link change", func(r *requirements.Reference) { r.Archived = false; r.TicketIDs = []string{"new"} }},
		{"archived no-op", func(_ *requirements.Reference) {}},
	} {
		t.Run(change.name, func(t *testing.T) {
			attempt := archived
			change.edit(&attempt)
			_, err := p.SaveReference(attempt, archived.Version)
			if !errors.Is(err, requirements.ErrArchived) {
				t.Fatalf("expected ARCHIVED, got %v", err)
			}
			current, err := p.Reference(archived.ID)
			must(t, err)
			if current.Version != archived.Version || !current.Archived || current.Title != archived.Title || current.TicketIDs[0] != "old" {
				t.Fatalf("failed edit changed reference: %+v", current)
			}
		})
	}
	restore := archived
	restore.Archived = false
	restore.SpecIDs = []string{}
	restored, err := p.SaveReference(restore, archived.Version)
	must(t, err)
	if restored.Archived || restored.Version != archived.Version+1 || restored.TicketIDs[0] != "old" {
		t.Fatalf("unexpected restored reference: %+v", restored)
	}
}

func TestArchiveSpecWithUnfinishedTicket(t *testing.T) {
	p := requirements.NewProject("project", "", nil)
	spec, err := p.CreateSpec("spec", requirements.Draft{Title: "Requirements"}, "", "", "")
	must(t, err)
	unfinished := map[string]bool{spec.ID: true, "unrelated": true}
	hasUnfinishedTicket := func(id string) bool { return unfinished[id] }

	if _, err := p.ArchiveSpec(spec.ID, spec.Version, true, hasUnfinishedTicket); !errors.Is(err, requirements.ErrActiveExecution) {
		t.Fatalf("archive with unfinished ticket: got %v, want ACTIVE_EXECUTION", err)
	}
	current, err := p.Document(spec.ID)
	must(t, err)
	if current != spec {
		t.Fatalf("rejected archive changed the Spec: %+v", current)
	}
	if _, err := p.ArchiveSpec(spec.ID, spec.Version, true, nil); !errors.Is(err, requirements.ErrInvalid) {
		t.Fatalf("archive without a ticket lookup: got %v, want validation error", err)
	}

	delete(unfinished, spec.ID)
	archived, err := p.ArchiveSpec(spec.ID, spec.Version, true, hasUnfinishedTicket)
	must(t, err)
	if !archived.Archived || archived.Version != spec.Version+1 {
		t.Fatalf("archive after ticket closure: %+v", archived)
	}
	restored, err := p.ArchiveSpec(spec.ID, archived.Version, false, nil)
	must(t, err)
	if restored.Archived || restored.Version != archived.Version+1 {
		t.Fatalf("restore: %+v", restored)
	}
}

func TestURLReferenceRequiresHostname(t *testing.T) {
	p := requirements.NewProject("project", "", nil)
	ref := requirements.Reference{
		ID: "ref", Kind: requirements.URL, Title: "Requirements",
		Locator: "https://:443/requirements", Provenance: "Owner",
		AccessCondition: "Public", Language: "en",
	}
	if _, err := p.SaveReference(ref, 0); !errors.Is(err, requirements.ErrInvalid) {
		t.Fatalf("hostless URL reference: got %v, want validation error", err)
	}
	ref.Locator = "https://example.test:443/requirements"
	_, err := p.SaveReference(ref, 0)
	must(t, err)
}

func TestURLReferenceRejectsCredentialFragments(t *testing.T) {
	p := requirements.NewProject("project", "", nil)
	ref := requirements.Reference{
		ID: "ref", Kind: requirements.URL, Title: "Requirements",
		Provenance: "Owner", AccessCondition: "Public", Language: "en",
	}
	for _, fragment := range []string{
		"access_token=fixture&token_type=bearer",
		"view=preview&%41ccess-Token=fixture",
		"view=preview;token=fixture",
	} {
		ref.Locator = "https://example.test/requirements#" + fragment
		if _, err := p.SaveReference(ref, 0); !errors.Is(err, requirements.ErrInvalid) {
			t.Fatalf("credential fragment: got %v, want validation error", err)
		}
	}
	for version, fragment := range []string{"installation", "Access%20token%20setup", "view=summary&section=installation"} {
		ref.Locator = "https://example.test/requirements#" + fragment
		saved, err := p.SaveReference(ref, uint64(version))
		must(t, err)
		if saved.Locator != ref.Locator {
			t.Fatalf("document anchor changed: %q", saved.Locator)
		}
	}
}
