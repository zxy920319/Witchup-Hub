package main

import "testing"

func TestPRSections(t *testing.T) {
	fields := prSections("## 用户想解决什么\r\nFind files\r\n## 关联工作\nHOME-3\n## 关键取舍\n~~~\n## 后续想法\n~~~\n## 验证与交付\n<!-- optional -->")
	if fields["Problem"] != "Find files" || fields["Work"] != "HOME-3" || fields["Next"] != "" || fields["Verification"] != "" {
		t.Fatal(fields)
	}
}
