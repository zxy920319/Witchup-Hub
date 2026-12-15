package knowledge

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkIdentity(t *testing.T) {
	d := Document{ID: "note:d", Body: "# 标题\n正文\n", BodyLine: 8}
	a := SplitDocument(d)
	if len(a) != 1 || a[0].ID != "4a3e6e2acded56bc19015417815dc446bc20828343450ed233c9f76408325a29" || a[0].StartLine != 8 || a[0].EndLine != 9 {
		t.Fatal(a)
	}
	d.Path = "new.md"
	d.BodyLine = 1
	if b := SplitDocument(d)[0]; b.ID != a[0].ID || b.EndLine != 2 {
		t.Fatal(b)
	}
	d.Type = "change"
	d.Body = strings.Repeat("长", 1000)
	d.BodyLine = 25
	if b := SplitDocument(d); len(b) != 1 || b[0].EndLine != 25 || b[0].Text != d.Body {
		t.Fatal(b)
	}
}

func TestChunkHeadings(t *testing.T) {
	body := "# Parent\n## Child\n~~~go\n# not a heading\n~~~\n## Child\n## Child [2]\n"
	chunks := SplitDocument(Document{ID: "note:x", Body: body, BodyLine: 1})
	if len(chunks) != 4 || chunks[1].EndLine != 5 || chunks[2].StartLine != 6 || strings.Join(chunks[2].HeadingPath, "/") != "Parent/Child [2]" || chunks[3].HeadingPath[1] == chunks[2].HeadingPath[1] {
		t.Fatal(chunks)
	}
}

func TestChunkLossless(t *testing.T) {
	for _, body := range []string{"", strings.Repeat("词🌍", 1050) + "\nend", strings.Repeat("a\n\n", 800), "# A\n" + strings.Repeat("line\n", 900) + "\n# A\nlast"} {
		var got strings.Builder
		seen := map[string]bool{}
		for _, c := range SplitDocument(Document{ID: "note:x", Body: body, BodyLine: 12}) {
			if c.Tokens > 512 || c.Tokens < 1 || !utf8.ValidString(c.Text) || seen[c.ID] {
				t.Fatal(c.ID)
			}
			if c.StartLine != 12+strings.Count(got.String(), "\n") {
				t.Fatal("position", c)
			}
			got.WriteString(c.Text)
			if c.EndLine != 12+strings.Count(strings.TrimSuffix(got.String(), "\n"), "\n") {
				t.Fatal("end", c)
			}
			seen[c.ID] = true
		}
		if got.String() != body {
			t.Fatal("text lost")
		}
	}
}

func TestChunkKeepsFence(t *testing.T) {
	fence := "~~~\n" + strings.Repeat("x\n\n", 50) + "~~~\n"
	body := strings.Repeat("a", 400) + "\n" + fence
	chunks := SplitDocument(Document{ID: "note:x", Body: body, BodyLine: 1})
	if len(chunks) != 2 || chunks[1].Text != fence {
		t.Fatal(chunks)
	}
}

func TestRepeatedRootIdentity(t *testing.T) {
	legacy := SplitDocument(Document{ID: "note:compat", Body: "# A\none\n# A\ntwo\n", BodyLine: 1})
	if len(legacy) != 2 || legacy[0].ID != "6db216393dc2771ccd63166f491573e439fd9cb5023979e933953eeb94ec4960" || legacy[1].ID != "a28fd1e6e68d1c7842ac90265e2eb4c84c498542e34abda885ea9a4b022348d4" {
		t.Fatal("valid v1 IDs changed", legacy)
	}
	for _, body := range []string{strings.Repeat("# A\nsame\n", 50), strings.Repeat("# A\nsame\n## Child\nagain\n", 25)} {
		d := Document{ID: "note:repeat", Body: body, BodyLine: 1}
		chunks := SplitDocument(d)
		d.BodyLine = 19
		d.Path = "moved.md"
		moved := SplitDocument(d)
		if len(chunks) != 50 || len(moved) != 50 {
			t.Fatal("missing sections")
		}
		seen := map[string]bool{}
		for i, c := range chunks {
			if seen[c.ID] || moved[i].ID != c.ID {
				t.Fatal("duplicate or unstable", i)
			}
			seen[c.ID] = true
		}
	}
}
