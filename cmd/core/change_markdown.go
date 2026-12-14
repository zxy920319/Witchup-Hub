package main

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

func renderChanges(rows []changeRow) string {
	zone, _ := time.LoadLocation("Europe/London")
	var b strings.Builder
	b.WriteString("# Change Log\n")
	block := func(v string) {
		v = strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", "\n"), "\r", "\n")
		if strings.TrimSpace(v) == "" {
			v = "未记录"
		}
		b.WriteString("\n    " + strings.ReplaceAll(v, "\n", "\n    ") + "\n\n")
	}
	day := ""
	for _, c := range rows {
		if c.Status != "merged" || c.Merged == nil {
			continue
		}
		date := c.Merged.In(zone).Format("2006-01-02")
		if date != day {
			day = date
			fmt.Fprintf(&b, "\n## %s\n", day)
		}
		fmt.Fprintf(&b, "\n<a id=\"change-%s\"></a>\n\n### [PR #%d](%s)\n", c.ID, c.Number, c.URL)
		block(c.Data.Title)
		fmt.Fprintf(&b, "GitHub · %d · %s · %s\n", c.Repo, c.Merged.UTC().Format(time.RFC3339), c.SHA)
		block(c.Data.Head + " → " + c.Data.Base)
		b.WriteString("检查、发布、部署与运行状态未独立核实。未说明的动机、取舍和后续事项均为未记录。\n\n#### PR 原文\n")
		block(c.Data.Body)
		for _, n := range c.Notes {
			fmt.Fprintf(&b, "#### 补充说明 · %s · %s\n", n.At.UTC().Format(time.RFC3339), n.Actor)
			block(n.Body)
		}
	}
	return b.String()
}
