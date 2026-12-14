package main

import "strings"

// Treat PR prose as source material only. No section can approve a task.
func prSections(body string) map[string]string {
	keys := map[string]string{"用户想解决什么": "Problem", "这次改变了什么": "Outcome", "关键取舍": "Decisions", "验证与交付": "Verification", "后续想法": "Next", "关联工作（可空，可多行）": "Work", "关联工作": "Work"}
	lines := map[string][]string{}
	key, fence := "", ""
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(line)
		if fence == "" && strings.HasPrefix(line, "## ") {
			key = keys[strings.TrimSpace(line[3:])]
			continue
		}
		if fence == "" && (strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~")) {
			fence = trim[:len(trim)-len(strings.TrimLeft(trim, trim[:1]))]
		} else if fence != "" && strings.HasPrefix(trim, fence) && strings.Trim(trim, fence[:1]) == "" {
			fence = ""
		}
		if key != "" && !(fence == "" && strings.HasPrefix(trim, "<!--") && strings.HasSuffix(trim, "-->")) {
			lines[key] = append(lines[key], line)
		}
	}
	result := map[string]string{}
	for k, v := range lines {
		if text := strings.TrimSpace(strings.Join(v, "\n")); text != "" {
			result[k] = text
		}
	}
	return result
}
