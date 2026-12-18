# Ticket Goal · 314

Goal 是用户希望实现的结果，独立于项目目标、背景、范围、验收和 Git 分支。例如 #138 从挂载换成 WebDAV，用户仍应能访问原有文件。

通过 manage 的 task 在创建或修订时提交可选字符串 Goal。沿用完整编辑的 Title、Tags、Description 和版本要求。省略 Goal 保留原值，空串或纯空白清空。context 从 ticket.definition.goal 读取，缺失表示未填。history 的 ticket_edits 保留版本。复用计划写权限、row_version 和 request_id。中断后先回读，再按原请求重试。

使用版本化 JSON 的可选键，无 DDL 和历史回填。回退应用时旧客户端省略该键，既有快照不变。空目标不影响开工或完成。存在目标时 AI 对照实际结果记录依据和差距。
