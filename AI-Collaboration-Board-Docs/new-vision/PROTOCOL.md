# 统一服务协议草案 0.1

以下路径、数据结构和错误码都是新增提案，尚未部署。建议使用 /services/v1，保留 /api/v1、/owner/ 和 /remote/v1/ 的既有行为。下例使用合成标识。实际资源 ID 使用 UUID，时间统一为 UTC，大小以字节传输。

### 设备配对与服务声明

所有者在受信界面确认设备与服务，签发短期、单次使用的配对凭据。设备兑换独立服务身份，设备密钥放系统凭据库。服务实例与设备、工作区、允许能力绑定，默认无权扫描。访问令牌短期有效并绑定受众，续约和领取任务都要查撤销状态。浏览器 Cookie、Agent 项目令牌和服务凭据互不通用。

```json
{
  "protocol": "1.0",
  "service": "witchup.vault",
  "implementation": "DiskSense",
  "instance_id": "c1b7410d-8741-45f2-808f-408f459a59a7",
  "capabilities": [
    {"name":"storage.summary.read","version":1,"effect":"read"},
    {"name":"projects.discover","version":1,"effect":"read"},
    {"name":"storage.cleanup.plan","version":1,"effect":"plan"}
  ],
  "events": ["storage.scan.completed.v1"],
  "lease_seconds": 120
}
```

这份清单专门对应只读试点。设备可声明支持什么，最终可用范围取「服务声明、Core 白名单、用户授权、本机策略」的交集。未知能力默认拒绝。主版本不兼容时拒绝调用，次版本只增加可选字段。影响权限的未知字段必须拒绝。服务升级后新增能力需要单独授权。

|拟议接口|发起方与行为|失败与重试|
|---|---|---|
|POST /services/v1/instances|已配对服务提交清单，Core 返回实例修订和租期|同一实例重复注册返回既有记录，绑定变更需重新配对|
|POST /services/v1/instances/{id}/heartbeat|服务续约，申报版本、可用性和最近快照|建议每 40 秒一次，120 秒过期。心跳不触发扫描|
|POST /services/v1/requests|工作台以当前 Owner身份提交命名能力与有限参数|202 返回 request_id。禁止任意命令、文件路径和 URL|
|POST /services/v1/leases|设备领取属于自己的未过期请求|返回 lease_id 和期限，无任务返回 204。只读任务可在租约过期后重领|
|POST /services/v1/requests/{id}/results|设备提交租约、状态、证据引用和摘要|旧租约拒绝，重复结果去重。独立于任务验收|
|GET /services/v1/requests/{id}|请求者按权限查看进度与结果|每次读取再授权，跨设备资源不可枚举|
|POST /services/v1/events|设备上报已发生的事实|按实例和 event_id 去重，乱序事件不覆盖较新状态|
|POST /services/v1/plans/{id}/approvals|后续写操作阶段，所有者审批固定计划|绑定请求人、批准人、目标、摘要、版本及有效期。首版不开放|

### 一次按需扫描怎样走完

工作台提交请求时，使用 Idempotency-Key 标识一次用户意图。Core 从已验证的身份推导 Owner和工作区，解析资源范围，服务端生成 request_id。下面的 scope_ref 由设备提前登记，外部用户不能把它换成任意本地路径。

```json
{
  "instance_id": "c1b7410d-8741-45f2-808f-408f459a59a7",
  "capability": "storage.summary.read",
  "version": 1,
  "input": {"scope_ref":"system-volume","refresh":"incremental","max_age_seconds":0},
  "ai_mode": "off",
  "timeout_seconds": 180
}
```

设备收到请求后重新校验作用域，刷新目录元数据并沿用仍有效的缓存。下例展示如何保留部分失败。逻辑占用、可复核候选和实际释放量必须分开，未执行时实际释放量为 null。

```json
{
  "request_id": "43da905d-ebb4-42d7-986f-f576318eacbd",
  "lease_id": "f82419d8-cad1-4678-9970-59f9d263c975",
  "state": "partial",
  "observed_at": "2026-12-13T10:00:00Z",
  "snapshot_id": "5b34223e-4943-43ae-9288-aa5e5bb0d885",
  "summary": {
    "free_bytes": 88046829568,
    "review_bytes": 21474836480,
    "released_bytes": null,
    "unreadable_count": 2
  },
  "evidence_refs": ["local:scan:42"],
  "warnings": ["SCOPE_INCOMPLETE"]
}
```

**事件与任务分离。** 事件包含 event_id、type、instance_id、stream、sequence、observed_at、schema_version、可选 request_id 和脱敏 payload。Core 按流记录序号，遇到缺口请求新快照。HA 低空间事件只能生成提醒，不能替用户提交清理。一般扫描使用短期请求记录，用户选择长期跟进时才关联已有 ticket，避免看板堆满采样记录。

**并发和失败。** 同一主体、实例、能力、幂等键与相同请求摘要返回原结果，换参数返回 409。关键写入使用 If-Match 比对版本，过期返回 412。401 重新认证，403 停止并提示重新授权，429 按 Retry-After 退避。错误包含 code、request_id、retryable 和安全提示，禁止附原始异常栈、路径、令牌。Core 事务内保存结果和 outbox，消费者按事件 ID 去重。

**高风险操作留在本机。** 后续若引入执行，流程为「只读扫描 → 计划 → 显示影响与恢复成本 → 用户确认 → 本机重新核验 → 记录逐项结果」。批准对象绑定设备、快照、目标指纹、计划哈希、策略版本和短期失效时间。确认后对象变化立即失效。设备持久化执行日志，若动作后断线，进入 outcome_unknown，先查日志和实际状态，禁止盲目自动重试。首版远程接口不提供删除、关机、解锁或车辆控制。

## 状态约束

queued → leased → running → succeeded / partial / failed。未开始可取消或过期，运行中请求取消须等执行端确认。租约过期只允许重新分配幂等读请求。当前只开放只读试点，plan 仅作为后续能力示例，不授予实际执行。事件桥接见 [Messenger](MESSENGER.md)。
