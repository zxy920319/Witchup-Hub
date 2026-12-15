# Memory 兼容性基线（MI-01）

上游 [Witchup Memory](https://github.com/zxy920319/Witchup-Memory) 的 standard/ 与 contracts/openapi.yaml 定义标准和接口。upstream.json 仅记录审核过的版本和摘要。P13 以 [Hub 设备授权协议](../device-consent.md) 为准。Memory 读取将集成进现有 witchup.exe 与统一 Skill，不另设客户端。

使用 Python 3.10+、PyYAML 6 和 Git。下列检查不访问网络，不导入上游代码，不依赖生产服务。第一条仅检查 Hub 本地基线和测试样例，第二条需要有权读取的上游本地仓库，默认检查其 HEAD。

```sh
python -B api/memory/test_baseline.py
python -B api/memory/audit.py ../Witchup-Memory --ref main
```

审查新版本时先在上游更新本地引用，再传入候选提交。脚本固定解析一次提交，按 Git 原始字节核对契约摘要、五个操作、目录树、提交身份及 27 份基线文档的 ID 和归属。任一变化须核对差异及兼容性后在同一 PR 更新锁和相关断言。固定清单只用于兼容性审查，运行时同步不应限制知识库增长。

standard/ 中的 MEM-05 用于检索样例。目录归属待 Memory 确认（C07），当前不计入 data/ 文档。samples.py 为后续解析器提供独立的有效输入和异常覆盖层。每次只合并一个异常层，预期拒绝发布。自由笔记和模拟指令均无发布效力。当前测试只验证样例覆盖面，不代替解析、权限及线上检索验收。
