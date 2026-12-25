# Idea Pocket 二期验收记录

2026-12-17 · AICOLLABORATION-274 · 测试数据为合成讨论，正式要求以项目 Instructions、Spec 和票据为准。Idea 提供背景，不会自动变更验收。

## 从票号继续讨论

在 Windows 上使用真实 CLI、HTTPS 测试 Hub、隔离 PostgreSQL 17 和 FileStore 测试卷，无 Gitea 或三期服务。A 在混合讨论中用 Ollama 生成 Mermaid，脚本按主题记录六区、授权原话和决定更正，重试建票。删除临时会话原文件，重建服务、处理器与数据库连接，保留数据库和文件卷。按名称可检索。两个新会话分别从票号开始，脚本通过 CLI 取背景、查证异议并读取源文件。此次上下文 914 字节，背景 510 字节。

|核对项|Ollama 0.40.23 和 node-llama-cpp 3.22.4 均恢复的内容|
|---|---|
|动机|手机断网时也要记录灵感|
|偏好|手动导出|
|异议|自动上传会暴露私密草稿|
|最新更正|仅本地保存|
|未决|保留多少天|

两个运行时分别基于第 1 版返回结构化编辑，脚本校验并应用 B 到 C 的 Review 标注，保存为第 2、3 版，回读新旧字节。两者使用同一 Qwen3-4B Q4_K_M，检索和写入由脚本驱动。早期自由回答混淆动机和异议，自由生成的图有缺边，离线回答曾漏报限制。最终按区呈现并逐项断言，使用结构化修改，明确询问离线文件可用性。独立离线读取恢复五项并指出副本没有源文件。

## 边界与回归

- 桌面及 390px 触控浏览器按用户确认口径验证，未测实体手机。结合 TestOwnerSessions 与无头 TestRemoteWindows 覆盖保存、修改、检索、建票、按票恢复与查证。重启和双运行时由无头测试执行。文字可独立保存，完整文件路径依赖 #138。
- 重复建票、响应丢失后同键重试、冲突、跨项目隔离、撤权和独立客户端复验。删除的是测试会话文件，授权摘录可独立保留。解除关联后查不到证据和成果。未验证外部云会话删除通知。
- idea_portable 的 v1 Markdown 携带结构化元数据，核对八版历史、六区、更正及依据、来源和三份成果引用，结合 TestIdeaPortable 验证往返与限制。它不打包文件，未执行生产导入。idea_export 是离线阅读副本。
- TestMaterialMatrix 和 TestExtractRetry 覆盖 Markdown、CSV、TeX、代码、图片、Mermaid、SVG、图表数据与配置、HTML 原型及仅预览。仅预览不能反推可编辑源。HTML 和 SVG 不在宿主执行。PDF、Office 和视频仅验证文件路径，未验证完整编辑或所有解码器。未接入生产 NAS。

## 复验入口

运行 npm run check。真实模型路径需 Docker、Go、Node、隔离的本地 Ollama 和含 node-llama-cpp 与 GGUF 的测试目录，详见 Witchup-Client 的 scripts/idea-artifact-trial.mjs。在 PowerShell 设置 WITCHUP_TEST_REMOTE=1、WITCHUP_TEST_HUB_ROOT 为本检出、WITCHUP_ARTIFACT_TRIAL 为测试目录后，在 Witchup-Client 运行以下命令。普通 CI 不代表执行了真实模型。

    go test -v ./cmd/witchup -run '^TestRemoteWindows$' -count=1

本轮 TestRemoteWindows 通过，耗时 41.35 秒。
