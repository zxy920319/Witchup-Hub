# 项目看板属性与归档

迁移 00072 为项目保存标签样式、字段定义和任务字段值。先备份并验证恢复，回退应用后才能回退迁移。Down 会删除新增的属性和附件归档标记。

Owner 通过带 CSRF 的 POST /app/board/properties 传 Project 读取 Version 和 Data。写入同时提供当前 Version 与完整 Data，包含 Labels、Fields、Values，最大请求 1 MiB。版本冲突返回 409，重新读取后处理。多选值以换行分隔。标签关联仍使用任务 Tags。字段不修改任务验收定义。

GET /app/board/workspace/archives/{项目 UUID} 汇总规格、附件和任务归档记录。归档不会删除附件、引用或历史。附件使用 workspace 的 archive_file 操作，TargetRef 为当前文件版本。规格与任务保留原写入检查。批量操作逐项执行，在首个拒绝处停止并显示已成功数量。旧记录缺少归档时间或操作者时留空。

GET /app/board/workspace/timeline/{项目 UUID} 返回最近 500 条项目事件，任务属性差异来自相邻编辑快照。当前没有通用 Automation 运行时。
