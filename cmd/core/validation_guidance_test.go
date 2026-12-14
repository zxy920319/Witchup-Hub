package main

import "testing"

func TestSuggestedChecks(t *testing.T) {
	for goal, level := range map[string]string{"临时想法": "light", "个人文件查询工具": "standard", "数据迁移想法": "strict", "production migration": "strict", "": "standard"} {
		if g := suggestChecks(goal); g.Level != level || g.Chinese == "" || g.English == "" {
			t.Fatal(goal, g)
		}
	}
}
