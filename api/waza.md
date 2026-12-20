# Waza 提示词

Hub 的 Waza 菜单和看板入口打开 `#waza`。工作区共用提示词，独立于 Ideas。仅限已登录的 Owner，不向现有项目 Agent 授予读取权限。

通过 Owner 会话向 `POST /app/board/waza` 发送 JSON，带同源 Origin 和有效的 X-CSRF-Token。无界面调用使用同一接口。未登录返回 401，CSRF 无效返回 403。

- `{"kind":"list","query":"","offset":0}` 返回按最近更新排序的数组，每页最多 25 条，含 id、version、title、body。query 按标题或正文子串搜索。
- `{"kind":"save","id":"<UUID>","request_id":"<UUID>","version":0,"title":"评审","body":"检查边界条件"}` 新建提示词。编辑时用当前版本。标题不超过 160 字符，正文不超过 32000 字符，均不能为空。
- `{"kind":"delete","id":"<UUID>","request_id":"<UUID>","version":1}` 按版本删除，无法撤销。

写成功返回 `{"ok":true}`，用 list 回读。每次新操作使用独立请求 UUID，送达未知时原样重发。409 表示版本或请求键冲突，先重新查询再处理差异。

升级前备份数据库，执行迁移 70 后更新 Hub。回退应用时保留新表，降级迁移会删除提示词，须先导出并核实备份。
