package postgres

import (
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/idea"
	"reflect"
	"testing"
)

func TestIdeaPortable(t *testing.T) {
	for range 2 {
		id := uuid.New()
		v := IdeaView{ID: id, Version: 1, Record: idea.Record{Title: "同名", Original: "原话\n```go\nreturn\n```"}}
		a := ideaArchive{ID: id, Versions: []IdeaView{v}, References: []archiveRef{{Kind: "trace", Target: uuid.New(), Version: 1}}}
		for _, section := range []string{"origin", "understanding", "decisions", "insights", "questions", "resume", "decisions"} {
			v.Version++
			n := idea.Note{Section: section, Text: section, Kind: "thought", Attribution: "user", Source: "shared reason"}
			if section == "decisions" {
				n.Kind = "decision"
				if v.Version == 8 {
					n.Corrects = 4
					n.Text = "correction"
				}
			}
			var err error
			v.Context, err = v.Context.Apply(n, v.Version)
			if err != nil {
				t.Fatal(err)
			}
			v.LastNote = &n
			a.Versions = append(a.Versions, v)
		}
		trace := a.References[0].Target
		file := func() *ArtifactFile { return &ArtifactFile{ID: uuid.New(), Version: uuid.New()} }
		a.Artifacts = []Artifact{{ID: uuid.New(), Revision: 1, Idea: id, Content: 8, Trace: &trace, Kind: "chart", Source: file(), Config: file()}, {ID: uuid.New(), Revision: 1, Idea: id, Content: 8, Kind: "preview", Preview: file(), Missing: "source unavailable"}}
		doc, e := a.markdown()
		if e != nil {
			t.Fatal(e)
		}
		b, e := parseArchive(doc)
		if e != nil || !reflect.DeepEqual(a, b) {
			t.Fatal(e, "round trip")
		}
	}
}
