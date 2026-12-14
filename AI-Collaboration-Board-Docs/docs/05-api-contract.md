# HTTP API 契约（0.14）

本章与 `contracts/openapi.json` 是完整本地首版实施基线；不是当前原型/健康服务已实现业务能力的声明。接口 `/api/v1`，GET/POST/PATCH；不要求云注册、支付或托管部署。FR-104–FR-116 / AT-068–AT-080覆盖新增范围。

## 1. 认证、授权与共同规则

下载并双击安装器启动本地应用；本机owner由安装器一次性高熵配对码经POST /local/bootstrap建立，不先注册云账号。仅绑定回环地址，严格Host/Origin与CSRF校验，HttpOnly SameSite cookie；HTTP回环cookie不错误强制Secure，启用HTTPS时必须Secure。不提供公网注册/密码登录端点；会话过期或撤销后须在本机原生入口重新配对。AI bearer受project grants约束；read、plan:write、claim、execution:start/report/complete、retro:write分别授权，不能修改owner授权、发布Instructions、审批工具或抢占任务。

单对象 `{data:{...},meta:{request_id}}`；列表另有`page:{next_cursor,has_more}`。OpenAPI命名响应严格限制字段，不接受任意自由对象。UUID对象ID、UTC时间；引用文字与命令均为数据，不自动执行。普通JSON上限1MiB，导入10MiB；仅图片附件允许限定二进制10MiB。

强ETag属于具体对象；覆盖写和状态命令需If-Match，缺失428、过期412。execution命令、claim、decision及closure用ticket ETag；session binding/resume/send用session ETag；provider reply用provider request ETag；reconcile用delivery ETag；tool与retro写用自身ETag。无If-Match的追加progress、资源创建和版本确认仍校验当前epoch/版本及授权。context ETag仅缓存签名，X-Ticket-ETag及data.ticket.etag用于任务写入。除一次性bootstrap及auth/logout外，所有业务POST/PATCH须UUID Idempotency-Key；认证/当前授权→幂等→ETag→业务校验，同actor+完整路径+key+body重放原业务结果，不生成新事件；同key不同body 409。token明文只返回一次，重放`token_secret=null,secret_reissue_required=true`；认证秘密不缓存。幂等记录不自动过期。外部provider调用不假设同等幂等保证。

所有UUID解析均检查本机workspace/project归属与授予范围。无权对象404，已知项目越权403。列表以(created_at,id)或(position,id)稳定分页；事件使用项目内提交顺序sequence，授权后才处理条件缓存。session事件使用持久本地sequence并保留provider_event_id去重；未知旧cursor返回409 CURSOR_EXPIRED并要求读取历史。

## 2. 路由目录

