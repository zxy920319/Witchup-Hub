# 0.14机器契约

`openapi.json`与docs/05-api-contract.md是同一174项GET/POST/PATCH/DELETE本地首版接口基线；`implementation-tickets.json`定义实施依赖及FR/AT映射。它们定义当前规格与实施责任，不代表全部软件、provider或安装场景已经验收。

所有成功JSON响应使用命名严格schema，新增请求不接受自由对象；附件GET为受授权图片二进制。保留执行ETag、幂等、epoch、context与完成校验。Codex App Server适配是显式用户操作，发送/运行/验收独立；能力不可用时禁用，不假成功。

Context及逻辑导出schema_version=2；examples/sample-context.json保留data.content确切UTF-8递归排序紧凑JSON哈希和instruction确切body哈希，data.ticket.etag为任务写入标签。导出不含任何secret，恢复session一律unbound/inactive。旧schema1需要显式迁移，不静默接受。

结构验证只检查文档/引用/路由/哈希等，不代替JSON Schema运行时测试、SQLite迁移、安装器、真实provider、单写者与灾备演练。接口变化须同步文字、schema、fixture和验收后再生成资料包。
