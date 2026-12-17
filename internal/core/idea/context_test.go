package idea

import "testing"

func TestNoDistortion(t *testing.T) {
	var c Context
	var version int64
	add := func(note Note) {
		version++
		var err error
		c, err = c.Apply(note, version)
		if err != nil {
			t.Fatal(err)
		}
	}
	add(Note{Section: "insights", Kind: "dissent", Text: "Experiment?", Attribution: "user"})
	add(Note{Section: "decisions", Kind: "decision", Text: "no proof", Attribution: "user"})
	add(Note{Section: "decisions", Kind: "decision", Text: "MVP", Source: "Owner: start small", Attribution: "user"})
	for i := 0; i < 3; i++ {
		var prior int64
		if i > 0 {
			prior = version
		}
		add(Note{Section: "understanding", Kind: "thought", Text: "summary", Attribution: "AI", Corrects: prior})
	}
	before := c
	add(Note{Section: "decisions", Kind: "withdraw", Text: "changed", Attribution: "user", Corrects: 3})
	if len(c) != 3 || c[0].Kind != "dissent" || c[1].Kind != "candidate" || before[2].Kind != "decision" || c.Brief()["decisions"].([]string)[0] != "未知" {
		t.Fatal(c)
	}
}