| 方法和路径 | 身份 | 语义 |
|---|---|---|
| GET /auth/csrf | 本机配对/无 | 本机未配对启动CSRF nonce；不创建云账号 |
| POST /auth/logout | owner | 撤销本机owner cookie会话 |
| GET /auth/session | owner | 当前本机owner会话与CSRF |
| GET /projects | owner/授权agent | agent仅见有grant项目 |
| POST /projects | owner | 创建项目 |
| GET /projects/{project_id} | owner/授权agent | 项目、仓库与设置摘要 |
| PATCH /projects/{project_id} | owner | 修改名称、设置或归档 |
| GET /projects/{project_id}/tree | owner/授权agent | 树、节点聚合数，带tree_version |
| GET /projects/{project_id}/nodes | owner/授权agent | 分类树稳定分页；默认排除归档祖先，可显式查归档历史 |
| GET /projects/{project_id}/progress | owner/授权agent | 有效叶子进度；node_id 与 parent_ticket_id 互斥；空范围 ratio=null |
| POST /projects/{project_id}/nodes | owner | 创建Node |
| GET /nodes/{node_id} | owner / project read | Read a node and its edit version, including archived nodes |
| PATCH /nodes/{node_id} | owner / plan:write | 改名/移动/排序/归档，验证子树约束 |
| GET /projects/{project_id}/tickets | owner/授权agent | node_id、include_descendants、state、q等过滤 |
| POST /projects/{project_id}/tickets | owner/授权agent | owner或plan:write agent创建任务 |
| GET /tickets/{ticket_id} | owner/授权agent | 当前任务与状态、ETag |
| PATCH /tickets/{ticket_id} | owner/授权agent | 修改定义、node、排序或人工指派；不能改active归属 |
| GET /tickets/{ticket_id}/context/changes | owner/授权agent | 比较本票已授权快照与当前权威内容的变更区段 |
| GET /tickets/{ticket_id}/context | owner/授权agent | 构建不可变context，返回ticket ETag |
| POST /tickets/{ticket_id}/start | owner/授权agent | 当前owner指派或获grant认领的执行者start |
| POST /tickets/{ticket_id}/transition | owner | prepare、block_before_start、unblock_before_start、cancel、reopen；不提供任意state覆盖 |
| GET /executions/{execution_id}/progress | owner/授权agent | 不可变进展历史，服务端时间及来源，分页 |
| POST /executions/{execution_id}/progress | owner/授权agent | 追加进展；无需If-Match，校验归属和epoch |
| GET /executions/{execution_id}/acknowledgements | owner/授权agent | 每次显式环境声明的不可变记录，分页 |
| POST /executions/{execution_id}/ack | owner/授权agent | 确认新snapshot与本地核对，要求ticket If-Match |
| POST /executions/{execution_id}/block | owner/授权agent | 阻塞，要求ticket If-Match |
| POST /executions/{execution_id}/resume | owner/授权agent | 恢复同execution，要求ticket If-Match及当前context |
| POST /executions/{execution_id}/handoff | owner/当前执行session | 结束旧execution并指派新agent，回todo |
| POST /executions/{execution_id}/stop | owner/当前执行session | 停止旧execution并回todo，保留指派或清空 |
| POST /executions/{execution_id}/complete | owner/授权agent | 完成事务，要求ticket If-Match |
| GET /tickets/{ticket_id}/executions | owner/授权agent | 执行、交接与结果，分页 |
| POST /tickets/{ticket_id}/confirmations | owner | 追加review/integration/deployment确认，可绑定active execution或completion |
| GET /projects/{project_id}/specs | owner/授权agent | Spec元数据列表 |
| POST /projects/{project_id}/specs | owner/授权agent | 新Spec |
| GET /specs/{spec_id} | owner/授权agent | owner可view=draft取得草稿和ETag；agent只读发布版本 |
| PATCH /specs/{spec_id} | owner/授权agent | 草稿、标题或归档 |
| POST /specs/{spec_id}/publish | owner/获规划授权session | 新不可变修订 |
| GET /specs/{spec_id}/revisions/{revision_no} | owner/授权agent | 指定发布正文与hash |
| GET /projects/{project_id}/instruction | owner/授权agent | agent仅见已发布正文；owner可选draft |
| GET /projects/{project_id}/instruction/revisions/{revision_no} | owner/授权agent | 读取不可变历史Instructions正文与hash |
| PATCH /projects/{project_id}/instruction | owner | 更新草稿 |
| POST /projects/{project_id}/instruction/publish | owner | 发布并使active context过期 |
| GET /projects/{project_id}/activity | owner/授权agent | 按after_cursor增量查询，可按object筛选 |
| GET /projects/{project_id}/export | owner | 完整单项目JSON或Markdown，不带凭据 |
| GET /workspace/export | owner | 完整逻辑JSON，含schema_version |
| POST /workspace/import/preview | owner | 预检受限JSON，返回内容hash和影响，不写业务对象 |
| POST /workspace/import/apply | owner | 仅空workspace，携预检hash，事务恢复 |
| GET /agents | owner | 身份列表 |
| POST /agents | owner | 创建agent |
| GET /agents/{agent_id}/tokens | owner | 分页读取token非秘密元数据和当前项目grant，不返回明文 |
| POST /agents/{agent_id}/tokens | owner | 创建/轮换，明文一次显示 |
| POST /tokens/{token_id}/revoke | owner | 立即撤销 |
| GET /health/live | 本机配对/无 | 进程存活，无版本和配置细节 |
| GET /health/ready | owner/授权agent | 回环存储与迁移就绪；不泄露配置 |
| POST /executions/{execution_id}/delivery-reports | owner/授权agent | 追加本execution成果合并/部署自报，不能写confirmed |
| GET /agents/{agent_id} | owner | 读取agent与当前ETag |
| PATCH /agents/{agent_id} | owner | 启用、停用或改名agent，不自动停止外部执行 |
| GET /local/app | owner | 本地生命周期、安装与能力发现 |
| GET /local/agent/whoami | session + read | 当前会话、项目、权限与过期时间；父令牌返回409 SESSION_CREDENTIAL_REQUIRED |
| POST /local/bootstrap | 本机配对/无 | 安装器一次性回环配对建立 owner cookie |
| GET /local/codex/auth | owner | 读取独立受管Codex认证观察，不启动provider |
| POST /local/codex/login | owner | 明确启动原生设备登录，认证材料留在受保护本机存储 |
| POST /local/codex/login/cancel | owner | 精确取消当前登录，不注销已有认证 |
| POST /local/lifecycle | owner | 显式安全关闭或重启 |
| POST /local/directories/pick | owner | 原生选择目录并产生受限授权 |
| GET /projects/{project_id}/sessions | owner | 项目会话与绑定能力 |
| POST /projects/{project_id}/sessions | owner | 创建管理会话或登记外部导入 |
| POST /local/agent/bind | AI token | 按 agent/project/session_key 原子创建或复用外部会话并自动取得凭据；单项目自动选择，多项目显式选择；自然幂等认证交换，无 Idempotency-Key 缓存和手工配对 |
| GET /sessions/{session_id}/credentials | owner | 分页读取session凭据非秘密元数据 |
| POST /sessions/{session_id}/credentials | owner | 一次性签发与父token、项目及session绑定的独立session凭据；父token撤销立即失效 |
| POST /session-credentials/{credential_id}/revoke | owner | 单独撤销session凭据 |
| GET /sessions/{session_id} | owner/授权agent | 会话绑定与可信运行状态 |
| PATCH /sessions/{session_id}/binding | owner | 验证目录及单写者后绑定 |
| GET /sessions/{session_id}/capabilities | owner/授权agent | 适配器分别报告能力 |
| GET /sessions/{session_id}/history | owner | 分页读取绑定 thread 对话 |
| GET /sessions/{session_id}/events | owner | 持久事件 cursor 回放 |
| POST /sessions/{session_id}/history/sync | owner | 显式核对原生历史，每批最多1000条；不发模型消息 |
| POST /sessions/{session_id}/resume | owner | 恢复原 thread 连接而不自动发起轮次 |
| POST /sessions/{session_id}/send | owner | 显式 start 或 expected turn steer |
| GET /deliveries/{delivery_id} | owner | 读取持久送达状态 |
| POST /deliveries/{delivery_id}/reconcile | owner | 不确定结果先与 provider 对账 |
| GET /sessions/{session_id}/requests | owner | 待处理 provider 请求 |
| GET /sessions/{session_id}/reply-history | owner | 分页读取已消费审批/回答的原决定、原答案和本地发送状态 |
| POST /sessions/{session_id}/requests/{request_id}/reply | owner | 精确 request 与 turn 的审批或回答 |
| GET /tickets/{ticket_id}/decision-context | owner | 读取当前任务与已发布上下文、原 thread/目录/问题/轮次的绑定摘要；仅本地读取，不调用 provider |
| GET /tickets/{ticket_id}/decisions | owner | 独立任务决定历史 |
| POST /tickets/{ticket_id}/decisions | owner | 仅保存决定；发送由独立显式命令 |
| GET /tickets/{ticket_id}/children | owner/授权agent | 子看板三列投影 |
| POST /tickets/{ticket_id}/claim | owner/授权agent | 获项目执行授权 session 原子认领叶子 |
| POST /tickets/{ticket_id}/release | owner/授权agent | 无活跃执行时释放本人认领 |
| POST /tickets/{ticket_id}/closure | owner/授权agent | owner或获execution:complete授权session验收父卡收口 |
| GET /projects/{project_id}/tools/revisions/{revision_no} | owner/授权agent | 固定工具清单不可变历史 |
| GET /projects/{project_id}/tools | owner/授权agent | 项目版本化 Skills 与 MCP 清单 |
| PATCH /projects/{project_id}/tools | owner | 发布锁定版本工具清单 |
| GET /projects/{project_id}/tools/readiness | owner/本session授权agent | 对照期望与已报告环境，不执行安装或认证 |
| POST /sessions/{session_id}/tool-reports | owner/本session授权agent | 来源明确的环境报告，版本/hash/可用性/认证分别记录 |
| GET /sessions/{session_id}/tool-reports | owner/本session授权agent | 读取不可变环境报告历史 |
| POST /projects/{project_id}/tools/sync-grants | owner | 授权当前清单的指定entry同步；不扩大路径或凭据权限 |
| GET /projects/{project_id}/tools/sync-grants | owner | 读取同步授权与撤销状态 |
| POST /tool-sync-grants/{token_id}/revoke | owner | 条件撤销同步授权，立即阻止后续授权使用 |
| POST /projects/{project_id}/tools/readiness | owner | 显式检查工具和独立认证就绪 |
| GET /projects/{project_id}/references | owner/授权agent | 项目 References 资源入口 |
| POST /projects/{project_id}/references | owner | 登记来源与读取条件 |
| POST /references/{reference_id}/check-source | owner | 显式检查授权本地来源，时间戳不保证持续可用 |
| GET /references/{reference_id} | owner/授权agent | 读取参考来源元数据 |
| PATCH /references/{reference_id} | owner | 更新参考元数据，不提升为指令 |
| POST /projects/{project_id}/attachments | owner | 限定图片本机附件上传 |
| GET /attachments/{attachment_id} | owner | 受授权读取本机图片 |
| GET /projects/{project_id}/retrospectives | owner/授权agent | 任务或根看板范围复盘 |
| GET /retrospectives/{retro_id} | owner/授权agent | 读取关联工作范围的唯一复盘原件 |
| GET /retrospectives/{retro_id}/revisions | owner/授权agent | 按身份绑定分页读取不可变复盘修订与来源 |
| GET /retrospectives/{retro_id}/revisions/{revision} | owner/授权agent | 按需读取提案的精确历史来源，不扫描全部修订 |
| POST /projects/{project_id}/retrospectives | owner/授权agent | 用户显式发起的复盘，可零产出 |
| PATCH /retrospectives/{retro_id} | owner/授权agent | 记录复盘正文与状态 |
| POST /retrospectives/{retro_id}/actions | owner | 去重 action 创建待办，不自动执行 |
| GET /projects/{project_id}/knowledge-candidates | owner/授权agent | 有来源候选的有界索引；不复制全文、不注入当前规则 |
| POST /projects/{project_id}/knowledge-candidates | owner/授权规划agent | 从本项目不可变复盘修订明确提交候选，不自批 |
| GET /knowledge-candidates/{candidate_id} | owner/授权agent | 读取候选原文、假设、用户分类及原件落实记录 |
| GET /knowledge-candidates/{candidate_id}/revisions | owner/授权agent | 不可变候选、审批和落实历史，按身份分页 |
| GET /knowledge-candidates/{candidate_id}/action-result | owner/授权agent | 只读核对已关联改进票的当前有效验收成果 |
| POST /knowledge-candidates/{candidate_id}/review | owner | 明确分类审批或拒绝；批准仍待落实 |
| POST /knowledge-candidates/{candidate_id}/implementation | owner | 核对当前已发布原件；仓库自报仍待外部验证 |
| GET /projects/{project_id}/background-options | owner/授权agent | 固定五张已署名本机照片、四种底色与照片默认遮罩22；不读取外部网址或文件 |
| GET /projects/{project_id}/documents | owner/授权agent | 根层文档索引及原任务定位 |
| GET /projects/{project_id}/instruction/acks | owner/授权agent | 读取显式逐session确认记录；与当前revision/hash比较新旧，不因读取自动确认 |
| POST /projects/{project_id}/instruction/acks | owner/授权agent | 显式确认确切发布版本与哈希 |
| POST /projects/{project_id}/specs/import | owner | 导入外部 Spec 为草稿并保留来源 |
| POST /projects/{project_id}/tools/sync | owner | 按授权可信源同步锁定工具版本并记录结果 |
| GET /tool-syncs/{sync_id} | owner | 读取工具同步安装认证分离结果 |
| GET /projects/{project_id}/tool-sync-intents | owner | 分页读取原始同步意图，重开后按原operation_key核对，不执行同步 |
| GET /tool-sync-intents/{intent_id} | owner | 原始固定条目、修订、结果未知状态与原结果 |
| POST /tool-sync-intents/{intent_id}/reconcile | owner | If-Match条件只读对账原缓存，禁止重新下载/安装 |
| PATCH /local/preferences | owner | 持久保存界面语言，不改写输入正文 |
| POST /tickets/{ticket_id}/split | owner/授权agent | 显式确认后单事务停止活跃叶子并创建子卡 |

