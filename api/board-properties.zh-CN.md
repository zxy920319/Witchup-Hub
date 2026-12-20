# 项目看板属性与归档

迁移 00072 为项目保存标签样式、字段定义和任务字段值。先备份并验证恢复，回退应用后才能回退迁移。Down 会删除新增的属性和附件归档标记。

Owner 通过带 CSRF 的 POST /app/board/properties 传 Project 读取 Version 和 Data。写入同时提供当前 Version 与完整 Data，包含 Labels、Fields、Values，最大请求 1 MiB。版本冲突返回 409，重新读取后处理。多选值以换行分隔。标签关联仍使用任务 Tags。字段不修改任务验收定义。

GET /app/board/workspace/archives/{项目 UUID} 汇总规格、附件和任务归档记录。归档不会删除附件、引用或历史。附件使用 workspace 的 archive_file 操作，TargetRef 为当前文件版本。已取消和已完成的任务可单独提交 Archived，解除归档不改变原状态。待办任务可以在同一次编辑中取消并归档，仍须通过取消资格与子任务检查。未取消的代码任务仍须满足交付门禁。批量操作逐项执行，在首个拒绝处停止并显示已成功数量。旧记录缺少归档时间或操作者时留空。

GET /app/board/workspace/timeline/{项目 UUID} 返回最近 500 条项目事件，任务属性差异来自相邻编辑快照。当前没有通用 Automation 运行时。

## 设备管理项目标签

带 read 权限的设备向 witchup manage 提交 `{"kind":"labels"}` 获取标签样式数组和 row_version。更新需要 project:manage。传 kind 为 set_labels、当前 row_version（初次为 0）、新 request_id 及 task.Labels 完整数组。每项提供 Name、Color（#RRGGBB）和 Description。冲突时刷新并比较，送达未知时沿用原键。写入只更新标签库，不覆盖自定义字段。

任务关联仍通过有权限的 manage task 编辑 Tags。重命名、合并或删除时，先逐项核对更新关联任务，再修改标签库。历史文本标签在没有样式时仍然显示。
