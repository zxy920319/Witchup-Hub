# MI-18 隔离环境验收记录

2026-12-15，Hub 主线 47b71e7 加本次测试。Memory 固定提交
1d4665e9a9c7a93c87a54bfe35ebc7e13f8b1ffc。已按 Git blob 核对
data 和 registry 的 36 个文件，解析出六个项目、27 篇文档。

## 复测

使用全新、可丢弃的 PostgreSQL 17 测试数据库。将固定提交的 data 和 registry
按 Git 原始字节导出到只读目录，以 MI_ACCEPTANCE 指向该目录，按仓库测试方式设置
WITCHUP_TEST_POSTGRES，并把 WITCHUP_TEST_CLIENT_ROOT 设为 WuMode-Cli 检出的绝对路径
（目录内需有 cmd/wumode；旧客户端检出则需有 cmd/witchup），运行以下命令。

```sh
go test -count=1 -v -run '^TestOwnerSessions$' ./cmd/core
```

TestOwnerSessions 使用测试授权、测试项目和合成的已发布指令。项目 UUID 与归档匹配，
缺少项目键时使用夹具键。独立子进程通过标准输入接收临时配置，生成全新会话，
调用统一 CLI 的 Memory 命令处理函数，通过回环 HTTPS 访问真实 Hub 处理器及 PostgreSQL。
验证索引未就绪 503、发布后恢复、指令与证据分离、搜索、按快照展开原文与片段、
Git 路径和提交一致、无效授权被拒。Windows DPAPI 项目切换在 MI-17 的 Windows CI 单独验证。

## 单次结果

Docker Linux x86_64，32 个逻辑 CPU，约 62.6 GiB 内存。Go 1.26.8，
PostgreSQL 17 Alpine 使用 ARM64 仿真和 tmpfs，容器仅共享隔离网络。
单次本地归档重建，之后单并发顺序查询 Witchup，每类 20 次，P95 取升序第 19 次。
耗时包含 CLI 实时授权与 HTTPS，排除进程启动和配置解密。

| 项目 | 实测 |
| --- | --- |
| 归档读取、解析与发布，排除测试项目创建及网络下载 | 387.32 ms |
| search P95 | 67.84 ms |
| context P95 | 65.93 ms |
| Hub 测试进程 Go 堆相对起点的采样峰值增量 | 19,319,840 字节 |
| Hub 连接池总连接数，基线与峰值 | 4 → 4 |

每 5 ms 采样，包含测试框架开销，可能漏掉短峰，未计入数据库和 CLI 进程的内存。
复用了已有池连接。该数据不能证明 Pi 4 上的全进程内存、网络同步或并发性能达标。

## 未验收

待有授权的隔离 Raspberry Pi 4 环境，按相同固定语料和并发复测，
另记 Git 网络取数的总耗时、进程组内存和连接峰值。建议目标为重建 60 秒内、
额外内存 128 MiB 以内、额外连接至多两个，搜索与上下文 P95 分别 300 和 800 ms 以内。
未使用生产数据库、真实用户凭据或外部模型。RET-02 语义部分及 IDX-04 由 MI-F01 跟进。