## 3. 创建与准备任务

```json
{
  "title": "增加采集结果去重",
  "type": "code",
  "node_id": "11111111-1111-4111-8111-111111111111",
  "definition": {
    "description": "按已发布Spec处理重复帧",
    "scope": ["采集处理模块"],
    "out_of_scope": ["线上部署"],
    "acceptance": [{"id":"AC-01","text":"重复输入不重复落库","required":true}],
    "spec_ids": [],
    "depends_on_ids": [],
    "resource_scopes": ["repo:primary/src/collector/**"]
  },
  "completion_gate": "work_completed",
  "priority": "P2"
}
```

新票初始backlog。owner通过transition action=prepare变todo，由owner指派或获grant的session原子claim；可以在同一owner编辑操作准备时返回缺失项，避免创建后静默进入可执行状态。active票的assignee变更返回409 ACTIVE_EXECUTION，要求handoff。

## 4. context

响应的data含snapshot_id、snapshot_sha256、created_at、content及ticket:{id,etag}。content才是签名对象，包含ticket定义/task_version/assignment_epoch、instruction正文及hash、Spec发布修订、直接依赖成果和repository配置revision。完整合法形状见[示例JSON](../examples/sample-context.json)。

ETag响应头属于context内容签名；X-Ticket-ETag及data.ticket.etag是后续start/ack/complete的If-Match。二者不得混用。签名精确规则见领域文档第8节。example.invalid是保留示例域，不是实际项目来源。

## 5. start

Headers：Authorization或owner session、If-Match: "ticket-...-v12"、Idempotency-Key: <uuid>。

```json
{
  "snapshot_id":"22222222-2222-4222-8222-222222222222",
  "expected_assignment_epoch":2,
  "workspace_report":{
    "host_label":"desktop-a",
    "workspace_label":"rp4-ticket-021",
    "repository_id":"55555555-5555-4555-8555-555555555555",
    "repository_identity_match":true,
    "branch":"task/RP4-021",
    "base_commit":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "dirty":false,
    "dependency_checks":[],
    "checks_summary":"已核对remote与依赖，未改线上"
  }
}
```

201返回execution_id、ticket、acked_snapshot_id、assignment_epoch。general票允许无repository/commit，但host_label、workspace_label和核对摘要仍须有；纯资料工作可使用workspace_label=logical，不锁实际目录，必须显式workspace_mode=logical。code票只允许workspace_mode=filesystem。默认workspace_mode=filesystem。

第一期仅声明并校验dirty情况，dirty=true要求dirty_handling说明已有改动归属与隔离方法；不能直接强制reset。并行共享目录通过workspace_claim按project+host+workspace标识互斥，标识由使用者负责一致。

## 6. progress、阻塞、ack与交接

progress正文：{expected_assignment_epoch, summary, next_step?, evidence?:[], client_reported_at?}。服务器created_at为权威，客户端时间仅注明来源。一次写入不改变task_version，不要求If-Match；依然检查execution活跃、指派与epoch，旧上下文可以记context_stale=true。

block正文：{expected_assignment_epoch, reason, unblock_condition, next_step}。resume正文：{expected_assignment_epoch,snapshot_id}；snapshot须已ack且仍有效。未启动blocked票由transition unblock_before_start恢复todo，不伪造execution。

ack正文与start核对信息相同，snapshot必须属于同票，重算签名有效，再追加execution_acks。ack不自动证明测试通过，完成仍按当前验收检查。

handoff：{new_assignee,reason,handoff:{summary,source_refs,dirty_handling,tests,remaining,external_actions,next_step}}。stop：{reason,clear_assignee:boolean}。二者都结束旧execution、释放workspace_claim、递增epoch并回todo。owner应先在实际AI工具停止旧执行，本平台不发送终止信号。

## 7. complete

```json
{
  "expected_assignment_epoch":2,
  "snapshot_id":"22222222-2222-4222-8222-222222222222",
  "summary":"已完成去重并验证",
  "acceptance_results":[{"id":"AC-01","status":"pass","evidence":"测试日志引用或简短结果"}],
  "result":{
    "repository_id":"55555555-5555-4555-8555-555555555555",
    "base_commit":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "result_commit":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    "changed_paths":["src/collector.ts"],
    "artifact_refs":[{"kind":"commit","uri":"https://example.invalid/owner/project/commit/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}],
    "tests":[{"command":"项目实际测试命令","result":"pass","observed_at":"2026-11-29T17:00:00Z","evidence":"日志引用"}],
    "unverified":["未部署线上"],
    "handoff_summary":"成果位于指定commit，可供后续任务获取"
  }
}
```

强制验收漏项、重复AC ID、未知AC ID或非pass均422。general结果可使用result.body，最多200,000 UTF-8字节，不要求伪造commit。code要求的字段由服务端按type条件校验。complete不能直接提交confirmed_merged/deployed；那些只能来自owner的confirmations。成功200，响应同一completion_id、execution和done ticket、新ticket ETag。

## 8. 错误码

| HTTP | code | 客户端动作 |
|---|---|---|
| 401 | UNAUTHENTICATED / TOKEN_REVOKED | 获取合法凭据；不自动改用owner |
| 403 | FORBIDDEN / ASSIGNEE_MISMATCH | 请求owner授权或指派 |
| 404 | NOT_FOUND | 核对对象和项目权限 |
| 409 | ACTIVE_EXECUTION / WORKSPACE_BUSY | 不开始修改，等待owner协调 |
| 409 | ASSIGNMENT_CHANGED / EXECUTION_ENDED | 停止旧执行写入，交接 |
| 409 | CONTEXT_STALE | 获取新context，审查并ack |
| 409 | DEPENDENCY_NOT_DONE / DEPENDENCY_CYCLE | 展示依赖冲突 |
| 409 | IDEMPOTENCY_KEY_REUSED | 不盲目换键；先核对原请求 |
| 409 | MERGE_CONFIRMATION_REQUIRED | owner确认确切result_commit |
| 412 | VERSION_MISMATCH | 保留草稿，读最新ETag再比较 |
| 422 | VALIDATION_FAILED / CONTEXT_TOO_LARGE | 修正字段或拆分任务 |
| 428 | PRECONDITION_REQUIRED | 先GET对象取得ETag |
| 429 | RATE_LIMITED | 按Retry-After退避，原键重试 |
| 503 | SERVICE_UNAVAILABLE | 保留本地产物，恢复后核对归属 |

