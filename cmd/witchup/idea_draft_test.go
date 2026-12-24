package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestIdeaDraft(t *testing.T) {
	t.Setenv("DSH_SESSION_ID", "session-00000000-0000-4000-8000-000000000001")
	raw := `{"messages":[{"id":"a","role":"user","text":"网站先用静态页"},{"id":"b","role":"user","text":"今天下雨"},{"id":"c","role":"assistant","text":"应该全部重写"},{"id":"d","role":"user","text":"它真的需要数据库吗？"},{"id":"e","role":"user","text":"只用现有的，避免迁移"},{"id":"f","role":"user","text":"日历要显示周末"}],
 "topics":[{"title":"网站","base":4,"items":[{"message":"a","kind":"motivation","quote":"网站先用静态页"},{"message":"c","kind":"decision","quote":"全部重写"},{"message":"d","kind":"decision","quote":"需要数据库"},{"message":"e","kind":"decision","quote":"只用现有的，避免迁移","corrects":3}]},{"title":"日历","items":[{"message":"f","kind":"preference","quote":"显示周末"}]}]}`
	var buf bytes.Buffer
	if err := run([]string{"idea-draft"}, "", "", strings.NewReader(raw), &buf); err != nil {
		t.Fatal(err)
	}
	var drafts []topicDraft
	if json.Unmarshal(buf.Bytes(), &drafts) != nil || len(drafts) != 2 || strings.Contains(buf.String(), "下雨") {
		t.Fatal(buf.String())
	}
	s := drafts[0].Sections
	if len(s) != 6 || len(s["decisions"]) != 1 || s["decisions"][0].Corrects != 3 || s["decisions"][0].Message != "e" || s["questions"][0].Kind != "question" || s["insights"][0].Attribution != "assistant" || len(drafts[1].Sections["decisions"]) != 0 {
		t.Fatal(drafts)
	}
	for _, bad := range []string{strings.Replace(raw, "避免迁移", "修改后的摘要", 1), strings.Replace(raw, "corrects\":3", "corrects\":5", 1)} {
		buf.Reset()
		if ideaDraft(strings.NewReader(bad), &buf) == nil || buf.Len() > 0 {
			t.Fatal("unverified draft accepted")
		}
	}
}
