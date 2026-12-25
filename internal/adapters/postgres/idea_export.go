package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"regexp"
	"strings"
	"time"
)

var privateLine = regexp.MustCompile(`(?i)(bearer\s+|password|token|secret|api[_ -]?key|authorization:|sk-[a-z0-9]|-----BEGIN|密码|密钥|凭据|https?://\S*[?@])`)

// Quote untrusted notes as indented code so Markdown readers do not fetch images.
func sharedText(s string) string {
	if privateLine.MatchString(s) {
		return "[已隐藏敏感内容]"
	}
	return "    " + strings.ReplaceAll(strings.ReplaceAll(s, "\r", "\n"), "\n", "\n    ")
}
func (q *Queries) ExportIdea(ctx context.Context, w, p uuid.UUID, v IdeaView) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Idea Pocket · 离线副本\n\nID %s · v%d · %s\n\n仅供参考，离线编辑不会自动回写。\n\n%s\n\n## 原话\n\n%s\n\n## 摘要\n\n%s\n", v.ID, v.Version, time.Now().UTC().Format(time.RFC3339), sharedText(v.Title), sharedText(v.Original), sharedText(v.Summary))
	for _, section := range []string{"origin", "understanding", "decisions", "insights", "questions", "resume"} {
		fmt.Fprintf(&b, "\n## %s\n\n", section)
		found := false
		for _, n := range v.Context {
			if n.Section != section {
				continue
			}
			found = true
			source := n.Source
			if n.Unverified || source == "" {
				source = "未知"
			}
			fmt.Fprintln(&b, sharedText(fmt.Sprintf("%s · %s · v%d\n%s\n来源 %s", n.Kind, n.Attribution, n.Version, n.Text, source)))
		}
		if !found {
			b.WriteString("未知\n")
		}
	}
	b.WriteString("\n## 来源与关联\n\n")
	rows, err := q.db.Query(ctx, `SELECT kind,target,label,address FROM idea_links WHERE workspace_id=$1 AND src=$2 AND since_version<=$3 AND (until_version IS NULL OR until_version>$3) AND (project_id=$4 OR kind IN ('related','part','derived','project')) ORDER BY since_version`, w, v.ID, v.Version, p)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var kind, label, address string
		var target uuid.UUID
		if err = rows.Scan(&kind, &target, &label, &address); err != nil {
			return "", err
		}
		fmt.Fprintln(&b, sharedText(strings.Join([]string{kind, target.String(), label, address}, " ")))
		found = true
	}
	if !found {
		b.WriteString("未知\n")
	}
	if rows.Err() != nil {
		return "", rows.Err()
	}
	filter, _ := json.Marshal(map[string]any{"idea_id": v.ID, "history": true})
	for offset := 0; ; offset += 25 {
		raw, e := q.Artifacts(ctx, w, remote.Request{Project: p, Task: filter, Offset: offset})
		if e != nil {
			return "", e
		}
		var items []Artifact
		if e = json.Unmarshal(raw, &items); e != nil {
			return "", e
		}
		for _, a := range items {
			if a.Content > v.Version {
				continue
			}
			fmt.Fprintf(&b, "\n## 成果 %s · r%d · Idea v%d\n\n%s\n\n离线不包含文件。请在原项目核验授权与版本。\n", a.ID, a.Revision, a.Content, sharedText(a.Description))
			for i, r := range []*ArtifactFile{a.Source, a.Preview, a.Config} {
				if r != nil {
					fmt.Fprintf(&b, "\n%s %s @ %s\n", []string{"source", "preview", "config"}[i], r.ID, r.Version)
				}
			}
		}
		if len(items) < 25 {
			break
		}
	}
	return b.String(), nil
}
func (q *Queries) IdeaMarkdown(ctx context.Context, w, p uuid.UUID, v IdeaView) (json.RawMessage, int64, error) {
	md, err := q.ExportIdea(ctx, w, p, v)
	if err != nil {
		return nil, 0, err
	}
	data, err := json.Marshal(map[string]string{"markdown": md})
	return data, v.Version, err
}