错误优先级：认证/当前授权 → 幂等重放 → If-Match → 执行/epoch/依赖/context → 字段语义；结构解析无效JSON可先400。跨项目无权访问统一404。服务端请求ID贯穿日志和响应，不包含密钥。

## 9. 更新检测和限流

GET activity?after_cursor=...&limit=50是网页增量入口，默认最近事件；首次明确cursor=0才从头分页。同项目事务先锁project再分配event序号并持锁至提交，确保不会跳过晚提交的较小序号。事件含受影响对象ID和版本，不默认携带全部长正文，客户端按需拉对象。context可If-None-Match，ETag按完整签名；304不创建ack。

agent初始每token读120次/分钟、写30次/分钟，另按agent汇总同上限防止多token绕过；owner限流单独设置，登录按账户/IP保护。值为初期默认可配置，行为及429测试必须有。每条写命令控制事务时间，网络抓取和文件访问不在事务中执行。

## 10. 自报、确认与归档边界

delivery-reports正文为{dimension:integration|deployment,state:reported_merged|not_merged|reported_deployed|not_deployed,result_commit?,evidence}，维度和state须匹配；code要求result_commit。只允许该execution作者或owner追加，不能改任务范围或归属。已结束execution的作者仍可补交该次历史成果自报，但不能progress/complete或覆盖新的execution；页面当前徽标仅使用当前execution/最新completion对应成果。

complete可用review_requested=true将审核标记pending，否则not_requested。confirmations的dimension=review时state只能accepted/rejected，rejected须reopen_reason且在同事务重开；integration/deployment的confirmed状态仅owner可写，绑定确切result_commit与execution/completion。有效owner确认优先于同成果的AI自报；owner撤销确认须追加reason，不删除历史。新execution/不同commit不继承旧确认。

归档对象或归档祖先下的业务写入返回409 ARCHIVED，restore归档本身及必要管理操作例外。归档任何范围前校验无active execution。逻辑导入preview/apply的HTTP正文上限为10MiB，其余路由1MiB，反向代理与框架使用同样例外配置。

## 11. Agent启用与停用

owner通过GET /agents/{agent_id}取得ETag，再以PATCH {name?,disabled?:boolean}更新，要求If-Match和幂等键。disabled立即使其全部token请求返回403 AGENT_DISABLED，启用不恢复已撤销/过期token。停用不终止外部AI、不结束active execution、不释放workspace_claim；owner须先实际停止工具，再用stop/handoff处理执行。恢复导入的agent默认disabled，owner核对后显式启用并重新签发受限token。


## 12. 本地会话、决策与工具命令

POST /local/bootstrap只接受本机原生入口一次性pairing_code；调用前/auth/csrf，nonce绑定cookie及严格Origin。成功消耗配对码并旋转cookie/CSRF；无密码注册或秘密幂等重放。/local/app返回实际installer/development及逐项能力，不把安装规格写成已安装。

SessionCreate managed创建受bridge管理thread；external_import只导入元数据/可读历史，未验证单写者前不得send；link_only禁用history/send等未支持能力。binding用session ETag校验真实thread与授权目录，单写者实际由bridge证明，不信任single_writer_confirmed客户端布尔。history/messages与events按本机持久cursor分页；session runtime与last_trusted_event_at只来自可信观察，断线显示unknown。resume仅恢复thread，不能暗发新轮。

DecisionCreate用ticket ETag/epoch保存本地决定，不改变归属或状态。SendRequest携ticket/decision/current snapshot、expected thread/turn/epoch，If-Match用session ETag；服务端再核对ticket当前owner绑定。mode=start要求idle；steer要求running且非空expected_turn_id匹配。busy不能无条件resume；等待空闲只保存决定，后续用户显式send。Delivery状态saved→sending→accepted/failed/unknown；accepted只证明provider接收。unknown先GET并reconcile，禁止换key盲重试；reconcile不发送新输入。provider_reply匹配requestID/thread/turn，approval仅approve_once/reject，user_input仅answer且完整问题ID，无长期权限扩大。已答/过期/错turn返回409，无普通prompt替代审批。

GET/PATCH project tools读写manifest及ETag；同步仅POST tools/sync在明确可信源、当前manifest revision和已有授权范围执行，锁定version/checksum不追latest。同步结果分别记录download/install/auth/readiness；失败不覆盖旧manifest，MCP认证独立人类授权。readiness当前revision才有效，required失败阻止相关start/complete；manifest改变使context/readiness过期。instruction/acks必须是显式session+已发布revision+sha256，send/read/304不自动确认。

References只登记来源、语言及访问条件；Spec import生成草稿保留source_reference_id，发布仍走修订流程。attachments上传二进制、GET二进制，限真实JPG/PNG/WebP ≤10MiB；无通用路径或远程URL读取。background随Project ETag原子更新，local_photo asset必须属于本项目，solid需color，照片需有效asset，shade0–65，Cancel不请求写入。

RetroCreate须已有用户显式复盘授权；agent retro:write只能指定project/ticket范围，不能自动发起模型。board scope ticket_id=null、ticket scope必须同项目ID；文档索引回指工作，不移动三列。action_key在retro内唯一；重复相同内容返回原票，不同内容409；只建todo待办不start。父closure重算后代签名与验收，变化会同事务令祖先失效。

ExportBundle schema_version=2的全部集合必填（可空数组）。manifest按集合名、count与该集合规范JSON SHA-256验证；attachment_blobs含受限base64，计入10MiB整体导入上限，超限走本机一致性备份。idempotency_history只保存非秘密对象结果引用，不导出token明文或cookie；导入生成本地恢复报告且不恢复有效凭据/写者。preview/apply不能自动激活历史session或重发delivery。

本机locale用PATCH /local/preferences及local/app ETag持久化，只影响UI标签，不翻译覆写用户正文。agent创建/写复盘须携authorization_decision_id指向本项目owner显式发起的决定；owner直接操作即该次授权。GET /local/app仍须已配对owner，未配对页面使用静态启动界面与/auth/csrf。

## 13. 原子拆分与授权父卡收口

FR-094 / AT-058：POST /tickets/{ticket_id}/split使用SplitRequest→SplitResultResponse。必填confirm_stop_and_split=true、expected_execution_id、expected_assignment_epoch、当前snapshot_id、session_id（owner可null）、reason、handoff_text和1–50个SplitChildDefinition。If-Match为父ticket当前ETag，Idempotency-Key为该次完整命令的UUID。owner可明确执行；agent必须是该active execution当前作者/绑定session，且同时持有本项目plan:write及execution:report grants，不能用正文session_id冒充身份。

服务端在同一SQLite BEGIN IMMEDIATE事务中验证父为未归档active叶子、execution ID/epoch/当前actor/context、所有子定义同项目/依赖无环/层级上限及验收完整性；记录handoff，停止旧execution、释放workspace claim、递增parent epoch并清除parent执行归属/session、父回todo聚合状态，创建子卡（初始backlog且无assignee/session），使祖先context/closure失效，写审计与幂等结果。子卡parent/project/node由服务端继承，载荷不得自选parent或跨项目；响应包含parent、children及ended_execution与新ticket ETag。任何子卡或校验失败整体回滚，旧execution/epoch/claims保持原状，不允许先独立提交stop后逐个创建；成功同key重放返回原全部结果。普通TicketCreate遇active parent直接409 ACTIVE_EXECUTION，只能用split转换。平台业务stop仍不替代真实工具已停止写入的核对。

