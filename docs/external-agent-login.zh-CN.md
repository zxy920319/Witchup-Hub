# Witchup Hub 外部会话接入

## Windows Go CLI

先运行 `witchup projects --access`，按来源和项目 UUID 选择有效授权。`use_device_flag` 为真时，所有命令均使用 `witchup --device <设备 UUID> --project <项目 UUID>` 前缀，否则使用 `witchup --project <项目 UUID>`。运行 `status` 核对权限。`witchup projects` 只返回去重的 UUID。离线时列表可能不完整，不能据此要求重新授权。

创建项目时选择目标工作区内 `project_create` 为真的连接，核对 `workspace_scopes` 中的 `project:create`。统一授权页可单独勾选此项，默认关闭。创建项目不会自动获得新项目的访问权。

代码卡准备时须先验证 GitHub 绑定。仅保存仓库地址不能用于交付验证。仓库改名时核对 GitHub 数字 ID，更新项目地址后在变更日志中重新连接。启动时 `workspace_report` 包含 `github_id`（数字）、`branch`、`target_branch`、`base_commit`、`checkout` 和 `dirty`（布尔值），并如实报告工作区状态。

`manage` 的 JSON 请求含会话和项目字段最多 2 MiB，其他请求为 4096 字节。响应上限 32 MiB，大项目可按 `object_id` 查询 history。旧服务的管理回执可能缺少设备 ID。遇到响应无效，先核对对象及版本，再决定是否原键重试。

从仓库根目录执行 `go build -o witchup.exe ./cmd/witchup`。在当前 Codex 会话中运行 `.\witchup.exe doctor` 核对授权。CLI 使用当前 CODEX_THREAD_ID 和 Windows DPAPI，不能借用另一会话的配置。

新连接由 Owner 通过 Hub 授权。用 `witchup config <HTTPS来源> <项目UUID> [CA证书路径]` 配置新会话。已有配置时先核对状态，重新配置会替换当前连接。通过受保护的标准输入向 `witchup login` 提供该会话的授权，禁止把凭据写进参数、仓库或聊天。运行 `witchup status` 和 `witchup overview` 核对连接。未授权时保留现有安装，不能复用桌面令牌。

`npm run agent:install` 安装独立的 witchup-remote 技能。需要更新已托管的版本时运行 `witchup skill update`。

## 同一设备上的多个 Codex 对话

Hub 升级到迁移 00035 后，在设备页为当前项目登记 Codex，选择“授予权限”，勾选“此设备上的所有 Codex 对话”，按需选择权限。只需运行一次上述配置和登录流程。用新对话执行 `witchup status`，应看到相同的 device_id 和不同的 session_id。

首次访问会自动登记会话。切换对话不会转移现有任务的执行权。关闭某个对话不影响其他对话。撤销设备或这份授权后，后续请求都会重新核验并被拒绝。

同一 Windows 用户有一个默认设备连接，后续设备登录会替换该默认值。显式的单会话配置优先。此前签发的单会话授权不会自动扩大。令牌由 DPAPI 加密保存，用户仍须防止令牌外泄。

## 任务与资料

业务命令通过标准输入接收一个 JSON 对象，项目和会话由配置提供。字段以 [Go 契约](../internal/remote/contract.go) 为准。

- `context` 读取 ticket_id 对应的最新要求。核对祖先、依赖、分支与工作区后再执行 claim 和 start，每一步回读。已有执行时核对归属再继续。
- `report`、`block`、`resume`、`ack`、`handoff` 和 `retarget` 分别处理进度、阻塞、恢复、快照确认、交接和目标调整。写入使用当前版本、快照和独立 request_id，结果未知时原样重试。
- `complete` 提交结果和验收证据，代码成果还需提供已合并 PR 的编号、提交和结果。用 context 核对最终状态。
- `history` 查询项目或 object_id。获得 plan:write 的会话可用 `manage` 维护任务、草稿、资料或会话消息。不得自行扩大权限。

## 旧版参考

[桌面 CLI 与安装包说明](https://github.com/zxy920319/Witchup-Hub/blob/witchup-legacy-final/docs/external-agent-login.zh-CN.md) 保留在归档标签中。安装包的本地协议与 Go CLI 不通用。进行中的旧票继续在原系统核对，不以归档标签替代业务数据备份。
