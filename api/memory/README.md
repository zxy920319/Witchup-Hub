# Memory 兼容性基线（MI-01）

上游 [Witchup Memory](https://github.com/zxy920319/Witchup-Memory) 的 standard/ 与 contracts/openapi.yaml 定义标准和接口。upstream.json 仅记录审核过的版本和摘要。P13 以 [Hub 设备授权协议](../device-consent.md) 为准。Memory 读取将集成进现有 witchup.exe 与统一 Skill，不另设客户端。

使用 Python 3.10+、PyYAML 6 和 Git。下列检查不访问网络，不导入上游代码，不依赖生产服务。第一条仅检查 Hub 本地基线和测试样例，第二条需要有权读取的上游本地仓库，默认检查其 HEAD。

```sh
python -B api/memory/test_baseline.py
python -B api/memory/audit.py ../Witchup-Memory --ref main
```

审查新版本时先在上游更新本地引用，再传入候选提交。脚本固定解析一次提交，按 Git 原始字节核对契约摘要、五个操作、目录树、提交身份及 27 份基线文档的 ID 和归属。任一变化须核对差异及兼容性后在同一 PR 更新锁和相关断言。固定清单只用于兼容性审查，运行时同步不应限制知识库增长。

standard/ 中的 MEM-05 用于检索样例。目录归属待 Memory 确认（C07），当前不计入 data/ 文档。samples.py 为后续解析器提供独立的有效输入和异常覆盖层。每次只合并一个异常层，预期拒绝发布。自由笔记和模拟指令均无发布效力。当前测试只验证样例覆盖面，不代替解析、权限及线上检索验收。

## 固定提交读取（MI-02）

Owner 模式下，WITCHUP_MEMORY_REPOSITORY_ID（GitHub 数字仓库 ID）和 WITCHUP_MEMORY_BRANCH（短分支名，如 main）同时留空时禁用。启用时须同时设置，且仓库须已在 WITCHUP_GITHUB_APP_FILE 的 Repositories 中获准。配置错误会阻止启动，恢复时同时移除两个变量。不会自动增加仓库权限或启动同步。

同步器先用 MemoryTip 记录目标提交，再用 OpenMemoryTree 按该 SHA 枚举两份登记表和 data/ Markdown。按 BlobID 比较增量，Read 按上限读取并校验 Git 对象。树截断、权限不足、限流、对象缺失或校验失败时终止本次候选构建。重试同一提交时不重新解析分支。此适配器使用 HTTPS，无需本地 Git。

## PostgreSQL 派生索引（MI-06）

迁移 00045 新增 Memory 表。MemoryActiveSnapshot 仅返回已构建完成且匹配当前目标提交和配置的快照。使用前仍须核验权限及服务状态。共享资料以工作区、快照和文档 ID 唯一定位。清理时先解除活动指针，再删除快照及其级联索引。Down 会删除所有 Memory 表，包括知识源配置、同步历史和索引。回退前应保留配置和所需历史，重新启用时按 Git 提交重建索引。该迁移不修改项目、任务和授权表。

## 由 Hub 服务管理员同步（MI-09）

在已应用 00045 的服务环境使用 Core 子命令。仅持有 Memory 读取授权的会话无法调用本地管理入口。命令依赖受保护的服务端数据库和 GitHub App 配置，按需运行，默认不轮询。

- core memory-status 返回目标、最后发布提交、运行阶段和错误分类，不含私有正文。目标与已发布提交不同期间不得提供旧数据。
- core memory-sync 先登记目标，再按 Git Blob ID 复用已校验原文（最多 32 MiB 原始输入）。保留全库归属核对并事务生成完整派生快照。登记表、解析配置变化或缺少基线时全量读取。
- core memory-rebuild 绕过原文缓存。同步失败时根据阶段检查上游和授权后重试。每个源同时只允许一次同步，下一次同步会标记已中断的运行。成功后仅保留当前和一个恢复快照。prune 失败表示快照已发布但清理待重试。

仅在获取到分支 SHA 后才有新的同步目标。分支查询失败时命令报错，状态查询仍显示上一次已知目标。首次部署需运行同步后才能读取。

## 读取范围

按项目签发的 P13 Memory 凭据在每个请求重新校验。允许本项目、获准的 Global 和成员 Space，仓库需与 Hub 有效绑定匹配。当前没有可核验的组件登记来源，组件资料默认拒绝。单篇跨空间引用还需同一设备对该空间一个实际成员项目有有效 Memory 授权。只返回被引用文档，不列出其他成员或兄弟项目正文。单篇引用不授予指令权限。