MVP-FR-23：POST /tickets/{ticket_id}/closure接受owner，或经过身份核验且持有本项目execution:complete grant的session；ClosureRequest携session_id（owner可null）、最新snapshot_id、expected_descendant_signature、summary及验收证据，使用父ticket ETag和幂等键。服务端同事务重算全部有效叶子完成记录、依赖、验收、当前Instructions/Spec/祖先context与后代签名；证据缺失、active后代、过期签名或context均拒绝。无需也禁止创建父execution；成功追加Closure并使父done。授权session不得自批Instructions、修改grant、绕过叶子完成门槛或代替owner确认merged；任何后代变化仍令祖先收口失效。

本地session认证：工具token可读其grant范围；业务写入使用独立session bearer凭据；本地 AI 一次配置工具 token 后，可通过 POST /local/agent/bind 自动取得，无需 owner 逐 session 手工签发。凭据在服务端绑定父token、agent、project、session，不能用请求正文session_id冒充另一对话。父token到期/撤销或agent停用即时阻止其全部派生凭据；同token的三个session各持独立秘密。TokenCreate明确列出read、plan:write、claim、execution:start/report/complete、retro:write，授权不代表对应业务能力已经接通。

规划session创建/修改任务或Spec草稿必须带 `X-Planning-Reason`，值为percent-encoded UTF-8（例如encodeURIComponent），解码后最多2000字节。服务端记录理由、真实agent/session、来源If-Match及目标版本；发布与重开可使用已有change_note/reason。Agent读取Spec和Instructions只返回已发布数据，不暴露草稿正文或未发布标题；写响应也不回传此前私有草稿。Agent读取的响应缓存ETag按发布视图区分，条件写仍使用data.etag。历史Spec在升级时缺少已发布标题时，以Spec作为保守占位，直到下一次明确发布，不将当前私有标题回填为已发布内容。

工具环境来源：session_reported表示已认证session自报，owner_confirmed表示用户显式核对；unobserved不等于已安装。服务端比较固定版本和内容hash，单独处理MCP认证。required_ready只表示适用于本session的必需项满足其已报告要求；可选/不适用条目不伪造全局阻塞，也不代表provider已连接。原生同步能力不足时保留unsupported与具体download/install缺口，不把清单或授权记录当成安装/OAuth成功。

DEV-09契约补齐：progress evidence返回ArtifactRef对象，保留client_reported_at并明确owner_confirmed/session_reported与session_id；服务端created_at为主。handoff new_assignee可null表示释放，agent只能释放自己的归属，owner指派Agent时必须给出同项目new_session_id。执行历史保留handoff包。

execution_ack_reports追加保存start/ack的完整workspace_report及来源；同snapshot的再次明确核对也不覆盖旧声明。旧execution_acks仅作已确认snapshot成员索引，不用当前报告倒填旧声明。

DEV-10补齐只读入口：

| 路由 | 权限 | 用途 |
|---|---|---|
| GET /tickets/{ticket_id}/completions | owner/授权agent | 不可变逐项验收与成果，分页 |
| GET /tickets/{ticket_id}/closures | owner/授权agent | 显式父卡收口与当前有效性，分页 |
| GET /tickets/{ticket_id}/closure-preview | owner/授权agent | 有效叶子、缺口与服务端后代签名 |

DependencyContent与DependencyCheck分别引用completion_id或closure_id（仅一个非空），不把父卡收口伪装成叶子execution/completion。schema_version仍为2，现有叶子completion引用保持有效。complete的来源明确，code commit由报告定位，不自动抓取或验证仓库。当前confirmations仅支持owner对活跃代码execution的精确commit作integration confirmed_merged/revoked声明，其余维度由DEV11接入。

DEV-10合并确认绑定：integration声明必须携当前snapshot_id，服务端校验当前签名并保存repository_id、repository_configuration_revision及integration_branch。目标变化后旧声明保留历史但不能满足新的merged门槛；模态框打开后目标再变化也返回CONTEXT_STALE，不把旧目标声明静默应用到新目标。

DEV-11来源历史：

| 路由 | 权限 | 用途 |
|---|---|---|
| GET /executions/{execution_id}/delivery-reports | owner/授权agent | 不可变自报来源，分页 |
| GET /tickets/{ticket_id}/confirmations | owner/授权agent | 不可变人工声明/撤销/拒绝依据，分页 |

confirmations要求ticket If-Match；review必须指向具体completion，rejected须reopen_reason且当前Done成果同事务重开。撤销必须reason，不删历史。已结束execution作者可补交自身历史自报，不能借另一个session身份；错误commit/旧target记录不改变当前徽标。owner确认优先于同成果自报，撤销后显示对应自报或默认状态。独立delivery_sources明确来源，is_current区分当前与历史成果，原始completion及hash不因来源状态变化重写。

完成后的integration确认可用Project只读repository_configuration_revision与repository_id/integration_branch明确目标，不依赖当前任务依赖是否仍就绪；目标不匹配返回CONTEXT_STALE。开工中的integration确认仍须当前snapshot。自报integration可指定同票历史snapshot，默认该execution最后确认版本；保留原目标，不能静默改为新目标。deployment仅保存有来源观察，不调用发布流水线或提供deployed完成门槛。

DEV-11视图版本同时覆盖is_current及轻量分页签名；重开使旧cursor过期。Execution列表的只读integration_target来自该execution已确认的不可变snapshot，供表单准确显示历史目标；自报表单显式携该snapshot_id，不随其他窗口ACK自动改绑。合并确认草稿保存目标版本，目标变化会清除勾选并要求重新核对。

| GET /projects/{project_id}/attention | owner | 本地派生关注匹配、去重计数与当前直接卡祖先承载提示；不调用provider或读取文件正文 |
| GET /projects/{project_id}/ticket-index | owner/授权agent | 轻量摘要与完整正文检索，不返回完整定义 |
| GET /projects/{project_id}/ticket-outline | owner/授权agent | 只读看板结构，每页1–1000，q沿用完整正文匹配；不含正文摘要、祖先路径或执行详情 |
| GET /projects/{project_id}/ticket-order | owner/授权agent | 同父级、分类、状态及列的完整顺序和集合ETag |
| POST /projects/{project_id}/ticket-order | owner | If-Match条件整体排序，幂等且不改变业务状态 |

| GET /specs/{spec_id}/source | owner | 不可变粘贴导入原件、确切hash和来源时间；Agent不可读原始未发布来源 |

DEV24增量：SessionBind.thread_id=null明确创建新的应用管理thread；非null只允许本机managed registry原thread，不接受任意桌面ID。实际原生lease是写权限依据，single_writer_confirmed布尔不授予写权。ProviderRequest增加can_approve及approval_unavailable_reason；缺少实际操作原件或请求持续grant时只能拒绝，不扩大为长期审批。

空thread恢复补充：recover_empty=true携previous_thread_id与当前session ETag，仅在服务端确认没有已发送/待定/正在发送输入及交互观察时明确建立替代空thread；旧绑定进入不可变历史。已出现输入的thread仍只能对账或恢复原thread，不自动重建。


### DEV-25 本地决定与可靠投递实现（2026-12-03）

决定记录不可变；每任务 `version` 连续递增，旧版读视图为 superseded，只有最新版可交回。保存捕获 epoch/task version、完整上下文 snapshot/hash、原 thread/目录和 pending questions 摘要哈希。DecisionCreate 可带 snapshot_id，前端保留编辑起点版本并在变化后要求明确读取新上下文。未绑定 session 的决定仅可保存与复制。仅保存不建立 provider effect，也不改 ticket owner/execution/epoch/state；needs_attention 和 delivery_status 是独立读视图。

发送在 SQLite 提交意图后才调用原生通道，并在帧前再次校验最新决定及全部绑定。稳定 handback_id 和 command_sha256 只用于关联，不构成 provider 幂等保证。发送前已知失败可持原 key/body、当前 session If-Match 和 `Prefer: retry-unsent` 显式重试；saved/sending/unknown 均不能直接重试。重启把 abandoned saved 变 failed、sending 变 unknown；attempt UUID 比较阻止旧 worker 发帧或覆盖结果。

