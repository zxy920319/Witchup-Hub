package main

import (
	"encoding/json"
	"regexp"
)

type guidance struct{ Level, English, Chinese string }

var highImpact = regexp.MustCompile("(?i)migrat|production|destructive|rollback|schema change|permission|credential|迁移|生产环境|权限|批量删除|回滚|凭据")
var tentative = regexp.MustCompile("(?i)idea|sketch|brainstorm|throwaway|速记|想法|草图|临时试验")

func suggestChecks(goal string) guidance {
	switch {
	case highImpact.MatchString(goal):
		return guidance{"strict", "Rehearse with isolated data, verify recovery, then check the target version and runtime after an authorized release.", "先在隔离数据上演练并验证恢复。取得发布授权后核对目标版本和运行状态。"}
	case tentative.MatchString(goal):
		return guidance{"light", "Show one working example and note what remains uncertain.", "用一个可运行的例子说明结果，记下尚未确认的部分。"}
	default:
		return guidance{"standard", "Try the main workflow and an error case. Record the results and any limits.", "验证主要使用流程和一个异常场景，记录结果与限制。"}
	}
}
func addGuidance(raw []byte) ([]byte, error) {
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		var name, goal string
		if err := json.Unmarshal(row["name"], &name); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(row["description"], &goal); err != nil {
			return nil, err
		}
		row["guidance"], _ = json.Marshal(suggestChecks(name + " " + goal))
	}
	return json.Marshal(rows)
}
