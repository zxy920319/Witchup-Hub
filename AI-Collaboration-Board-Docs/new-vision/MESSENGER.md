# Witchup Messenger · 实时消息边界

## 现有链路与拆法

核对 HA 项目 398c27d 的 host-integration/agent.py、gateway.py 和 schema.py。现有 Python 监控代理采集主机指标，通过 TCP 探测 Ollama 的端口可达性，不发推理请求。PC 走 SSH 标准流，RP4 可直接通过容器进程连接，网关用 Paho MQTT 发布 HA discovery、状态、可用性，并接收已限定命令。这是项目自有代码，无法由此认定另装了 HASS.Agent。HA 语音链路用模型属于另一条流程。

建议先旁路订阅现有状态，保持原网关、主机命令、发现和断线处理不动。Messenger 是逻辑模块，先以独立受限 MQTT 客户端配合 Core 收件箱运行。以后出现第二种传输或需独立运维时再拆进程。AI Gateway 只处理推理。消息数量不决定模型调用次数。

## 消息路径

主机采样 → 现有 HA 网关 → MQTT broker → 白名单订阅 → Messenger → Core inbox / outbox → 工作台或 Witchup Assistant。工作台用单向 SSE 获取更新，断线按游标重放，超出窗口请求完整摘要。刷新任务仍走 HTTPS 授权，不经 MQTT 广播。

|类别|处理规则|
|---|---|
|状态|只接收指定节点的 state、availability。retained 只初始化显示，检查 sample_time 与单位。离线或过时显示未知|
|事件|新鲜状态跨越阈值才产生 low_space 或 recovered，附设备、卷、来源、观测时间和事件 ID。首次订阅旧值不发告警|
|通知|以一次低位周期为键去重，配置唯一主渠道。发送失败可重试，送达与用户确认分开|
|命令|禁止订阅或转发 command，拒绝任意主题、自由文本执行、设备凭据与推理提示注入|

建议上游没有 ID 时按来源、设备、采样时刻和规范化值生成去重键，按设备和卷持久化最近采样与阈值状态。连接只授予所需主题的读取权，禁止复用 HA 管理凭据。先在离线样本上验证重复、过期、乱序、断线恢复与未知设备，再开真实只读订阅。停用旁路不影响 HA。