GET delivery 只读本地状态。reconcile 仅访问原 managed thread 的原生历史，最多10页×100项；start 须匹配 clientId 与完整原消息，steer 须匹配完整消息中的 handback_id、command_sha256 和上下文。空历史、局部历史或文本相似均不证明未发送。原生 receipt 可恢复本地 accepted；accepted 只证明接收，不代表理解、遵守或 Done。对账本地回执按原 key 持久化，重复请求不再次访问 provider。登录、目录隔离、busy/steer、原始 approval/input 的能力门槛保持 DEV-24 的边界；决定不替代原问题回答。


DEV-25 审查修订：带 session 的 DecisionCreate 必须携 `GET decision-context?session_id=...` 返回的 binding_sha256；它把当前 thread、完整目录授权、pending questions 与 expected turn 连同上下文/epoch 绑定到编辑起点。保存前变化返回409并保留原文；保存后 steer 仍只能指向决定保存时的原 turn。摘要不是认证凭据。各原生浏览器 page 取得独立决定草稿槽与租约，原 key/pending 操作不会被另一窗口覆盖；重启保留多个实例，可显式恢复未被其他窗口占用的实例。普通轮询不替换正在读取的旧决定页。对账先校验幂等键，再访问原生历史；匹配完整单一文本内容和正确预期轮次。


### 2026-12-03 合并前关注与原生轮次修订

steer 在持久化意图与发帧前均验证 conversation_turns 的原 ticket_id 和 assignment_epoch，不允许同session的另一张卡把输入送进当前卡的轮次。AttentionMatch 每页最多展开50条原因，reason_count 与 reasons_has_more 明确完整数量/未展开部分；分页签名包含全部共享来源集合，未展示来源变化仍使旧游标失效。来源集合不在全项目上展开为每后代×每来源对象；只在请求页物化有界原因。Spec关联来源仅包含同项目、已发布且本身/分类路径未归档的Spec。权威范围失效（归档、取消、不可访问）清除旧处理入口，离线和过期游标仍按各自语义保留可读内容。手机直达操作采用点击时的当前筛选和状态，分别定位原问题、连接恢复、决定或上下文区域。

### DEV-30 local retrospective record layer (2026-12-03)

Implemented record-layer endpoints are GET/POST /projects/{project_id}/retrospectives, GET/PATCH /retrospectives/{retro_id}, and GET /retrospectives/{retro_id}/revisions. Root listing returns bounded RetrospectiveSummary references, not copied bodies. GET detail owns the unique original. Optional ticket_id or node_id listing filters select exactly one work scope; an unfiltered project index lists all scopes. Board creation has null ticket_id and optional node_id. Ticket creation requires ticket_id and no node_id. Scope/task/provider state is never changed by a retrospective operation.

Every create includes a nonempty explicit user_instruction, immutable in provenance. Owner actions are owner_confirmed; project-granted plan:write session credentials can attest an external user request, labelled session_reported rather than independently verified owner authorization. Owner cookies never rescue an invalid bearer. This API records the caller's attestation; it does not inspect private external chats. Optional authorization_decision_id must point to an existing owner decision in the selected task subtree. Cross-project evidence is denied even when the caller can read both projects. Source IDs must be existing in-scope tasks/executions/completions/closures/decisions or linked references; source versions and explicitly reported unknown materials remain traceable.

All writes require Idempotency-Key; PATCH requires the current strong If-Match. One draft per exact task/classification/root-board scope is enforced transactionally (RETROSPECTIVE_OPEN includes the existing ID). Recorded originals are immutable (RETROSPECTIVE_RECORDED); later reviews are explicitly new records. Empty report bodies can close with a short nonempty receipt and no candidates or action tickets. Migration25 appends unique scope/revision tables and activity audit; migrations1–24 stay frozen. Native drafts retain exact text and unresolved original commands across navigation/restart; a lost successful response must use explicit original-key replay.

Candidate classification/approval, ordinary improvement tickets, merging/retiring guidance, and verified implementation in published originals are subsequent DEV30 work; the previously designed /actions endpoint is not yet locally implemented. No new historical text enters canonical task context merely because it was created or recorded. This record-layer evidence does not close full DEV30 or its shared acceptance cases.

### DEV-30 proposal and confirmed-action implementation (development)

Knowledge candidates are source-linked proposals, never a second current Instructions database. A proposal captures the exact immutable report revision/hash, original proposal key, future use, applicability, evidence, assumptions, suggested classification and exact prior candidate versions when revising/merging/simplifying/retiring. Project plan:write sessions may propose but cannot approve, create confirmed actions or assert implementation; owner-cookie presence does not rescue a bearer. The current bounded index excludes retired items by default, carries actual owner classification plus implementation status and omits body/evidence.

Owner review chooses project_fact/recommendation/execution_rule/improvement; approval remains pending. Rules require the owner-published project Instruction target. Platform-original proof must identify a newer current published revision/hash and exact contained excerpt; draft, old, archived or foreign originals fail. Prior implemented excerpts must actually be absent before replaced candidates retire atomically. Historical proposal bodies never enter canonical context; only actual original publication invokes existing context invalidation. An applied_to_revision receipt is historical proof, not a claim that later publications remain identical or that effectiveness is verified. Repository change receipts remain explicit owner reports with commit/path/evidence and pending_external_verification; no unobserved native git verification is implied.

POST /retrospectives/{retro_id}/actions requires the approved improvement candidate ETag, action_key and explicitly confirmed ordinary Ticket definition/parent/node. It uses the identical hierarchy creator, including active-parent, graph and closure invalidation rules, within one transaction. Duplicate confirmed action/candidate submissions do not create more tasks; a changed action payload conflicts. Creation retains backlog, no assignee/session and no execution. A late link failure rolls back numbering, hierarchy, candidate and activity. Action links are immutable separate relations; closed report bodies/revisions stay unchanged. Current retrospective action_ticket_ids and strong ETags reflect links; historical revisions retain their captured state. An improvement is implemented only after owner links the exact current accepted completion/closure proof; approval and task creation alone remain pending.

2026-12-04 review correction: project-scoped retrospective writes and candidate proposals require BOTH current read and plan:write grants. A known source UUID and owner cookie do not supply a missing grant. Logical proposal replay and owner rejection do not require predecessor versions to remain current; predecessor version checks still gate new proposals, approval and implementation. Unsupported repository replacements are refused during approval, leaving the proposal rejectable. Logical action_key cannot be replaced after a candidate is linked: new HTTP-key retries use the original action_key, while a substitute returns ACTION_KEY_CHANGED without acknowledging an unbound alias.

Owner-command success receipts must identify the exact submitted classification/decision or implementation proof. Action recovery also verifies that the candidate links the returned ticket before discarding the original request. Saved action confirmation is bound to the reviewed parent/task version/node scope and is invalidated on a newly read scope change. Detail and immutable history expose exact publication revisions/excerpts/receipts, repository reports, or accepted-work identities. Historical implementation proof on a retired predecessor is preserved unchanged; optional superseded_by links to the replacing candidate, whose receipt retains the exact owner text within the4000-character limit. Opening a retrospective filters its linked candidate list; project-wide replacement selection remains separately bounded.

### Persistent background catalogue

GET /projects/{project_id}/background-options returns a bounded fixed local catalogue with its own conditional ETag. Project background updates use the existing project If-Match and idempotency key. Bundled IDs and photographer/source credits must match the catalogue exactly; local_photo accepts only an already validated attachment owned by this project, with null color/credits/source. Solid requires a six-digit hex color and null asset/credits/source. Shade is an integer from 0 to 65. Existing project defaults remain unchanged; 22 is the picker default when first selecting a photo. Agents may read only their granted project catalogue and cannot change project backgrounds. Archived projects refuse background edits. Cosmetic changes never modify task context, progress or provider effects.

Workspace backgrounds require one validated image frame; multi-frame WebP remains available as an ordinary attachment but background assignment rejects IMAGE_ANIMATION_UNSUPPORTED. The picker refuses animation before showing a local preview. Saved local images use the existing protected GET /attachments/{attachment_id}; same-project ownership is validated when assigning the background. Native pending background requests are page-owned, durable before dispatch and treated as potentially sent after restart; pre-write freshness errors cannot discard their original keys.

### Logical export source records

GET /workspace/export and GET /projects/{project_id}/export are owner-only, no-store reads of the complete schema2 package; an agent bearer cannot borrow an owner cookie. Project export accepts format=json (default) or format=markdown. JSON includes54 exact required collections and a count/SHA-256 manifest; Markdown includes readable originals plus all non-binary source/history records, with an attachment hash/size list and an explicit instruction to use JSON for original image bytes and recovery. Untrusted text remains literal, the response is text/markdown with download disposition, and neither route fetches remote sources or reads registered local files.

Export-specific source DTOs preserve project numbering, active/current completion/closure pointers, immutable change notes, original Spec published title, row versions and execution session identity. Context rows retain their exact content/hash. Immutable decisions/completions/closures/confirmations carry source_sha256 and omit derived current-delivery fields where those are not part of the stored original. ExportActivityEvent includes exact retrospective/candidate source links; typed hierarchy history retains original publication hashes/notes. No field is guessed from an opaque ETag or the last history record.

Extraction uses one synchronous SQLite read snapshot, bounded row/object collection and image byte copies, then image validation outside that transaction with authority rechecked before responding. Maximum logical output is10MiB and100000 total collection objects; oversized or corrupt source fails explicitly with no partial package and no source mutation. The export has its own authenticated conditional ETag. Provider history includes session-scoped observations and all original binding/resume/send/reply input correlation; live connection/attempt/cursor/native receipt data is excluded. Historical idempotency metadata extracts safe identifiers and never copies a raw replay response into the package. Export does not reconcile or resend any effect. Preview/Apply and UI/recovery acceptance remain separate implementation steps, not implied by these read routes.


2026-12-07 增量：ProviderReplyHistoryListResponse 使用严格命名 schema。reply-history 在请求消费/过期或服务重开后仍可读，按原session授权和稳定游标分页；原答案保持原文。仅保存/正在发送/结果未知/发送前失败来自本地持久效果记录。本地已写出的reply没有协议采纳回执，仍展示unknown，记录不提供重新批准或盲目重发。该接口只读，不调用provider。普通决定投递的只读对账仍通过deliveries接口按原thread验证。

记录同时包含原operation_display、原questions与local_write_recorded，配合provider_request_id、thread_id及turn_id供用户核对原审批/回答上下文；local_write_recorded仅证明本地写出，不代表provider已采纳。

看板首屏使用TicketOutline/ListResponse建立完整作用域及计数，再以现有ticket-index的ids（每批最多100）获取可见摘要。outline的ticket_etag保留原条件写版本；cursor绑定授权项目、查询、页大小及不可变活动版本，版本变化或跨范围复用返回CURSOR_EXPIRED。原ticket-index分页上限100不变。此新增只读投影不更改业务数据或数据库schema。


原生工具同步的当前实现边界（2026-12-07）：owner逐项选择当前entry/source/version/SHA256并明确授权，支持1MiB内静态单文件SKILL.md与不含凭据的HTTP MCP定义；HTTPS固定对象或当前session实际目录grant内的file来源。source协议元数据可描述其他生态，但不会运行npm/pip/shell/stdio安装器。SHA不符、格式/路径/网络边界失败均保留缺口。

同步在I/O前持久化native_tool_sync_intents（迁移28）。GET项目历史/单条原意图保留原entries与operation_key；saved/downloading/published在进程重开后成为unknown，换key仍不能绕过。只读reconcile需要幂等键与原意图ETag，仅复核原pin缓存；不会读取新来源、执行安装或自动发送消息。物理恢复保留inactive原记录，逻辑导出排除机器本地重放授权，保留既有最终ToolSync历史DTO。

固定内容保存在产品私有项目版本缓存；只有当前项目/session的生成静态容器可被原生模型只读访问，数据库、账号凭据和其他项目缓存仍拒绝。新thread显式选择稳定容器；已有支持根的空闲thread通过unsubscribe/closed后resume原ID刷新，忙碌/待审批时不卸载。旧协议不能向不带selectedCapabilityRoots的legacy thread补加Skill根，返回TOOL_THREAD_REBIND_REQUIRED并保留历史，不静默换thread。

native_observed与owner_confirmed/session_reported分别保留。安装入缓存不等于ready；原生配置、固定字节、当前manifest/grant、MCP实际状态分别核对。撤销/清单变更在异步准备后、原生dispatch前及完成记录前复核；空选择刷新也生成missing观察，不能复活旧报告。重开、断线、缓存改变不会沿用原生ready。

HTTP MCP通过仅原生持有随机capability的loopback出站桥：每次请求解析并拒绝所有私网/混合DNS，固定连接IP和TLS主机名，拒绝重定向，剥离Cookie/Authorization，限制请求1MiB、响应16MiB与30秒总时限。超限或中断不能被正常结束为成功截断流。不把原始第三方endpoint直接交给Codex联网。auth=oauth的静态定义可保存，但此版本不自动建立该连接、不传递登录凭据，明确显示auth_required；真实OAuth授权成功未验收。

external provider 通过 managed 请求创建为 unbound，会话能力全关闭并标明 EXTERNAL_PARTICIPANT。GET /local/agent/whoami 返回 contract_version 0.14 与当前会话身份，不含秘密；沿用会话撤销、项目 read grant 与限流检查。


## 待办、默认指令与分层集成增量（2026-12-08）

新建和拆分的票据直接进入 todo，允许仅标题；旧 backlog 升级为 todo。编辑、认领和旧 prepare 兼容操作不检查描述/验收。实际 start 一次返回缺失的标题、描述、至少一条非空验收以及代码仓库配置；不评判要求质量。权限、依赖、工具和工作区检查继续独立执行。

根目录默认 Instructions 随产品提供，项目已发布 Instructions 独立保存。用户明确要求同步本地讨论时，AI 无论是否使用 Spec/Ticket skills 都通过条件 PATCH 补齐已确认描述和验收，保留原有有效要求；不自动同步每句对话。Witchup 是要求 SSOT，扩票和改验收先取得用户同意，API 权限与 PR 说明不代表同意。

work_branch 表示子项目自身工作分支；其子票据的目标取最近祖先 work_branch，子项目自身仍向上一级目标合并。没有祖先 work_branch 时取项目 repository.integration_branch。start 固定仓库配置和目标，目标变更需停止旧执行、明确核对后重启，不能通过 ack 悄悄改写历史目标。代码工作分支必须独立于目标和其他活动代码票据。

| Method | Path | Purpose |
| --- | --- | --- |
| GET /tickets/{ticket_id}/integration | owner/授权agent | 读取有效目标、准备凭据和最新合并证据 |
| POST /tickets/{ticket_id}/integration/prepare | owner/授权agent | 核对当前上下文、实际 Git 成果和目标，取得同目标串行凭据 |
| POST /tickets/{ticket_id}/integration/verify | owner/授权agent | 核验指定目标实际包含成果，保存不可变合并证据 |
| POST /tickets/{ticket_id}/integration/revoke | owner/授权agent | 明确确认成果失效，保留历史并重开原卡、标记依赖 |
| GET /tickets/{ticket_id}/pull-requests | owner/授权agent | 读取不可变 PR 成果记录 |
| POST /tickets/{ticket_id}/pull-request | owner/授权agent | 条件追加链接、实现摘要、测试、遗留问题和实际 PR 状态 |

For a merge already on the pinned target's first-parent history, preparation accepts an explicit
`existing_merge_commit`. Recovery requires an active ticket execution, the
exact result as the second parent, and the first parent as an ancestor of the
result. Verification still checks the target branch and issues the usual receipt.

以上写入需要 If-Match 与 Idempotency-Key；会话还需对应项目 execution:report 授权，PR 成果 expected_latest_id 防止覆盖并发记录。Git 检查只读取已获原生授权的目录。prepare 有效期十分钟，同目标互斥，过期或目标移动必须重新整合、测试和准备。默认 merge commit，仓库显式策略才采用 squash/rebase，记录实际策略。有远端必须 fetch 后核验远端目标；本地 merge 但未 push 不算完成。纯本地使用实际本地目标。合并操作本身由 AI 执行，此 API 不启动后台 watcher，也不强推分支。

代码 complete 必须有匹配执行、成果与固定目标的 Git 证据，人工声明不能替代。父项目需要全部有效子任务完成、整体验收通过和自身向上合并才能 closure。PR 成果写入不改变要求或自动完成票据。撤销不会删除完成/合并历史，也不会自动回滚其他代码。备份包含不可变审计证据，恢复不带回临时合并锁和旧授权。


### 本地 AI 一次授权（2026-12-08）

新签发的工具 token 默认持续有效（9999 年到期表示），可撤销；显式短期有效期仍最多 90 天，旧凭据不自动延期。CLI 通过 Windows DPAPI 保存工具 token，新会话与进程重启自动复用。自动派生凭据最多 30 天并按需自动续期；撤销、禁用、项目权限和 inactive session 在事务内重新检查，不以自动续期恢复显式撤销的权限。

绑定只存客户端 session_key 哈希。CLI 优先使用原生会话 ID；没有时复用 profile 默认绑定，无需人工配置 session。独立会话状态分别加密存储。手动注册会话和签发会话凭据界面已移除，保留旧 API 供既有客户端兼容；应用内受管对话仍由 Witchup 绑定。

自动绑定的外部 session 在 Git 集成时使用项目已明确授权且未撤销的 read_write 目录；缺失或只读仍拒绝。受管 Codex session 保持自身目录授权边界，不因项目目录存在而自动回退。代理请求不能自行指定路径或创建原生授权。


## 后台、外部 Codex CLI 与验收增量（2026-12-10）

| 接口 | 语义 |
| --- | --- |
| GET /tickets/{ticket_id}/sessions | List sessions associated with this ticket, ordered by this-ticket activity |
| POST /tickets/{ticket_id}/sessions | associateTicketSession |
| GET /tickets/{ticket_id}/assessment | readTicketAssessment |
| GET /tickets/{ticket_id}/owner-decision | readOwnerDecision |
| POST /tickets/{ticket_id}/owner-decision | authorizeOwnerDecision |
| POST /tickets/{ticket_id}/owner-revoke | revokeOwnerDecision |
| POST /tickets/{ticket_id}/owner-complete | executeOwnerDecision |
| POST /tickets/{ticket_id}/retry-acceptance | retryParentAcceptance |
| POST /tickets/{ticket_id}/assessment-reports | reportTicketAssessment |
| POST /tickets/{ticket_id}/acceptance-waivers | waiveTicketAcceptance |
| POST /tickets/{ticket_id}/user-close | closeTicketByUser |
| GET /local/codex-connection | getCodexConnection |
| POST /local/codex-connection | connectCodex |
| DELETE /local/codex-connection | revokeCodexConnection |
| GET /local/agent/resolve-target | resolveAgentTarget |
| GET /local/startup | getLoginStartup |
| POST /local/startup | setLoginStartup |
| GET /local/native/capabilities | getNativeCapabilities |
| POST /local/native | invokeNativeAction |
| GET /local/browser-session | Open a same-origin owner browser session |
| GET /local/native/events | Keep this browser page native claims alive |
| POST /sessions/{session_id}/open-original | openOriginalCodexSession |
| POST /tickets/{ticket_id}/session-handoff | previewSessionHandoff |

普通浏览器入口仅接受本机合法 Host、顶层文档导航及 none/same-origin Fetch Metadata；不开放跨站授权或通配 CORS。浏览器 Cookie 为 HttpOnly、SameSite=Strict，关闭页面只释放页面草稿占用，不结束服务或外部 Codex。

全局 Codex 授权包含当前及未来项目。模型账号由已安装 Codex 自己管理；Witchup 仅以当前 Windows 用户 DPAPI 保存自己的 API 授权。撤销立即阻止重新绑定及派生会话请求，不终止外部进程。native/startup/open-original/handoff 是有各自语义的原生/只读适配，不承诺通用业务幂等记录；startup 重复目标状态对账，open-original 由原生写入锁避免第二写入者，其余操作保留既有能力协议。

TicketSession 是票与会话多对多关联，只有当前关联票的活动用于排序、计数及游标签名。会话可有多条 execution；归属和启动检查按当前参与者及精确 execution。所有验收项通过并满足实际 Git、依赖、人工门槛才自动完成普通叶子；豁免不计入通过数，用户未完成关闭不产生成功成果或自动解锁依赖。父卡保留当前要求版本对应的明确用户验收。

离线报告使用原幂等键、原 ETag 与 expected-context，恢复后先核对要求、归属及 execution；冲突保留 needs_review，不用旧快照覆盖新事实。进度报告、Agent 存活观察、送达和验收是分别记录的事实。

## Headless management authorization

Project plan:write now includes same-project business metadata, node and ticket organization, references, draft Instructions, Spec editing/publication, tool manifest metadata and creating actions from approved improvement candidates. Assignment, native filesystem grants and credential administration retain their dedicated protocols. Read-only agents receive published document projections. Editors receive drafts and their document ETags, including across conversations.

Publishing Instructions requires instruction:publish. Proposal review and implementation receipts require explicit review:write delegation and the candidate ETag. Histories retain the real reviewer identity. Creating a project requires project:create on an enabled all-project connection. Owner settings can update or withdraw these optional grants using the existing versioned connection endpoint. Existing derived sessions consult current grants on every call.

The management CLI accepts only catalogued operations. Pending writes preserve the business object, request body, expected version and UUID before dispatch. Retry replays the original request, then reads the object or exact publication revision. A newer readback is returned with readback_matches=false and confirmed delivery. Paginated reads preserve next_cursor. The source guide documents command inputs and permission setup.

## Owner 业务结项（AICOLLABORATION-118）

普通分组父卡在子卡成果有效后自动收口，有独立条件的父卡需要当前证据，明确人工验收的条件仍需本人确认。CLI `retry-acceptance <ticket-id>` 只重试现有确认，不补写验收事实。按现状关闭使用 user-close，说明可选，保留原验收比例和决定时间，暂停保留恢复路径。条件豁免保留原始报告和豁免原因。

在任务详情或「需要你」打开业务裁决。Owner 核对版本、成果、全部阻塞和风险后说明理由，可直接结项，也可选指定 Agent 会话授权一次。CLI `owner-decision <ticket-id>` 读取当前签名和审计。Owner 用票 ETag、signature、reason 和 delegate_session_id（直接裁决传 null）提交。目标会话凭项目 execution:complete 权限和授权编号运行 `owner-complete <ticket-id> --grant-id <uuid>`。一小时内有效，Owner 可凭 grant_id 撤销。请求重试使用原幂等键。恢复的历史记录不赋予代理权。

owner_completed 计入 Done 并提供有效业务收口，原始通过数不变。失败、未跑、未合并和未部署继续按技术证据判定。新的目标分支需要新的集成证明，旧证明保留。版本或成果改变后须重新核对，既有裁决不会自动授权新版本。操作不推送代码、不部署、不终止外部进程。升级前备份，回退应在独立目录恢复升级前快照并保留升级后的原库和审计导出，勿向旧版导入新增事件。
