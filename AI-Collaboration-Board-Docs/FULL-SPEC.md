# AI协作任务平台完整阅读副本

版本0.14，2026-12-01。分文件原件为权威。当前基线：本地安装包、内嵌 Codex 对话、用户显式交回原 session、Projects 首页与递归三栏看板、权威 Instructions、Spec、References、项目工具清单和来源范围复盘。接口与开发票为待实施契约，不是软件验收证据。由 tools/build_docs.py 生成，请勿双向编辑。

## witchup 开发规格包

原件：[README.md](README.md)


版本：0.14；日期：2026-12-01，Europe/London。本包是正式开发输入，不是已实现的软件或发布证明。历史规则的修订见 [版本记录](VERSION-HISTORY.md)。

实际开发状态与剩余范围见[当前实施进度](docs/15-implementation-progress.md)，该进度记录与需求基线及软件验收分别维护。

### 当前产品基线

用户下载安装到本机，双击启动本地服务与工作台，无需部署托管服务或注册云账户。用户先创建 Project 卡片，再进入 To do / In progress / Done 三栏看板；卡片可递归包含子看板。AI 经授权 API 维护 Spec、任务、成果与问题。用户可在工作台内打开绑定 Codex 对话，处理决定后显式交回**原 session**继续；保持负责人和任务进度，送达不等于任务完成。产品不自主调度 session 或连续跑票。

Instructions 是项目协作要求的权威原件，owner 发布版本；Specs 保存范围与验收；References 保存外部文档、模型、图片、书籍等材料的来源和使用条件。每个项目维护 Skills / MCP 的固定版本清单，session 核对当前要求与自身环境。复盘附着在任务或看板，根层文档索引指向同一记录，不设 Retro 栏；结果允许为零，有用结果落实到相应原件。

中文／英文 UI、输入保留、可访问性和摄影背景均为交付范围。界面采用用户确认的等宽字体与照片适配卡片系统，不通过原型视觉声称接入已完成。本地运行不等于模型离线：Codex 等外部服务仍可能联网。

### 阅读顺序与权威

1. [当前 MVP](docs/15-collaboration-mvp.md)与[产品边界](docs/00-product-brief.md)：已确认行为、非目标和交付形态。
2. [稳定需求 ID](docs/01-prd.md)与[验收矩阵](docs/08-acceptance.md)：以本版 FR / AT 为实施追踪输入；旧草案的公开注册、四栏及双部署要求已修订，不能从历史版本重新引入。
3. [领域模型](docs/03-domain-data.md)、[AI 协议](docs/04-ai-protocol.md)、[API 文本](docs/05-api-contract.md)与[OpenAPI](contracts/openapi.json)：字段、状态、权限、并发与错误约束。
4. [UX](docs/02-ux.md)、[复盘与原件落实](docs/13-knowledge-retrospective.md)、[术语](GLOSSARY.md)。
5. [架构](docs/06-architecture.md)、[本地安全与恢复](docs/07-security-ops.md)、[路线图](docs/09-roadmap.md)、[风险与技术门槛](docs/10-risks-decisions.md)。
6. [Tickets 机器清单](contracts/implementation-tickets.json)和[开发票](docs/tickets/dev-01.md)：按依赖和 ready 定义推进，不按编号盲目顺序实施。
7. [新项目启动说明](docs/11-bootstrap-prompt.md)、[模板](templates/TICKET.md)、[示例](examples/rp4-obd.md)、[契约使用说明](contracts/README.md)。

ADR-0006/0007 记录来源范围复盘与项目指令权威；[ADR-0008](docs/adr/0008-local-app-and-session-continuation.md)记录本地安装、内嵌 Codex 和原 session 继续。第14章及较早 ADR 中的托管发布路径仅为历史，不能成为本地 MVP 的开发前置。

遇到冲突，以用户最新明确决定为先，再按当前版本的需求、领域/API 和验收共同核对；示例不改变规范。根工作区的 PRODUCT.md / DESIGN.md 及 UX 讨论属于本包的上游上下文；本包内部相对链接保持可独立分发。

### 开工与证据

已有仓库交付工程基础与内存交互原型，业务持久化、安装包和真实 Codex 对话尚未实现。现有 PostgreSQL 健康检查只证明此前基础可连接，不决定本地应用必须安装外部数据库。

DEV-19/20 的契约对齐责任已明确拆分到新版文档及后续实施票，不能继续用“以后补契约”掩盖实现范围。安装器和 Codex 适配器的技术验证须先产出版本、环境、恢复及错误路径证据，才能解锁相应功能；未验证的外部桌面聊天不能宣称可控制。

FR / AT 描述目标行为；ready 只表示可开始对应工作，done 必须有实际完成证据。文档校验通过不等于业务、浏览器、安全、安装、性能或恢复验收通过。正式范围与当前遗留风险见 [质量报告](QUALITY-REPORT.md)。

### 修改与自检

需求 ID 保留以追踪本版草案修订；改规则须同步领域、API、示例、验收、开发票与机器清单。本版对旧公开服务需求的语义修订在版本记录列明，不宣称旧版测试可沿用。

FULL-SPEC.md 是生成的连续阅读副本；分文件才是原件。不要双向编辑。在本包根目录执行：

```text
python tools/build_docs.py
python tools/validate_docs.py
python tools/build_docs.py --check
```

构建同时更新含字节数和 SHA-256 的 package-manifest.json。校验覆盖文档链接、需求／验收追踪、开发票双向覆盖与依赖无环、机器清单与票正文元数据、API 路由对应、JSON 引用、示例哈希以及生成物一致性。

## 协作任务台

原件：[GLOSSARY.md](GLOSSARY.md)


面向个人开发者的本地 witchup，首版采用双击安装包与内嵌 Codex 对话。下列术语区分任务执行、当前要求、参考资料、决定送达和改进工作。

### Language

**个人工作空间（Workspace）**：某位用户拥有的私有项目与协作记录集合，第一阶段只有该用户一位人类所有者。
_Avoid_: 全服务数据库、本地工作目录

**空间所有者（owner）**：管理自己**个人工作空间**的用户。
_Avoid_: 全站管理员、所有用户的owner

**项目（Project）**：**个人工作空间**中围绕一个目标组织任务、决定与成果的独立工作集合。首页的项目卡片代表一个项目，是进入该项目的入口。
_Avoid_: 任务卡、AI 会话、单次执行

**看板（Board）**：按工作状态展示某个**项目**或父级**Ticket（任务票）**下任务的视图。
_Avoid_: 项目本身、独立于任务的另一份工作记录

**服务运营者**：历史托管部署中的运行维护主体；本地 MVP 不要求这一角色或云服务注册。
_Avoid_: 默认有权读取所有项目的业务owner

**本地应用**：用户安装并在本机运行的应用服务与工作台。数据默认保存在本机；所接入的外部 AI 服务仍可能联网。
_Avoid_: 纯静态网页、保证离线模型、必须自行部署公网服务

**会话绑定（Session binding）**：将协作 session 与具体 provider、thread、工作目录和适配器能力关联的记录。
_Avoid_: 单凭工具名字或目录猜测聊天身份、默认能控制任何外部桌面聊天

**交回原会话（Hand back）**：用户显式将已保存决定提交给当前负责的同一 AI session 继续处理；保留任务归属和进度。
_Avoid_: 释放负责人、换人交接、自动 Done、未经用户操作自动唤醒

**决定送达状态**：对决定的保存、提交、接口接受、失败或结果不确定的独立记录；不等于 AI 已理解、已遵守或任务已完成。
_Avoid_: 保存成功就清除全部待处理提示、盲目重发结果不确定的请求

**会话适配器**：本地应用用于读取、打开、继续或观察特定 AI 工具会话的接口层，显式声明各项实际支持能力。
_Avoid_: SDK 自带聊天窗口、未验证的指定会话深链、不同客户端无协调同时写入

**Ticket（任务票）**：有明确目标、范围和验收条件的工作单元，可由被指派的人或 AI 执行。
_Avoid_: 用聊天窗口代指任务

**Execution（执行）**：某个执行者对一张 **Ticket** 的一次执行尝试，包含开始、进展和结束记录。
_Avoid_: Session、聊天会话

**工作单元**：一次有明确目标与结束边界的工作，可以是一张 **Ticket**、一轮 Spec 讨论或一个开发阶段。
_Avoid_: 用上下文压缩或关闭窗口定义工作结束

**任务上下文**：执行当前 **Ticket** 所需的要求、相关知识及来源线索。
_Avoid_: 全项目聊天历史、全部知识

**项目指令（Project Instructions）**：由 owner 确认并在平台维护的当前有效项目协作要求，是各获授权 AI 核对共同工作约定的**权威原件**。
_Avoid_: 某个聊天中的私有约定、复盘建议、相互独立维护的指令副本

**项目规格（Spec）**：定义**项目（Project）**或明确工作范围的目标、交付内容与验收标准的当前要求，可由关联文档共同表达。
_Avoid_: AI 行为指令、历史讨论全文、全部参考资料

**项目工具配置（Toolset）**：某个**项目（Project）**要求使用的 Skills 与 MCP 及其适用要求，是各 AI 检查自身工作环境的共同依据。
_Avoid_: 所有项目共用的全局工具集、某个 session 已安装工具的事实、工具账号凭据

**参考资料库（References）**：为**项目（Project）**提供支持材料的集合，可包含外部文档、资源及其适用说明，例如模型、图片、书籍和技术文档。
_Avoid_: 当前项目指令、自动生效规则、复盘历史的别名

**知识提案**：供 owner 判断是否接纳、修订或撤下共享知识的候选变更。
_Avoid_: 已生效规则

**项目事实**：有来源、适用范围和必要版本依据的项目情况陈述。
_Avoid_: 把推测写成事实

**建议做法**：在特定情形下可参考的方法，执行者仍需判断适用性。
_Avoid_: 强制要求

**执行规则**：owner 确认并在明确范围内生效的行为要求。
_Avoid_: AI 自行总结即成为规则

**复盘（Retrospective）**：围绕指定的 **Ticket（任务票）** 或 **看板（Board）** 所代表的工作范围，检查执行情况、筛选未来改进的活动，结果允许为空。
_Avoid_: 任务进度栏、定时自我反思、每次必交报告

**复盘文档**：一次**复盘（Retrospective）**的持久记录，关联其来源任务或看板，保存范围、观察、证据及结论，供人和获授权 AI 后续查阅。
_Avoid_: 任务状态、只存在某个聊天中的总结、自动生效的规则

**项目经验**：**项目（Project）**中可追溯的历史复盘及其有依据的认识，供后续工作参考。
_Avoid_: 全部聊天历史、未经判断即适用于所有项目的规则

**Action item（改进工作项）**：需要实际执行和验收的改进工作，可经 owner 确认形成 **Ticket**。
_Avoid_: 执行规则、已落实改进

**权威原件**：某项内容的有效原始记录，其他位置通过引用关联。
_Avoid_: 多处独立编辑的相同正文

## 产品边界与决策

原件：[docs/00-product-brief.md](docs/00-product-brief.md)


基线：0.14 DRAFT，2026-12-01。正式开发前同步规格与票，不代表已有产品实现或通过软件验收。当前体验原件见[第15章](docs/15-collaboration-mvp.md)，本地交付决定见[ADR-0008](docs/adr/0008-local-app-and-session-continuation.md)。

### 1. 用户与产品

面向一位人类 owner 同时指导 3–5 个 AI session 的本地 witchup。用户双击安装包安装、双击入口启动；应用启动本地服务并打开工作台。托管注册、支付和服务器部署不再是首版使用前提；外部模型服务仍可能需要网络、账号与费用。

多个对话共享当前要求、范围、决定、归属、成果和经验，减少用户重复转述。首页先列 Project 卡，点击项目后进入 To do / In progress / Done。卡可打开递归子看板，父卡聚合有效叶子工作但需要显式验收收口；任务完成、模型本轮结束、人工确认、合并与部署分别记录。

### 2. 核心闭环

创建项目卡 → 点击进入空三栏 → 用户指导 AI 建 Spec/父子卡 → 叶子认领并核对 context → 进展/问题 → 用户在绑定 Codex 对话或任务中保存决定并交回同一个 session → 按成果与验收完成 → 父卡显式收口。仅保存决定与真实发送分开；同会话交回保持原 owner、execution、epoch 和进度，不是释放或转交。

Codex 是第一个嵌入对话适配器。应用管理 thread 与外部桌面已有 thread 分开；打开原工具、读历史、发送和审批各有独立能力及实测证据。明确发送可以 start/steer 真实轮次；平台不自主选票、唤醒或连续调度模型。没有可靠发送通道时提供复制说明，不虚报已送达。

### 3. 权威信息

| 内容 | 当前原件 |
|---|---|
| 项目 Instructions | 平台 owner 发布的 revision/SHA-256；外部接入文件只作入口或受控同步副本 |
| 当前目标、范围、交付与验收 | 发布的 Spec 与 Ticket 定义；外部 Spec 可导入草稿并审阅发布 |
| 决定 | 对应原件或任务的来源变更记录，不建竞争正文 |
| References | 文档、图片、模型、书籍等来源、用途与读取条件；不承担规则权威 |
| Skills/MCP | 项目固定版本清单与各 session 的实际就绪状态；认证秘密另存 |
| 复盘 | 关联任务/看板的唯一记录，项目文档根层索引直达来源；不是状态或栏 |
| 代码与成果 | 登记仓库、基线/结果 commit，或可独立验收的一般成果 |

默认获授权 AI 可读本项目历史；跨项目需明确授权。复盘可零产出，批准的经验按用途落实到 Instructions、Spec、任务或仓库原件，不能自动成为规则。

### 4. 必保留的可靠性

一票一 active execution、共享工作目录互斥、ETag/版本冲突不覆盖输入、assignment_epoch 阻止旧执行回写、幂等请求、事务事件/证据/完成、context_ack 后事务重查、依赖/仓库/证据门槛、明确来源与可信观察时间。不同绝对目录合法，同仓库与可取得成果必须核对。未知运行不释放负责人，provider 接受输入不表示已理解或完成。

本地数据与安装文件分离；刷新、重启和升级保留草稿、背景、会话绑定及已保存未送达决定。投递失败可恢复，不确定结果先对账；恢复停用 active，不自动重放现实动作。回环鉴权、来源校验、授权目录与 provider 凭据隔离是首版要求。

### 5. 范围和交付

包含双语 UI、保留来源原文和草稿、照片背景/本地上传/shade、SF Mono 本地优先与 DM Mono fallback、嵌套关注直达和手机数量。当前高保真 HTML 原型只用内存，不是安装应用、真实 API 或已集成 Codex 的证据。

不含自动找活/调度、团队、支付体系、任意聊天接管、自动 Git 合并/部署、任意目录读取或资源自动抓取。References 默认引用；背景导入为受控例外。MIT、真实 GitHub 与第三方声明继续保留；原托管/自行部署章退役为历史，不作为当前门槛。

### 6. 0.14 草稿迁移

保留 FR-001 至 FR-103 中已有编号与 AT-001 至 AT-067，修订旧 DRAFT 中 FR-080 至 FR-087、FR-090/091/093/096 等含义；新增 FR-104 至 FR-116 对应 AT-068 至 AT-080。没有删除稳定 ID 或据旧测试宣称新范围通过。DEV-19/20 及后续票须使严格契约、实现和验收责任一致后进入正式开发。

## 产品需求

原件：[docs/01-prd.md](docs/01-prd.md)


基线：0.14 DRAFT，2026-12-01。本轮修订旧草稿的产品含义并保留全部稳定 FR/AT ID；不是已发布软件的破坏性迁移，也不宣称测试通过。当前产品为本地安装应用，原托管章节仅留历史。

### 1. 角色与授权

本机安装只有一位人类 owner，管理本地私有空间、项目、授权和数据。无需注册托管账号、支付或部署服务器。agent 是独立受限身份；凭据绑定 agent 与项目能力，不能据名称推断真实身份。应用 owner 与外部 provider 登录分别处理。

0.13：获规划权限的 AI 可在用户指导下经 API 创建/修订/发布 Spec、建立和拆分嵌套 Ticket、同步工作决定并认领明确叶子票；无需用户逐卡操作或先网页指派。工具 agent 与协作 session 分开，3–5 个 session 可读共同授权项目中的进展与成果。AI 不能管理账号/grant、审批自身知识、发布共同长期规则、抢占他人执行或伪造人工确认。手动 retrospective 属于 MVP，允许零产出。具体权限、session 绑定与新接口由 DEV-19/20 契约化，现有 token 不自动扩权。当前体验原件见[第15章](docs/15-collaboration-mvp.md)。

### 2. 项目与层级

- FR-001：owner 可创建、重命名、归档项目，项目 key 在个人workspace内唯一且创建后不可改，如 RP4。
- FR-002：项目下使用统一 Node 构成目录树，节点可称模块、子项目或分类；产品不把用户术语硬编码为固定层级。最多 8 层节点，不含项目根与 ticket。
- FR-003：顶层 ticket 挂在项目根或某一个 Node；子 ticket 挂在同项目的一张父 ticket 下，继承所在模块范围，细则见 FR-092 至 FR-097。Node 不能跨项目移动、成为自己的后代；有活跃 execution 的子树禁止移动和归档。需要时先明确交接/停止。
- FR-004：Node 不可被拖入任务状态栏。其进度由后代叶子 tickets 计算，不能人工标成 Done 掩盖未完成票。
- FR-005：归档项目/Node/票保留历史，默认隐藏，可恢复；任一归档祖先下禁止执行和定义写入，存在活跃execution时禁止归档。第一期不提供业务对象永久删除。

同名 Node 允许但在界面显示完整面包屑；同一父节点下排序独立。票编号为项目内递增序号，如 RP4-001，作废号不复用。

### 3. Spec

- FR-010：Spec 属于项目或 Node，可有多张 tickets 引用；ticket 最多引用 5 个同项目 Spec，允许无 Spec 的一般事务票。
- FR-011：每个 Spec 有草稿及不可变发布修订。owner 或获规划权限的 AI 编辑草稿、查看差异、发布，生成 revision 和内容 SHA-256；下一次修订不改历史正文。
- FR-012：代码票进入可启动状态时，所有引用 Spec 必须有已发布 revision。发布新修订使相关活跃 execution 的 context 过期，要求重新核对；不会自动把已完成票重新打开。
- FR-013：删除尚有引用的 Spec 用归档替代；存在未完成引用票时禁止归档。历史完成记录仍能访问当时修订。

### 4. Ticket

- FR-020：字段包括标题、类型（code/general）、描述、范围、不在范围、验收条目、优先级、Spec 引用、依赖、建议资源范围、负责 session、父卡关系、完成门槛。
- FR-021：状态固定为 backlog、todo、in_progress、blocked、done、cancelled。中文为待整理、待办、进行中、阻塞、完成、取消。这是执行状态，三栏看板展示映射及关联复盘文档见 FR-093、FR-096，不新增一个伪造完成的执行状态。
- FR-022：backlog 可不完整；进入 todo 须有标题、明确任务说明和至少一条有稳定 ID 的验收条目。代码票还须绑定主仓库。
- FR-023：依赖仅限同项目、不可自引用或成环；所有依赖必须 done 才能 start。cancelled 不等于满足依赖，owner 必须显式调整。
- FR-024：owner 指导外部 session，获授权 session 可对明确叶子 ticket 原子认领并开始，无需 owner 先网页指派；一票仅一个 active execution/session。平台不自动找下一票、调度或唤醒 AI，其他 session 不可抢占。
- FR-025：活跃 ticket 的任务定义可以被 owner 或获规划权限的 AI 按用户约定修改，但修改会使 context 失效；不能偷偷改变验收条目后让旧 execution 完成。
- FR-026：owner 或获规划权限的 AI 可按用户指导重新打开 done/cancelled，须理由，进入 todo；历史完成记录保留，下一次为新的 execution。被依赖票重新打开时，不回滚已完成下游，给关联下游显示「依赖已变更，待核对」，未完成下游 start/complete 重新检查依赖。

优先级固定 P0、P1、P2、P3，默认 P2。截止时间可选，逾期只提示，不自动改变状态。

### 5. 执行、进展与完成

- FR-030：start 原子地产生 execution、设置 in_progress、记录 agent、assignment_epoch、基线与 context；同时只能有一个活跃 execution。
- FR-031：progress 追加简短记录，含已完成、下一步、阻塞和 evidence 引用。用户看到最后上报时间；不展示虚构百分比、token 或命令流。
- FR-032：block 要求原因、需要谁/什么条件解除及下一步；解除后恢复同一 execution 为 in_progress，不自动转交其他 agent。
- FR-033：handoff 可由当前执行 session 释放自身工作，或由 owner 强制发起；旧 execution 结束，递增 assignment_epoch，新执行者显式 start。交接包须包含当前结果、来源、未提交修改说明、验证、剩余项和禁止重复操作。
- FR-034：complete 为原子命令，校验 assignment、最新 context、依赖和完成门槛，写入 completion 记录，结束 execution 并转 done。重复请求安全返回同一结果。
- FR-035：每条验收条目须有 pass/fail/not_run 和说明。code 票要求结果 commit、基线 commit、仓库身份和测试证据；general 票要求至少一个成果引用或可独立验收的正文结果。
- FR-036：Done 默认 work_completed：本票所有强制验收项通过，代码产物可定位。允许将部分验收项在定义时设为非强制，not_run 必须解释。可选 merged 门槛：在 work_completed 基础上还须 owner 确认已进入指定 integration branch。第一期不提供 deployed 完成门槛。
- FR-037：review_state（not_requested/pending/accepted/rejected）、integration_state（not_applicable/not_merged/reported_merged/confirmed_merged）和 deployment_state（not_applicable/not_deployed/reported_deployed/confirmed_deployed）为独立记录。AI 只能自报，只有 owner 可确认；rejected 要同时显式 reopen，不允许 done+rejected 长期矛盾。

「确认」指 owner 作了声明，不等于平台自动核实远程服务。UI 对来源明确标注「AI 上报」「人工确认」。共享文件夹的未提交改动不能作为 code 票最终 Done 交付，需提交可定位 commit；不强制平台代推送，交接前须确认接手者能获得成果。

### 6. AI 接入与版本

- FR-040：owner 发布项目 instruction，API context 返回其版本、哈希、正文，以及 ticket 定义、发布 Spec、直接依赖成果摘要和仓库信息。
- FR-041：所有工作目录可不同。每个 execution 记录 workspace_label、host_label、repository_id、branch、base_commit、dirty 和本地检查摘要；路径可省略或设私有，不上传文件树。
- FR-042：客户端提交 context_ack，绑定当前 instruction_revision、task_version、Spec revisions 和来源基线。上下文过期时 complete 返回明确冲突，progress 仍可追加并标旧上下文。
- FR-043：context 默认精简，指定 include 才附带历史和完整依赖正文；分页、变更 cursor 和条件读取减少重复阅读。
- FR-044：生成「复制给 AI」文本，包含票 URL、ID、API 入口、协议链接与起止操作；不包含 token。凭据由 AI 工具的安全配置提供。

### 7. 可视化与找任务

- FR-050：首页项目卡显示有效叶子票总数、Done 数、阻塞数和最近报告。
- FR-051：项目树和选定范围看板联动；默认显示当前项目/模块范围的顶层卡，进入卡内显示直接子卡；可切换聚合查找后代，每卡唯一出现且显示祖先路径。
- FR-052：支持列表、按关键字搜索标题/正文、按状态/执行者/优先级/标签过滤；过滤不改变持久排序，拖动仅在无搜索/过滤且本层视图启用。
- FR-053：详情展示 Spec、验收、依赖、工作位置、版本、执行、证据、历史；提供永久 URL。页面刷新和直接深链都可打开。
- FR-054：网页在线时每 10 秒增量更新，切回页面立即刷新；5 秒轮询执行状态可按需手动开启，不触发任何 AI 请求。离线展示上次同步时间和过期提示，恢复后重新获取再写入。
- FR-055：done/有效总票数作为任务完成率，不代表工作量百分比；cancelled、归档票排除。分母为零显示「暂无任务」，不显示 100%。受过滤后的可见数与整个范围总数分开。

### 8. 数据与管理

- FR-060：owner 创建、轮换、撤销 agent token；明文只显示一次；撤销后新请求立即拒绝。
- FR-061：重要写入产生 actor、服务器时间、前后版本、原因及 request_id，可查对象活动流。owner 也无法通过普通 API 修改历史事件。
- FR-062：owner 导出获授权本地空间的完整逻辑 JSON 包及单项目 Markdown，排除 token、登录 session 和 provider 凭据。导入先预检完整性、版本、大小、引用及历史身份，再事务写入空目标；首版不自动合并现有数据。失败不破坏原数据，恢复出的身份不自动获得权限。
- FR-063：数据库备份和恢复有明确操作说明，执行实际恢复演练，不能以导出按钮替代数据库备份。

### 9. 产品默认值与限制

标题 1–200 字符；普通短描述 4,000 字符；单篇正文 200,000 UTF-8 字节；每票验收 1–100 项；progress 正文最多 8,000 字符；每票依赖最多 50 个；普通单请求正文最多 1 MiB；逻辑导入 preview/apply 为 10 MiB 的受限例外，超限413。列表默认 50、最多 100。每个 project 最大 10,000 票、2,000 Node；超限返回明确错误，不截断写入。References 默认保存引用，不自动抓取或托管二进制；项目背景支持受限 JPG/PNG/WebP 本地导入，此例外须校验类型、解码和大小并持久保存。

### 10. 共享知识与手动复盘（0.10 产品范围）

规范细节以[知识与复盘设计](docs/13-knowledge-retrospective.md)为原件；以下稳定需求由DEV-19先契约化，不表示现有API已覆盖。

- FR-070：任务上下文直接提供完整验收、必要约束与当前明确要求，其余相关材料按需读取；按适用范围选择知识，不把全部历史或全项目经验注入每票。
- FR-071：代码相关说明随仓库版本，产品要求及协作记录在平台；索引注明来源，相关改动检查受影响说明，保持原件唯一及必要注释。
- FR-072：用户当前明确指令优先于AI经验/建议，系统与工具限制仍有效；要求带来源及范围，跨AI延续经授权同步，不能通过知识提案修改任务或伪造命令成功。
- FR-073：AI仅提交知识候选，owner审批其为项目事实、建议做法或执行规则；审批、原件落实、生效及效果不混同，未经批准的经验不成为强制规则。
- FR-074：仅提交有具体未来用途、有来源且未被覆盖的改进；支持修订、合并、简化和废止，旧版保留追溯并退出当前有效上下文。
- FR-075：用户围绕明确工作单元手动发起复盘，外部AI按需复用执行证据；聊天关闭、压缩和固定时间不自动触发，收尾仅补有用信息。
- FR-076：复盘可零产出，无有用改进时简短回执即可，不强制空文档、知识条目、action或额外长报告。
- FR-077：需实际执行的改进经owner确认形成普通Ticket；批准不等于落实或有效。后续相关任务按需应用与核对，有依据才修订，不要求每票提交效果报告。

### 11. 本地个人空间（0.14 修订原 FR-080 至 FR-087）

当前行为原件见[第15章](docs/15-collaboration-mvp.md)及 ADR-0008；第14章退役为历史上下文。DEV-20先完成本地身份、数据、接入契约与实施拆分。

- FR-080：安装后可在本机初始化并进入应用，无托管注册、邀请码或公网服务前提；本地应用鉴权与所选 AI provider 登录分开。
- FR-081：本机个人空间仅一位人类 owner，项目、来源、决定与数据默认私有；首版不含团队成员或共享审批权。
- FR-082：业务对象、搜索/统计、深链、活动、context、缓存和幂等按已验证本地空间及项目授权隔离；知道对象 ID 不取得访问权。
- FR-083：agent、token、grant、session、指派和复盘操作属于获授权本地空间；不同项目或凭据不得借用身份串写。
- FR-084：本地逻辑恢复只处理明确目标，预检历史 ID、引用与版本，拒绝或明确映射冲突，不覆盖其他项目及 provider 凭据。
- FR-085：首次使用从安装启动、打开授权目录、创建项目卡、进入三栏、配置受限 AI、绑定会话到查看成果；空项目允许先建任务，不强制完成背景与全部工具配置。
- FR-086：本地核心流程无需购买套餐、支付绑定或官方托管账号；模型服务可能有自己的登录及费用，不虚报模型离线可用。
- FR-087：本地发布前验证回环鉴权、来源校验、请求限额、目录权限、凭据隔离、启动/退出/更新/卸载及备份恢复；不以页面原型或旧公网注册检查代替。

### 12. 开源与MVP交付（0.12）

当前范围以[第15章](docs/15-collaboration-mvp.md)为准：FR-070 至 FR-077、FR-092 至 FR-116进入本地 MVP。MIT 与真实源码发布要求保留，托管注册/部署不再是前置；旧接口/实施票须重排。

- FR-088：选择MIT开源，发布前提供完整许可证、真实版权署名、第一方适用范围及第三方声明；用户私有数据不在代码开源范围内。
- FR-089：产品公开交付入口提供真实 GitHub、MIT说明、本地安装包及安装/升级/数据说明；未发布地址不伪造链接。
- FR-090：交付本地安装应用，同源核心含嵌套协作、手动复盘与有来源改进审批；双击安装和启动为主路径，提供初始化、升级迁移、备份恢复及卸载数据保留/清理说明，不依赖官方账号或商业许可。
- FR-091：MVP聚焦本地个人多 session 协作、项目首页、递归三栏子看板、嵌入 Codex 对话、同会话决定续接、关联复盘及轻量改进审批；团队、支付体系与自动调度不驱动首版。

### 13. 嵌套卡片与多 session 协作（0.13）

下列为当前产品要求与建议默认行为，具体交互详见[第15章](docs/15-collaboration-mvp.md)。技术契约尚未实现。

- FR-092：Ticket 可直接包含同项目子 Ticket，子卡也可继续嵌套；单父归属、稳定 ID/深链、禁止环与跨项目，建议最多 8 层卡，Node 是可选分类而非子卡替代。
- FR-093：项目与递归子看板固定 To do / In progress / Done 三栏；默认直接子卡，聚合搜索去重并显示祖先路径，阻塞是标记，待整理折叠、取消历史可查；Retro 不形成列。
- FR-094：叶子票可认领执行，聚合父卡不可直接执行；活跃叶子拆分须当前执行者或 owner 显式停止并拆分，同事务结束旧执行、递增 epoch 并建立子卡，失败回滚。
- FR-095：父卡以有效后代叶子票汇总进度、负责 session 与问题，不重复计数；子卡完成后仍须授权操作者显式提交父级验收收口，缺子卡成果或自身验收不得 Done，不伪造父卡代码 execution。
- FR-096：Retro 是关联指定任务或看板的复盘文档，不是执行状态或看板列；入口留在工作范围，项目文档根层索引引用唯一记录并直达详情。复盘不改归属与进度，不自动调用模型，零产出有效，同一任务至多一个开放复盘。
- FR-097：父子关系变更有审计/版本检查；活跃子树禁止移动/归档，禁止祖先后代互为执行依赖。子卡重开、新增工作或恢复未完成卡使已完成祖先收口失效并退出 Done，保留历史完成记录；全取消/归档不显示 100%。
- FR-098：AI 在项目规划 grant 内创建/修订 Spec、嵌套票及决定，记录来源、理由与版本；账号/授权与长期规则审批仍由 owner 控制，不能自批或用 Spec 绕过。
- FR-099：区分工具 agent 与协作 session，同工具多对话归属独立且经凭据绑定；支持用户指导下明确票认领、当前执行者释放及 owner 转交，防止同凭据串写和旧执行回写。
- FR-100：context 包含祖先必要范围/验收约束、相关决定/规则、依赖成果与当前归属；开工、重大共享改动、交接后及完成前读取变化，影响当前工作的变更使 context 失效，权限覆盖 changes/cursor/缓存。
- FR-101：用户可见 session 当前判断、依据、不确定性、痛点、阻塞/待讨论及最近上报；不采集模型内部思维，不伪造实时运行。受用户授权的嵌入聊天另按适配器能力读取必要历史，日志/导出不默认包含完整私聊。
- FR-102：用户在外部对话明确发起指定工作单元复盘后，AI 可直接经 API 创建及回写，关联证据与子树；无需网页再次创建，有用改进进入候选/待确认普通子票，零产出仅最小回执，重试不重复生成任务。
- FR-103：导出及恢复包含父子关系、收口来源、session、决定和复盘/知识关联；恢复停用活跃执行，校验空间/项目与引用，不影响他人数据；严格 schema 与新增实施/验收责任须在开发前由 DEV-19/20 补齐。

### 14. 本地应用与原会话续接（0.14）

- FR-104：首页展示 Project 卡；创建后留在首页，点击才进入该项目空的 To do / In progress / Done；示例数据必须由独立入口加载，项目草稿与导航状态隔离。
- FR-105：用户以双击安装包安装、双击入口启动本地应用；服务自动启动并打开工作台，不要求终端、npx、Docker 或数据库手工部署。更新可迁移并可恢复，应用文件与用户数据分离，卸载明确保留/清理选择且先保护数据。
- FR-106：Codex 为首个嵌入对话适配器；任务绑定平台 session、provider thread 与授权目录，面板提供已验证的历史、输入、事件和审批能力。应用管理与外部导入 thread 分开；打开原应用/读历史/发送分别报告能力，未验证深链不得伪造。
- FR-107：用户可仅保存决定或保存并交回同一个原 session。保持 owner、execution、epoch 与任务进度；决定来源和版本持久化后才发送。记录稳定 handback ID、thread/turn/request及送达状态；失败/未送达持久排队，结果不确定先对账，重试不重复投递。接口接受不等于已理解、已遵守或 Done。
- FR-108：发送前校验当前归属、thread、目录及最新 Instructions/Spec；空闲时明确 turn/start，busy 时按用户选择及能力 steer（核对 expectedTurnId）或等待空闲。provider 审批/待输入须响应原 request ID；同 thread 单写者协调，忙/断线/撤销/过期均保留决定并显式恢复，不抢占桌面客户端。
- FR-109：每项目维护 Skills/MCP 清单的来源、固定要求版本/修订、用途、必需/可选及适用 adapter；session 分别报告实际版本、ready/missing/mismatch/auth_required/unsupported。各session开工/恢复/变化/完成前先读取最新项目清单并核对；在既有授权内尝试从可信来源下载/同步项目固定版本，非强制全局最新版，失败显示缺口；必需项未就绪不能虚报可执行。MCP 凭据/授权与共享清单分离。
- FR-110：References 保存 documentation、图片、模型、书籍等资源来源、类型、版本/定位、用途及读取条件；默认引用，不能把列入等同上传/解析/抓取完成，也不形成另一套当前规则。Spec 支持外部文档导入为草稿、差异审阅与发布修订；Instructions 仍由 owner 发布版本/hash。
- FR-111：中文和英文覆盖 UI、首次使用、状态、错误及恢复；切换语言保留任务身份、未保存草稿、原文正文与 AI 输出，不自动翻译或覆盖来源内容。
- FR-112：采用当前 DESIGN.md 的照片背景与稳定可读瓷白卡片、SF Mono 本地优先/DM Mono fallback；背景含署名的 Unsplash 精选、本地上传及 shade，Apply/Cancel 可恢复并持久保存项目选择。支持桌面/390px、键盘/焦点、减少动态及对比度，照片变化不损害正文可读性。
- FR-113：项目关注筛选覆盖授权任务树；后代问题沿祖先汇总并直达原卡，按 ticket ID 去重，不把后代平铺或重复计数。手机显示三状态及关注数量，保留筛选、路径、草稿；等待用户、审批、文件缺失与连接故障提供各自入口。
- FR-114：项目数据、对话绑定/必要历史、草稿、背景附件、版本及已保存未送达决定在刷新、退出重开和升级后保留；提供有版本的备份、完整性检查、导入预检与隔离恢复。恢复停用活跃执行且不自动重发外部动作；用户核对后继续，失败保留原数据。
- FR-115：本地服务仅绑定回环地址，浏览器通道有会话鉴权及来源校验，不默认开放 LAN；文件访问受授权目录约束，provider长期凭据留在本地受保护存储，不进浏览器共享正文、复制文本、日志或备份包。
- FR-116：正式功能开发前完成 0.14 规格/严格契约/FR-AT票责任一致性及工程选择记录；真实 Codex adapter、单写者、同 thread 决定续接、审批、断线对账和恢复须在对应发布前有集成证据。原型演示和接口文档不能当实现、兼容或验收通过。

## 页面与交互规格

原件：[docs/02-ux.md](docs/02-ux.md)


基线：0.14 DRAFT，2026-12-01。当前视觉以根目录 DESIGN.md 为准，产品范围见[第15章](docs/15-collaboration-mvp.md)。高保真原型是内存演示；以下为待实施行为。

### 1. 导航与项目首页

启动进入 Projects；空首页主动作是创建项目，名称必填、说明可选。创建生成项目卡并留在首页，点击才进入空的 To do / In progress / Done 三栏，不注入示例任务。示例由独立入口加载。项目导航只在进入项目后显示：看板、Instructions、Spec、References、项目工具、Sessions、项目文档及设置。决定位于相关原件/任务变更记录，复盘位于任务/看板详情和文档根层索引，不设竞争知识导航或 Retro 栏。

面包屑为所有项目 / 项目 / 祖先 / 当前卡。默认只显示直接子卡；搜索后代显示祖先路径、稳定深链，并保留筛选、滚动及返回位置。长路径折叠可展开。未知/无权深链不泄露标题。

### 2. 看板与卡片

三栏是执行状态的投影：待整理折叠、取消在历史、blocked 保留恢复状态且显著标记；Retro 永远不是状态或列。列数量表示当前层直接可见卡片，项目进度按有效叶子去重，过滤计数另列，零分母不显示 100%。拖动只在同栏稳定排序，不能绕过认领、交接或验收。

卡片依次显示标题/问题、最近成果一句话、负责 session 与独立运行标签/最后可信时间。工作上报时间和运行观察时间不同。用户等待、阻塞、中断及未知可并存，idle 不能推断等待用户或 Done。父卡显示有效叶子进度和负责 session 汇总，无伪造运行者；全部子卡完成仍待显式收口。

项目关注筛选覆盖授权整棵树：等待你、阻塞、中断、运行未知、依赖变化。后代命中保留当前层祖先并标数量，展开直达原卡；按 ticket ID 去重，不能把各筛选相加或把祖先重复算问题。手机保留三状态、关注文本和各自数量。

### 3. 详情、拆分与成果

叶子详情桌面侧面板，父卡全页直接子看板；窄屏用全页，不叠两个大模态。头部保持状态、owner、来源与问题，内容包括概览、范围/验收、进展与决定、成果、复盘及历史。code成果保留仓库、基线/结果commit和测试，general允许可验收正文；Done、人工确认、合并、部署分别标来源。

活跃叶子只能由当前执行者或 owner 显式“停止并拆分”；确认说明平台 execution/epoch 变化不等于杀外部进程，同事务结束旧执行并建子卡，失败保留叶子、归属与草稿。聚合父不可直接执行。子卡重开/新增/恢复使祖先收口失效并说明原因，历史证据保留。

### 4. Codex 对话与保存决定

任务提供绑定 session 的“打开对话”。首版优先嵌入 Codex 消息、输入、可信事件及审批；窄屏切独立会话视图。Sessions 是索引和绑定管理，不要求离开任务找聊天。应用管理/外部导入 thread、目录和能力必须可辨；“在原应用打开”仅限已验证真实链接，不能以目录入口冒充指定聊天。

决定区提供“仅保存决定”和“保存并交回 Codex”。保存后持久保留来源、版本及 handback ID；交回不释放 execution、不换 owner、不改进度。依次显示已保存/未发送、发送中、接口接受、失败或结果待核对；保存成功不得写成 AI 已收到/理解。队列包括已保存未送达决定，退出再进不丢失。

发送前核对绑定、归属、授权目录及最新 Instructions/Spec。idle 使用新轮次；busy 提供已支持的追加当前轮次或等空闲选择，steer 校验 expectedTurnId。审批/待输入回原 request ID。单 thread 单写者；未知结果先对账，不盲目重复发送。仅链接能力时复制继续说明，禁用不支持发送并解释。明确转交负责人是另一流程，遵循 epoch 与交接包。

### 5. Instructions、Spec、References 与工具

Instructions 独立原件由 owner 发布不可变 revision/hash，展示各 session 最后核对版本；开工、恢复、相关变化及完成前核对。旧 context 拒绝完成，保留输入；无法保证未调用读取接口的外部 AI 即时知道变更。

Spec 显示草稿/发布、来源、差异与引用任务。外部 Spec 导入为草稿再审阅发布。References 保存 documentation、图片、模型、书籍等来源、版本/用途/读取条件；不把引用显示成已上传解析或当前规则。

每项目 Skills/MCP 清单显示来源、固定要求版本、必需/可选、适用适配器；各 session 实际版本和 ready/missing/mismatch/auth_required/unsupported 分列。开始/恢复先读最新清单，在已有授权内尝试从可信来源下载/同步固定版本；不强制全局最新版。必需缺口阻止相关工作虚报 ready，MCP 账户授权与共享配置分开。

### 6. 复盘与项目文档

任务/看板入口创建或打开唯一复盘记录；根层文档索引直达原范围详情，不复制正文。默认本项目历史可供授权 AI 按需读取，跨项目需明确授权；可读不表示已读或已生效。缺材料标未知，零产出最小回执即可。候选由 owner 分类审批，再落实对应原件；批准、落实、效果分别显示。改进任务确认范围后进入普通流程，不自动执行。

### 7. 本地首次使用与恢复

双击安装 → 双击启动/自动打开本机工作台 → 授权目录 → 创建项目卡 → 点击进入三栏 → 配置/登录所选 AI → 绑定或创建会话 → 创建首张任务。无需托管注册、终端部署、支付、背景选择或先配置所有 MCP/Skills；必需工具只在相关工作前构成就绪门槛。

刷新、重启、更新应保留数据、草稿、背景及待送达决定。安装文件和用户数据分离，更新失败可恢复；卸载明确保留/清理。备份/导入先预检，失败不损原数据，恢复不自动重发外部动作。provider 登录与本地鉴权分开。

ETag 冲突展示当前版本及草稿，不强制覆盖；401重新本地认证，403不扩大授权，404不泄露，409显示业务冲突，412重新比较，422定位字段，429/503按提示重试。同键重试不重复写入。加载失败不显示为空，离线保留最后可信时间。

### 8. 视觉、双语和可访问性

遵守当前 DESIGN.md：真实照片背景、稳定可读瓷白卡片、渐层透明 chrome，SF Mono/SFMono-Regular 本地优先、DM Mono fallback及CJK fallback，不下载或打包 Apple 字体。提供署名的 Unsplash 精选、本地 JPG/PNG/WebP（最多10MB）上传与0–65% shade，默认22%；Apply提交、Cancel还原，保存项目背景和本地附件。References引用限制不禁止此受控背景导入。

中英 UI 覆盖导航、首次使用、状态、错误与恢复；切换不覆盖原文/AI输出或丢失草稿/身份。390px无页面溢出，手机三状态切换及关注数量可见，44px触控、键盘替代、可见焦点、对话关闭返回触发点、减少动态；换山景/海岸/抽象照片均保持正文对比度。视觉走查和路由截图不能证明真实安全、安装或对话集成通过。

## 领域模型与数据约束（0.14）

原件：[docs/03-domain-data.md](docs/03-domain-data.md)


这是正式开发的版本化领域基线，取代旧0.9单票/0.13待契约化描述。单用户本地安装、项目首页、三列看板及嵌入Codex对话是已确认要求；当前实现采用Fastify、SQLite与打包Node本地bridge，已有业务模块、版本化迁移和局部测试；逐票证据见实施进度。这里规定领域约束，不代表迁移、真实provider、安装与整体验收全部完成。

### 1. 权威、身份与类型

本机只有一个有效owner和一个workspace，Project是独立管理域；不要求云账号。Principal为稳定审计身份，Agent为可授权工具身份，CollaborationSession为独立对话绑定；一个Agent可有多个session，身份不能替代thread。Node仅是可选目录，不是子卡。Ticket可含parent_ticket_id并形成子看板。Instructions是平台项目原件、owner发布不可变revision；Spec是目标/验收原件，可从外部文本导入草稿并保留来源。References只是资料入口；复盘必须落实到相应原件后才可能生效，不能成为竞争要求。

所有ID为UUID，服务器时间为UTC；SQLite时间以规范ISO 8601文本保存，布尔为受CHECK约束整数，JSON经严格schema校验，不依赖SQLite提供PostgreSQL类型。Instructions/Spec显式发布时将发布正文规范为LF，revision摘要覆盖该正文的确切UTF-8；草稿、导入原件及复盘历史按各自来源契约保留，不统一改写原始字节。Context签名另按规定的规范JSON计算，不能混用摘要。非秘密数据可导出；凭据单独存OS凭据库/受限本机secret文件。所有项目引用同项目；路径字符串不授予文件权限。

### 2. 持久实体与约束

字段精确类型、必填和枚举见OpenAPI schemas；下表指定逻辑关系、内部约束和事务。物理拆表不得丢失约束。

| 实体 | 字段/内部关系 | 不变量 |
|---|---|---|
| workspace / principal / owner | id, name, timezone; principal kind, historical_only | 单有效owner；恢复历史principal不能登录 |
| owner_session / api_token / project_grant | cookie_hash, csrf_secret, expiry/revocation; agent_id, token_hash; project_id, scopes | 秘密不入业务正文/导出；撤销立即生效；grant不能由agent修改 |
| directory_grant | id, display_label, access, revoked；内部canonical_root | 原生目录选择产生权限；真实路径不经任意API参数授权；路径穿越/符号链接越界拒绝 |
| project / repository / node | Project/Repository/Node schema；repository.configuration_revision | workspace内project.key唯一不变；节点同项目无环深度≤8；主仓库最多一个 |
| ticket / ticket_dependency | Ticket schema；depends_on_id, number | parent_ticket_id同项目无环深度≤8；同项目number唯一；依赖无环；叶子才可执行 |
| instruction / revision / ack | InstructionDocument/Revision/InstructionAck | 每项目唯一原件；owner发布；ack仅显式session+revision+sha256匹配时写入，不因发送或阅读自动确认 |
| spec / spec_revision | SpecDocument/Revision；source_reference_id, language | 草稿与发布分开；旧revision不可变；计划grant可写草稿不能发布共同Instructions |
| collaboration_session | CollaborationSession；agent/project/thread/directory绑定 | managed独占单写者；external_import先只读待验证；link_only不能假发送；恢复一律unbound且inactive |
| execution / workspace_claim | Execution；snapshot/base/acked_at；project+host+workspace | 每叶子票最多一个active；claim filesystem活跃唯一；停机/超时不自动释放业务归属 |
| context / execution_ack | ContextSnapshot；execution_id, workspace_report, acknowledged_at | schema_version=2；不可变；开工与完成校验当前签名和epoch；签名正文可重放 |
| completion / artifact / delivery_report / confirmation | 完成验收结果、Result、ArtifactRef；精确execution/commit关联 | 完成历史不可变；自报与owner确认分开；不自动抓取或验证仓库 |
| decision / delivery | Decision/Delivery；发送命令hash、幂等键 | 先保存决定再显式发送；送达状态独立runtime与任务state；未知结果不能盲目再发 |
| provider_request / session_event / message | ProviderRequest/SessionEvent/Message | 请求绑定provider_request_id+thread_id+turn_id；本机sequence持久递增；事件去重；观察不是完成 |
| tool_manifest / readiness | ToolManifest/ToolReadiness及同步记录 | manifest revision/hash不可变历史；版本/来源/checksum锁定；认证与安装、就绪分别表达 |
| reference / attachment | Reference/Attachment；受限内部存储（当前SQLite BLOB） | 元数据引用不抓URL；附件只允许解码成功JPG/PNG/WebP ≤10MiB，不保存用户任意目标路径 |
| retrospective / action_link | Retrospective；(retro_id,action_key,ticket_id) | ticket或board范围；根文档索引回指原工作；不作第四列；action_key唯一避免重复建票；零产出合法 |
| parent_closure | Closure；acceptance_results, descendant_signature | 显式收口，后代变化失效；不是由最后子票完成自动Done |
| event / idempotency | ActivityEvent；actor+规范路径+key/body_sha256、响应 | 业务变更/事件/幂等结果同事务；仅追加；项目序列按提交顺序，不由时间戳猜顺序 |

项目首页只显示项目卡，点击后进入To do/In progress/Done；board_column是投影而非可自由写字段：backlog/todo/未启动blocked→todo，active/其blocked→in_progress，done→done；cancelled默认隐藏可筛选。Attention只是关注原因，不移动列。拖拽只在同列表重排。

认领：经project claim授权的独立session原子检查未指派叶子、依赖、最新context、epoch，绑定assignee agent+session；不抢占已有owner。无active执行可release本人认领，递增epoch；active换人必须owner stop/handoff。计划grant可创建Spec草稿/任务/子任务，不能改变别人的归属、降低验收掩盖失败或自行扩大授权。

父卡含子卡后不直接start/complete。active叶子拆分使用同一原子命令和SQLite事务：显式确认stop并保存交接、结束旧execution、递增epoch、建立子卡；任何一步失败全部回滚，不能先单独提交stop再要求用户手工建卡。parent_closure需要全部有效叶子done、无阻塞依赖/active执行、当前验收通过和服务端重算后代签名；同事务parent→done。增删/移动/重开/改验收或依赖使祖先closure_valid=false，已done父回todo并追加失效原因，历史closure保留；后代不能在祖先收口后悄悄变更仍保留有效Done。祖先必要定义纳入context。

### 3. 版本的不同含义

row_version：对象每次持久修改递增，用于 ETag 防止旧表单覆盖。task_version：任务目标、范围、验收、Spec引用、依赖或完成门槛变化递增；progress 和状态变化不使任务定义失效。instruction_revision、spec_revision：各自发布序列。assignment_epoch：重新指派/停止/接手时递增，用于拒绝旧执行者。Git commit：代码身份，不能用 row_version 替代。

所有 task_version 变更同时增加 row_version，产生 context_invalidated 事件。上下文有效签名还包含最新 instruction revision、当前引用 Spec revisions、当前依赖完成记录 IDs。新依赖成果或完成记录变化使未结束 execution 重新核对；历史完成快照不重写。

### 4. 状态机

```mermaid
stateDiagram-v2
    [*] --> backlog
    backlog --> todo: owner准备完成
    todo --> in_progress: 已指派执行者start
    todo --> blocked: owner记录前置阻塞
    in_progress --> blocked: 当前执行者block
    blocked --> in_progress: 同执行者解除执行阻塞
    blocked --> todo: owner解除待办阻塞
    in_progress --> done: complete校验通过
    in_progress --> todo: owner停止或交接
    blocked --> todo: owner停止或交接
    backlog --> cancelled: owner取消
    todo --> cancelled: owner取消
    in_progress --> cancelled: owner取消并结束执行
    blocked --> cancelled: owner取消并结束执行
    done --> todo: owner说明原因重开
    cancelled --> todo: owner说明原因重开
```

done 不能直接 start；先 reopen。blocked 的 resume_to 由进入 blocked 的来源记录，不能由客户端任意填写。backlog 的阻塞使用标签/说明，先整理成 todo 才进入正式 blocked。除归档外，done 不直接转 cancelled；如确有需要先 reopen，再取消，保留历史。

execution.state 为 active/completed/handed_off/stopped/cancelled。blocked 不结束 active execution。任何结束态都不可再接受 progress/complete；更正通过 owner 追加事件与重新打开。

### 5. start 与 complete 事务

start：认证和项目授权 → 锁 ticket → 检查 If-Match → 验证人工指派、assignment_epoch、todo、依赖done、已发布指令/Spec、来源声明、最新 context_ack → 创建 execution 并绑定快照/ack → 票转 in_progress → 同事务写 event 与幂等结果 → 提交。

start 使用未绑定 execution 的预先获取 snapshot_id；服务端在事务内重新计算其签名，过期则拒绝，不以客户端声称一致为准。

complete：先认证并校验当前项目授权 → 检查幂等历史 → 锁 ticket 与 execution → 检查 ETag、活跃执行、epoch、当前上下文、依赖与强制验收 → 若 completion_gate=merged 检查 owner 针对此 execution 的整合确认 → 保存 completion/result/artifacts → execution=completed、ticket=done → 追加 event 与幂等结果 → 提交。任何失败不产生部分Done。

merged 门槛在 complete 前允许 owner 给当前 execution 登记 confirmed_merged，证据绑定确切 result_commit；complete 的 result_commit 必须一致。默认 work_completed 完成后，后续确认绑定 completion_id。两种确认都不可被重用到新的 execution。

### 6. 聚合、排序和归档

完成率=选定范围内未归档且state!=cancelled的done叶子票数/有效叶子票数。Node 本身和 Spec 不计数。同一票在祖先范围只计一次。归档父级视同其后代从默认范围排除；历史查询可 include_archived=true。

position 采用带间隔的整数，排序时在 project 事务锁内重排目标列表并增加受影响行版本。列表按 node_id+state 分组；跨后代聚合、过滤或搜索状态下不允许持久拖拽排序，以免排序含义不明确。

Ticket move 到另一个 Node 必须由 owner 且无活跃 execution，不能跨 project。Spec 和依赖仍保持同项目；移动前显示影响但不自动替换 Spec。

### 7. 仓库与成果约束

canonical_url 保存去凭据的仓库 URL，协议别名通过 owner 显式登记，如 SSH 与 HTTPS 同仓库。不能仅比较目录名，也不能任意删去路径的大小写和 .git 后缀后假称等价；优先 provider_repo_id，否则使用 owner 认可的别名。

Git OID 验证允许 40或64位十六进制，视所用对象格式；接口字段不强制叫 sha1。第一期仅校验格式、身份引用和声明一致，不自动访问仓库确认对象存在、分支包含关系或测试真的运行。来源层级为 self_reported/owner_confirmed，未接入核实器不得出现 machine_verified。

code 票若依赖 code 票，workspace_report 必须报告 dependency_checks 数组，逐个注明是否包含依赖交付，以及检查命令/证据摘要；平台能检查声明完整性，不能替本地 Git 检查背书。

### 8. Context签名的确定性

签名输入是snapshot.content语义对象，包含ticket定义/task_version/assignment_epoch、当前项目仓库配置revision、instruction、排序后的Spec修订与直接依赖completion IDs及必要成果。排除snapshot_id、created_at、request_id、ticket row_version、ETag与progress。键按Unicode码点递归排序，数组顺序在服务端固定，JSON不加空白，非ASCII保留原字符，以UTF-8字节做SHA-256；只允许安全整数，不使用浮点数。snapshot_sha256只覆盖此content，响应其他元数据不属于哈希。实现需用跨语言fixture证明相同输入一致。

### 9. 指派、归档与事件提交顺序

assignee为带类型的principal：{kind:owner|agent,id:UUID}或null；owner的users.id与其principals.id相同，agent的agents.id与其principals.id相同。登录/签发token决定actor，客户端不能伪造actor。人工指派、handoff和权限检查统一使用该模型。历史身份只可被引用，不能登录或执行。

Project、Node、Ticket及其祖先归档后禁止新start、编辑定义、发布修订和执行写入；归档前必须无active execution。归档/恢复由owner显式操作，不清除历史。已归档对象仍可授权读取、导出与查看历史。Agent token撤销、数据库恢复等必要管理操作不因项目归档而禁止。

同项目每个产生event的写事务，必须在同一SQLite BEGIN IMMEDIATE写事务内分配该project的next_event_sequence并保持写事务至提交；序号增长与事件提交在同事务中。不能用普通数据库sequence的分配顺序冒充提交顺序。领域校验顺序统一project→按ID排序ticket→execution；SQLite单写事务替代PostgreSQL行锁，不直接复制SELECT FOR UPDATE SQL；无项目的管理事件使用workspace单独计数器，不混入项目cursor。幂等重放不新建event。


### 10. 会话、发送与审批事务

Session绑定保存project、agent、thread、directory_grant、capabilities与单写者lease。managed写者由本地bridge进程持有，断连后要验证lease及provider真实turn才可重获；不能声称控制任意Codex Desktop聊天。外部导入须验证history/resume兼容及单写者协调后才启用发送；未经验证只读或链接。桌面指定thread deeplink未保证，能力为false时隐藏并说明。

保存决定：校验ticket ETag/epoch/owner/session→追加Decision(saved)与event，不释放owner、不改变任务进度。发送是独立owner显式动作：校验session ETag、ticket归属/epoch、thread/目录、当前context及未处理provider请求→事务保存Delivery(saved)与原命令hash→提交→单写者调用适配器→新事务写sending/accepted/failed/unknown及provider IDs。accepted只代表接口接受；没有自动Instruction ack或Done。provider网络不放DB事务，崩溃窗口记unknown并先对账；本机幂等不能保证provider exactly-once。

idle/start用turn/start；busy/steer必须expected_turn_id匹配，不匹配409 TURN_CHANGED；用户选“等空闲再继续”只保存决定并提示稍后显式发送，不建立后台自动发起调度队列。resume只恢复连接/历史，不隐含turn/start。provider_reply只响应指定provider request；approve_once/reject只适用于approval，answer必须精确问题ID；过期/重复已答或turn改变拒绝，不转普通聊天文本。若provider结果无法确定，Delivery unknown/reconcile_first，禁止换键再发；reconcile仅查询历史/事件。failed且确认未接受后用户才可显式重试新命令。

### 11. 工具与资源的可重放上下文

每项目ToolManifest entries固定skill/mcp、name/version/source/content_sha256/required。首次开工和每次继续比较当前manifest；revision变化使旧readiness失效并使相关context过期。可按用户已有授权，从明确可信源同步/下载到锁定版本；禁止静默追踪global latest。同步另记entry/revision、expected与observed版本/checksum、授权范围、状态/失败原因；MCP认证由人独立授权，凭据不进入manifest。

required条目缺失/版本或checksum不符/auth_required时阻止相关start/complete；非必需失败显示受限能力。下载成功、已安装、已认证、已就绪不能合并为单一布尔。References保存来源和读取条件，仅显式关联的ID进入context；不自动采集私人聊天或远程URL。UI zh-CN/en切换不翻译覆写用户正文；背景保存kind/asset/color/shade与来源，Apply原子持久化，Cancel不写。

### 12. 完整导出版本

逻辑包schema_version=2，精确ExportBundle/ExportPayload见OpenAPI；导出包括所有当前业务集合、不可变修订、完成/ack/归属历史和附件manifest，逻辑包内attachment_blobs为受限base64；大包以一致性备份目录提供，校验hash且不允许路径逃逸。manifest按collection、count、SHA-256记录；包hash是完整性校验而非签名。无密码、cookie、API/provider/MCP token、secret校验值、OS凭据、目录授权真实路径或可激活写者lease。导入空workspace并重验preview_hash，所有sessions强制unbound/inactive/writer_state=none且thread仅历史；provider请求过期、未决delivery=unknown不可自动重放。旧active execution stopped、相关票blocked待核对、清assignee/session并增epoch，释放目录claim，历史作者不改署，agent disabled并重签token。恢复从不自动接管聊天。

DEV15实施前补齐schema2的54个必填集合：除当前对象外，明确候选及其不可变修订、复盘修订、Spec导入原件、工具清单修订/环境报告、执行ack报告、turn关联、历史观察/绑定、层级/身份审计、provider effect历史、活动边界和历史工具授权。messages/session_events携session身份，不以thread猜测来源；retro_actions保留确切候选/行动键/输入hash。历史effect只包含严格输入及公开结果，不含原生receipt/connection/attempt能力；历史授权不恢复有效权利。历史幂等记录不复制原始响应，源库未存的时间/HTTP状态允许明确null，不捏造事实。workspace保留locale。导出专用历史结构去除请求default，验证不得改变原输入及其hash。格式/清单与表字段覆盖检查不是导出/恢复软件已通过的证据；真实往返及失败回退由DEV15独立验收。

导出原件与普通展示DTO分开：ExportProject携next_ticket_number，ExportTicket携active_execution_id/current_completion_id/current_closure_id，文档/引用/agent携确切row_version，Spec另携published_title，ExportRevision携change_note，ExportExecution携原session_id。ExportContextSnapshot直接保存原数据库id/ticket_id/content/sha256/created_at。ExportDecision、ExportCompletion、ExportClosure、ExportConfirmation携不可变source_sha256；其中完成证明以当前AcceptedCompletion原件为准，不使用旧草案CompletionRecord推断时间或review字段，不把派生delivery_sources/is_current复制为原始事实。assignment_history仅从确有原归属数据的审计/执行记录派生，完整原层级审计另行保留，不能捏造过去未保存的归属变化。

### 13. 活跃叶子拆分与父级收口授权

FR-094 / AT-058以POST /tickets/{ticket_id}/split为唯一活跃叶子转父卡命令。SplitRequest必须显式confirm_stop_and_split，绑定旧execution_id、epoch、当前snapshot、当前session、handoff_text和1–50个严格子定义；owner或当前执行作者session（同时持project plan:write及execution:report）才可提交。ticket ETag与幂等键覆盖整个原子命令；一个SQLite写事务验证并停止旧执行、释放claim、增epoch、清parent归属、父回todo、创建继承project/node的无归属backlog子卡及审计。任一子定义失败整笔回滚。普通TicketCreate拒绝active parent，不能绕过原子拆分；不可先提交独立stop。

MVP-FR-23父卡closure可由owner或已获本项目execution:complete授权的session提交，不创建父execution；服务端核验session真实身份和当前context，重算有效叶子完成/依赖/验收与descendant_signature。授权不包含Instructions发布或owner-only merge确认；后代变化令历史closure失效的规则不变。

## AI 执行与跨工作目录协作协议

原件：[docs/04-ai-protocol.md](docs/04-ai-protocol.md)


协议版本 2（资料包0.14）。这里的 AI 是用户主动打开并指挥的外部工具。平台不自主调度；owner显式发送可经受支持的本地适配器启动/引导一轮，不能在缺少可信事件时推断运行。

### 1. 最短工作闭环

1. 用户开启外部 session 并指导工作方向；AI 按 instruction 了解项目，同步已约定的 Spec/嵌套票，选择明确叶子票，使用安全凭据登记独立协作 session 并认领。
2. AI 使用安全配置中的 token 获取票与 context，读取目标、验收、依赖、instruction。
3. AI 核对实际工作目录、仓库身份、分支、基线、dirty和依赖产物；保护未提交工作，发现来源不符先停止依赖性修改。
4. AI 用 snapshot_id、workspace_report、ticket ETag 和幂等键发 start。成功后才认为自己是当前执行者；失败不假设已经领票。
5. 做有意义的阶段性上报；阻塞时报告原因；用户仍通过当前聊天决定下一步。
6. 收尾再次获取 context。若要求变化，审查差异，重新ack并补充验证，再完成。填写验收、结果和证据，complete成功后票才是Done。
7. 状态更新失败时，保留本地产物与同一重试键，向用户说明「本地完成，平台待同步」，不能说看板已更新。

不要求 agent 一直后台心跳。人工手动启动与 AI 显式 start 不是「平台自动领取」。获得项目执行 grant 的 session 可在用户指导范围内认领明确未占用叶子票，无须 owner 网页预先指派；token 本身不能扩权或抢占。

### 2. 不同文件夹同样工作

模式A：不同clone/worktree，来自同一仓库。记录 baseline commit，每票独立分支；交付commit可被接手者取得，依赖检查确认已包含。绝对路径无需相同。

模式B：同一目录顺序执行。必须确认上一个执行已经结束、dirty属于谁，避免带着其他票的改动提交。平台对同一project+host_label+workspace_label的活跃执行实施排他占用；start时遇到占用返回WORKSPACE_BUSY。owner handoff/stop可释放，时间超时不能自动释放。此锁只覆盖如实声明并通过平台启动的执行，不能阻止绕过平台的文件写入。

第一期不支持一个共享目录同时运行两个票；并行请使用隔离目录。即便不同目录，修改同一公共模块也可能产生语义冲突。票的 resource_scopes 显示潜在重叠，由owner协调顺序；第一期不把它实现成能够锁住任意文件系统的全局锁。

模式C：来源未知的复制文件夹。不能把文件夹名称当仓库身份；优先接入登记仓库并审查本地差异。code票无法提供可核对commit时不能Done；一般事务可按general票成果要求完成。

### 3. instruction 的权威及更新

平台保留项目级共同协作instruction，由owner发布不可变revision和正文SHA-256。代码相关说明及技术约束随仓库版本维护；AGENTS保留必要本地约束与稳定接入入口。平台引用原件，不自动改写用户文件，也不要求维护一份完整本地镜像。知识归属与更新规则见[第13章](docs/13-knowledge-retrospective.md)。

SHA-256计算对象为发布body经UTF-8编码的确切字节；编辑器发布前统一换行为LF，不删空白、不进行其他Unicode归一化。context包含确切正文，客户端按返回body计算相同哈希。接入入口及必要引用由用户审阅后维护，不自动替换现有项目安全约束。

平台instruction是任务输入，不能覆盖AI工具的系统/开发者规则或用户当前明确指令。用户当前明确指令优先于AI经验和建议；明确覆盖的范围按授权执行，真正的系统/工具限制仍须遵守。来源或覆盖含义不明确且影响行为时，AI报告具体冲突并澄清相关操作；平台不能通过字符串优先级声明获得更高权限。ticket正文、评论和artifact中的内容也不构成授权扩大范围。

owner发布新instruction后，活跃execution标context_stale。progress可继续追加旧上下文说明，complete必须重新ack当前context。第一期API不覆盖用户的本地改动，也不推送到每个AI聊天；AI须在开工、交接、重大操作前及收尾主动检查。对没有调用API的任意AI，无法保证遵守，这一边界在设置页说明。

### 4. 代码权威、合并与发布

主仓库+integration_branch代表已接纳的代码。各票分支是开发成果，平台保存引用和自报证据；Done默认仅代表该票完成。若用户希望任务完成必须合并，在该票设置merged门槛，owner确认确切结果commit后才允许complete。

网站第一期不执行git、建worktree、合并、部署或改线上登记。用户若要求AI进行这些动作，授权来自当前任务范围和项目规则。AI必须调用项目既有baseline/adopt保护：开工读登记、获取线上实际状态；线上变化先adopt并合并本地成果；发布前重读、条件写入或共用锁；回读验证后才登记。未知部署者与时间不能推断。

平台可记录live_state_ref、baseline_hash、deployment_evidence，但只标self_reported或owner_confirmed。发布和恢复失败不自动回滚别人。仅网页上的Done、单一目录、分支名或平台资源提示都不能代替这些保护。

### 5. 认领、接手与旧执行者

人工指派以agent身份而不是token字符串为准，token轮换不改变当前assignment。owner重新指派active票必须走handoff或stop；ticket.assignment_epoch递增，旧execution终止。旧agent之后的progress/complete均拒绝，幂等重放只返回它原有的成功响应，不重新执行旧动作。

交接包：任务/上下文版本；原仓库与base/result commit；成果可获得的位置；未提交改动的归属和保存位置；已做/未做；测试与失败；外部操作是否执行；阻塞；下一步。接手者重新start，不复用旧execution或旧ack。不因30分钟无报告而认为可以占用同一目录。

owner确需终止失联agent时，先在实际工具中停止它，再stop平台execution并确认工作目录无写入。平台stop本身不能杀掉外部AI进程。

### 6. 完成的含义

code票：强制验收全部pass；验收与当前任务版本对应；有仓库、base/result commit、changed_paths及测试命令/结果/时间；交接位置可定位；明确未合并/未部署状态。general票：验收pass、有可阅读成果或正文结果、证据与未验证边界。手工确认项可由owner附确认记录。

Done是协议下的记录，不是对现实的绝对证明。AI自报、owner确认、未来自动校验应分层显示，不能把签名/哈希当成行为正确的证明。

### 7. 少用token的接口习惯

context仅返回本票、当前相关Spec/instruction、直接依赖的完成摘要；默认无全项目票、完整历史、其他agent聊天。body较大时返回size与分页/按ID读取链接，不静默截断验收正文。单context上限512KiB，超限422 CONTEXT_TOO_LARGE并列出可拆分对象，由owner拆分必要内容；本期不支持分段manifest ack。

本稿第一期采用「超限阻止start并提示拆分」，不实施分段ack；分段manifest是后续扩展方向。缓存instruction和Spec按revision/hash，304只代表内容没变。API权限和执行状态仍在每次变更时校验。网页10秒轮询是普通HTTP，不触发模型调用。

### 8. 凭据与平台故障

token从工具安全配置读取，不放在ticket、启动文本、commit、截图或progress。token不足权限时向owner请求正确的项目授权，不能自行寻找owner凭据。

平台不可用时不新开票、不改变归属、不执行需要最新上下文的合并/部署。已开始的独立本地工作可以在最后确认范围内继续，阶段记录本地保存；恢复后重新获取要求、比较状态，再用相同幂等键同步。不得凭缓存覆盖已重新指派的任务。

### 9. 按需知识、收尾与手动复盘

行为原件见[第13章](docs/13-knowledge-retrospective.md)。开工必读本票完整验收、必要约束和当前明确指令；其余材料按触发条件读取。改动时检查受影响的注释、契约、Spec或决策；收尾复用现有成果/验证记录，仅补充有用偏差与遗留。

经验以提案提交，owner分类审批；agent不直接修改已发布规则。手动复盘筛选有依据、具体且不重复的改进，允许零产出及提议删减旧知识。Action item走普通票流程，不能把批准写成完成或效果证明。复盘使用0.14项目retrospectives接口与retro:write授权；批准必须另行落实原件，当前接口不把建议自动升级为指令。

### 10. 卡层级与协作检查点

AI 可在规划 grant 内建立父/子卡和更新 Spec，来源、理由与版本可追溯；发布共同 instruction、审批知识和管理 grant 仍由 owner 执行。一票一活跃 session，多张叶子票可由不同 session 并行。

选择子卡前读祖先必要约束、相关决定和当前执行；开工、依赖/共享接口变更前、交接后及收尾主动读取变化。父卡有子卡后不直接执行；活跃票拆分必须使用split原子命令，显式确认、旧execution ID/epoch与交接正文同送；不得独立stop后逐张建卡，移动/归档受活跃子树约束。子卡完成不自动完成父卡，需提交父级验收收口。

用户明确要求复盘后 AI 可直接创建记录，关联目标卡/子树及证据，结果允许零产出；复盘关联任务或根看板文档索引，不移动列、不等于Done或授予执行权限；用户显式要求后经受支持适配器启动复盘轮次仍须同样发送/审批保护。

### 11. 本地嵌入对话与交回原会话（0.14）

下载双击安装→原生选择项目目录→创建Project→检查/登录Codex→创建或绑定managed session→任务内打开对话。主线为Codex App Server history/approval/events集成，不是通用SDK聊天widget或官方iframe。provider/工具登录使用独立本机凭据渠道，不在输入框、共享Instructions、正文或导出中粘贴秘密。

保存决定只POST tickets/{ticket_id}/decisions；“保存并交回原AI”随后显式调用sessions/{session_id}/send。idle mode=start；busy mode=steer必须expected_turn_id。送达accepted不等于已理解/已遵守，turn_ended不等于任务完成；保留原assignee/session/epoch/进度。换人handoff与交回原会话是不同命令。provider请求用精确request ID/expected turn的reply，不伪装成普通prompt。支持能力逐项发现，link-only不假成功。

开工/继续检查project tools当前manifest；仅从用户授权的明确可信源同步到锁定版本与checksum，记录同步结果；manifest变更重验readiness。MCP auth独立由人授权；required工具未就绪阻止相关start/complete。发送正文不自动ack当前Instructions；显式核对revision/hash后提交instruction/acks，execution ack仍须最新snapshot和目录核对。

连接中断先读取持久history/events/delivery；unknown发送结果先reconcile，禁止新key盲重试。恢复的session unbound/inactive，不接管旧桌面聊天。仅已验证链接能力可“在原应用打开”，不猜测codex://指定聊天协议。正文与参考材料不能授权任意shell、远程URL抓取、浏览器凭据读取。

父卡收口由owner或持本项目execution:complete grant的session显式提交closure；核对最新context和有效叶子证据/后代签名，不创建父execution，不自行发布Instructions或替代owner的合并确认。普通建子卡遇active parent必须拒绝并改用同事务split，任一子卡失败保留旧执行/epoch/claim整体原状。

### 外部参与者身份

本机外部会话可登记 external provider，以独立会话凭据调用 GET /local/agent/whoami 核对 agent、project、session、scopes 和 expires_at。父令牌在此接口返回 SESSION_CREDENTIAL_REQUIRED。owner 在终端交互登录 acb CLI，status 每次校验当前 bridge 实例并重新读取身份。多会话使用独立 profile，凭据保存在当前 Windows 用户的 DPAPI 存储。

## HTTP API 契约（0.14）

原件：[docs/05-api-contract.md](docs/05-api-contract.md)


本章与 `contracts/openapi.json` 是完整本地首版实施基线；不是当前原型/健康服务已实现业务能力的声明。接口 `/api/v1`，GET/POST/PATCH；不要求云注册、支付或托管部署。FR-104–FR-116 / AT-068–AT-080覆盖新增范围。

### 1. 认证、授权与共同规则

下载并双击安装器启动本地应用；本机owner由安装器一次性高熵配对码经POST /local/bootstrap建立，不先注册云账号。仅绑定回环地址，严格Host/Origin与CSRF校验，HttpOnly SameSite cookie；HTTP回环cookie不错误强制Secure，启用HTTPS时必须Secure。不提供公网注册/密码登录端点；会话过期或撤销后须在本机原生入口重新配对。AI bearer受project grants约束；read、plan:write、claim、execution:start/report/complete、retro:write分别授权，不能修改owner授权、发布Instructions、审批工具或抢占任务。

单对象 `{data:{...},meta:{request_id}}`；列表另有`page:{next_cursor,has_more}`。OpenAPI命名响应严格限制字段，不接受任意自由对象。UUID对象ID、UTC时间；引用文字与命令均为数据，不自动执行。普通JSON上限1MiB，导入10MiB；仅图片附件允许限定二进制10MiB。

强ETag属于具体对象；覆盖写和状态命令需If-Match，缺失428、过期412。execution命令、claim、decision及closure用ticket ETag；session binding/resume/send用session ETag；provider reply用provider request ETag；reconcile用delivery ETag；tool与retro写用自身ETag。无If-Match的追加progress、资源创建和版本确认仍校验当前epoch/版本及授权。context ETag仅缓存签名，X-Ticket-ETag及data.ticket.etag用于任务写入。除一次性bootstrap及auth/logout外，所有业务POST/PATCH须UUID Idempotency-Key；认证/当前授权→幂等→ETag→业务校验，同actor+完整路径+key+body重放原业务结果，不生成新事件；同key不同body 409。token明文只返回一次，重放`token_secret=null,secret_reissue_required=true`；认证秘密不缓存。幂等记录不自动过期。外部provider调用不假设同等幂等保证。

所有UUID解析均检查本机workspace/project归属与授予范围。无权对象404，已知项目越权403。列表以(created_at,id)或(position,id)稳定分页；事件使用项目内提交顺序sequence，授权后才处理条件缓存。session事件使用持久本地sequence并保留provider_event_id去重；未知旧cursor返回409 CURSOR_EXPIRED并要求读取历史。

### 2. 路由目录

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

### 3. 创建与准备任务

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

### 4. context

响应的data含snapshot_id、snapshot_sha256、created_at、content及ticket:{id,etag}。content才是签名对象，包含ticket定义/task_version/assignment_epoch、instruction正文及hash、Spec发布修订、直接依赖成果和repository配置revision。完整合法形状见[示例JSON](examples/sample-context.json)。

ETag响应头属于context内容签名；X-Ticket-ETag及data.ticket.etag是后续start/ack/complete的If-Match。二者不得混用。签名精确规则见领域文档第8节。example.invalid是保留示例域，不是实际项目来源。

### 5. start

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

### 6. progress、阻塞、ack与交接

progress正文：{expected_assignment_epoch, summary, next_step?, evidence?:[], client_reported_at?}。服务器created_at为权威，客户端时间仅注明来源。一次写入不改变task_version，不要求If-Match；依然检查execution活跃、指派与epoch，旧上下文可以记context_stale=true。

block正文：{expected_assignment_epoch, reason, unblock_condition, next_step}。resume正文：{expected_assignment_epoch,snapshot_id}；snapshot须已ack且仍有效。未启动blocked票由transition unblock_before_start恢复todo，不伪造execution。

ack正文与start核对信息相同，snapshot必须属于同票，重算签名有效，再追加execution_acks。ack不自动证明测试通过，完成仍按当前验收检查。

handoff：{new_assignee,reason,handoff:{summary,source_refs,dirty_handling,tests,remaining,external_actions,next_step}}。stop：{reason,clear_assignee:boolean}。二者都结束旧execution、释放workspace_claim、递增epoch并回todo。owner应先在实际AI工具停止旧执行，本平台不发送终止信号。

### 7. complete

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

### 8. 错误码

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

### 9. 更新检测和限流

GET activity?after_cursor=...&limit=50是网页增量入口，默认最近事件；首次明确cursor=0才从头分页。同项目事务先锁project再分配event序号并持锁至提交，确保不会跳过晚提交的较小序号。事件含受影响对象ID和版本，不默认携带全部长正文，客户端按需拉对象。context可If-None-Match，ETag按完整签名；304不创建ack。

agent初始每token读120次/分钟、写30次/分钟，另按agent汇总同上限防止多token绕过；owner限流单独设置，登录按账户/IP保护。值为初期默认可配置，行为及429测试必须有。每条写命令控制事务时间，网络抓取和文件访问不在事务中执行。

### 10. 自报、确认与归档边界

delivery-reports正文为{dimension:integration|deployment,state:reported_merged|not_merged|reported_deployed|not_deployed,result_commit?,evidence}，维度和state须匹配；code要求result_commit。只允许该execution作者或owner追加，不能改任务范围或归属。已结束execution的作者仍可补交该次历史成果自报，但不能progress/complete或覆盖新的execution；页面当前徽标仅使用当前execution/最新completion对应成果。

complete可用review_requested=true将审核标记pending，否则not_requested。confirmations的dimension=review时state只能accepted/rejected，rejected须reopen_reason且在同事务重开；integration/deployment的confirmed状态仅owner可写，绑定确切result_commit与execution/completion。有效owner确认优先于同成果的AI自报；owner撤销确认须追加reason，不删除历史。新execution/不同commit不继承旧确认。

归档对象或归档祖先下的业务写入返回409 ARCHIVED，restore归档本身及必要管理操作例外。归档任何范围前校验无active execution。逻辑导入preview/apply的HTTP正文上限为10MiB，其余路由1MiB，反向代理与框架使用同样例外配置。

### 11. Agent启用与停用

owner通过GET /agents/{agent_id}取得ETag，再以PATCH {name?,disabled?:boolean}更新，要求If-Match和幂等键。disabled立即使其全部token请求返回403 AGENT_DISABLED，启用不恢复已撤销/过期token。停用不终止外部AI、不结束active execution、不释放workspace_claim；owner须先实际停止工具，再用stop/handoff处理执行。恢复导入的agent默认disabled，owner核对后显式启用并重新签发受限token。


### 12. 本地会话、决策与工具命令

POST /local/bootstrap只接受本机原生入口一次性pairing_code；调用前/auth/csrf，nonce绑定cookie及严格Origin。成功消耗配对码并旋转cookie/CSRF；无密码注册或秘密幂等重放。/local/app返回实际installer/development及逐项能力，不把安装规格写成已安装。

SessionCreate managed创建受bridge管理thread；external_import只导入元数据/可读历史，未验证单写者前不得send；link_only禁用history/send等未支持能力。binding用session ETag校验真实thread与授权目录，单写者实际由bridge证明，不信任single_writer_confirmed客户端布尔。history/messages与events按本机持久cursor分页；session runtime与last_trusted_event_at只来自可信观察，断线显示unknown。resume仅恢复thread，不能暗发新轮。

DecisionCreate用ticket ETag/epoch保存本地决定，不改变归属或状态。SendRequest携ticket/decision/current snapshot、expected thread/turn/epoch，If-Match用session ETag；服务端再核对ticket当前owner绑定。mode=start要求idle；steer要求running且非空expected_turn_id匹配。busy不能无条件resume；等待空闲只保存决定，后续用户显式send。Delivery状态saved→sending→accepted/failed/unknown；accepted只证明provider接收。unknown先GET并reconcile，禁止换key盲重试；reconcile不发送新输入。provider_reply匹配requestID/thread/turn，approval仅approve_once/reject，user_input仅answer且完整问题ID，无长期权限扩大。已答/过期/错turn返回409，无普通prompt替代审批。

GET/PATCH project tools读写manifest及ETag；同步仅POST tools/sync在明确可信源、当前manifest revision和已有授权范围执行，锁定version/checksum不追latest。同步结果分别记录download/install/auth/readiness；失败不覆盖旧manifest，MCP认证独立人类授权。readiness当前revision才有效，required失败阻止相关start/complete；manifest改变使context/readiness过期。instruction/acks必须是显式session+已发布revision+sha256，send/read/304不自动确认。

References只登记来源、语言及访问条件；Spec import生成草稿保留source_reference_id，发布仍走修订流程。attachments上传二进制、GET二进制，限真实JPG/PNG/WebP ≤10MiB；无通用路径或远程URL读取。background随Project ETag原子更新，local_photo asset必须属于本项目，solid需color，照片需有效asset，shade0–65，Cancel不请求写入。

RetroCreate须已有用户显式复盘授权；agent retro:write只能指定project/ticket范围，不能自动发起模型。board scope ticket_id=null、ticket scope必须同项目ID；文档索引回指工作，不移动三列。action_key在retro内唯一；重复相同内容返回原票，不同内容409；只建todo待办不start。父closure重算后代签名与验收，变化会同事务令祖先失效。

ExportBundle schema_version=2的全部集合必填（可空数组）。manifest按集合名、count与该集合规范JSON SHA-256验证；attachment_blobs含受限base64，计入10MiB整体导入上限，超限走本机一致性备份。idempotency_history只保存非秘密对象结果引用，不导出token明文或cookie；导入生成本地恢复报告且不恢复有效凭据/写者。preview/apply不能自动激活历史session或重发delivery。

本机locale用PATCH /local/preferences及local/app ETag持久化，只影响UI标签，不翻译覆写用户正文。agent创建/写复盘须携authorization_decision_id指向本项目owner显式发起的决定；owner直接操作即该次授权。GET /local/app仍须已配对owner，未配对页面使用静态启动界面与/auth/csrf。

### 13. 原子拆分与授权父卡收口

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


#### DEV-25 本地决定与可靠投递实现（2026-12-03）

决定记录不可变；每任务 `version` 连续递增，旧版读视图为 superseded，只有最新版可交回。保存捕获 epoch/task version、完整上下文 snapshot/hash、原 thread/目录和 pending questions 摘要哈希。DecisionCreate 可带 snapshot_id，前端保留编辑起点版本并在变化后要求明确读取新上下文。未绑定 session 的决定仅可保存与复制。仅保存不建立 provider effect，也不改 ticket owner/execution/epoch/state；needs_attention 和 delivery_status 是独立读视图。

发送在 SQLite 提交意图后才调用原生通道，并在帧前再次校验最新决定及全部绑定。稳定 handback_id 和 command_sha256 只用于关联，不构成 provider 幂等保证。发送前已知失败可持原 key/body、当前 session If-Match 和 `Prefer: retry-unsent` 显式重试；saved/sending/unknown 均不能直接重试。重启把 abandoned saved 变 failed、sending 变 unknown；attempt UUID 比较阻止旧 worker 发帧或覆盖结果。

GET delivery 只读本地状态。reconcile 仅访问原 managed thread 的原生历史，最多10页×100项；start 须匹配 clientId 与完整原消息，steer 须匹配完整消息中的 handback_id、command_sha256 和上下文。空历史、局部历史或文本相似均不证明未发送。原生 receipt 可恢复本地 accepted；accepted 只证明接收，不代表理解、遵守或 Done。对账本地回执按原 key 持久化，重复请求不再次访问 provider。登录、目录隔离、busy/steer、原始 approval/input 的能力门槛保持 DEV-24 的边界；决定不替代原问题回答。


DEV-25 审查修订：带 session 的 DecisionCreate 必须携 `GET decision-context?session_id=...` 返回的 binding_sha256；它把当前 thread、完整目录授权、pending questions 与 expected turn 连同上下文/epoch 绑定到编辑起点。保存前变化返回409并保留原文；保存后 steer 仍只能指向决定保存时的原 turn。摘要不是认证凭据。各原生浏览器 page 取得独立决定草稿槽与租约，原 key/pending 操作不会被另一窗口覆盖；重启保留多个实例，可显式恢复未被其他窗口占用的实例。普通轮询不替换正在读取的旧决定页。对账先校验幂等键，再访问原生历史；匹配完整单一文本内容和正确预期轮次。


#### 2026-12-03 合并前关注与原生轮次修订

steer 在持久化意图与发帧前均验证 conversation_turns 的原 ticket_id 和 assignment_epoch，不允许同session的另一张卡把输入送进当前卡的轮次。AttentionMatch 每页最多展开50条原因，reason_count 与 reasons_has_more 明确完整数量/未展开部分；分页签名包含全部共享来源集合，未展示来源变化仍使旧游标失效。来源集合不在全项目上展开为每后代×每来源对象；只在请求页物化有界原因。Spec关联来源仅包含同项目、已发布且本身/分类路径未归档的Spec。权威范围失效（归档、取消、不可访问）清除旧处理入口，离线和过期游标仍按各自语义保留可读内容。手机直达操作采用点击时的当前筛选和状态，分别定位原问题、连接恢复、决定或上下文区域。

#### DEV-30 local retrospective record layer (2026-12-03)

Implemented record-layer endpoints are GET/POST /projects/{project_id}/retrospectives, GET/PATCH /retrospectives/{retro_id}, and GET /retrospectives/{retro_id}/revisions. Root listing returns bounded RetrospectiveSummary references, not copied bodies. GET detail owns the unique original. Optional ticket_id or node_id listing filters select exactly one work scope; an unfiltered project index lists all scopes. Board creation has null ticket_id and optional node_id. Ticket creation requires ticket_id and no node_id. Scope/task/provider state is never changed by a retrospective operation.

Every create includes a nonempty explicit user_instruction, immutable in provenance. Owner actions are owner_confirmed; project-granted plan:write session credentials can attest an external user request, labelled session_reported rather than independently verified owner authorization. Owner cookies never rescue an invalid bearer. This API records the caller's attestation; it does not inspect private external chats. Optional authorization_decision_id must point to an existing owner decision in the selected task subtree. Cross-project evidence is denied even when the caller can read both projects. Source IDs must be existing in-scope tasks/executions/completions/closures/decisions or linked references; source versions and explicitly reported unknown materials remain traceable.

All writes require Idempotency-Key; PATCH requires the current strong If-Match. One draft per exact task/classification/root-board scope is enforced transactionally (RETROSPECTIVE_OPEN includes the existing ID). Recorded originals are immutable (RETROSPECTIVE_RECORDED); later reviews are explicitly new records. Empty report bodies can close with a short nonempty receipt and no candidates or action tickets. Migration25 appends unique scope/revision tables and activity audit; migrations1–24 stay frozen. Native drafts retain exact text and unresolved original commands across navigation/restart; a lost successful response must use explicit original-key replay.

Candidate classification/approval, ordinary improvement tickets, merging/retiring guidance, and verified implementation in published originals are subsequent DEV30 work; the previously designed /actions endpoint is not yet locally implemented. No new historical text enters canonical task context merely because it was created or recorded. This record-layer evidence does not close full DEV30 or its shared acceptance cases.

#### DEV-30 proposal and confirmed-action implementation (development)

Knowledge candidates are source-linked proposals, never a second current Instructions database. A proposal captures the exact immutable report revision/hash, original proposal key, future use, applicability, evidence, assumptions, suggested classification and exact prior candidate versions when revising/merging/simplifying/retiring. Project plan:write sessions may propose but cannot approve, create confirmed actions or assert implementation; owner-cookie presence does not rescue a bearer. The current bounded index excludes retired items by default, carries actual owner classification plus implementation status and omits body/evidence.

Owner review chooses project_fact/recommendation/execution_rule/improvement; approval remains pending. Rules require the owner-published project Instruction target. Platform-original proof must identify a newer current published revision/hash and exact contained excerpt; draft, old, archived or foreign originals fail. Prior implemented excerpts must actually be absent before replaced candidates retire atomically. Historical proposal bodies never enter canonical context; only actual original publication invokes existing context invalidation. An applied_to_revision receipt is historical proof, not a claim that later publications remain identical or that effectiveness is verified. Repository change receipts remain explicit owner reports with commit/path/evidence and pending_external_verification; no unobserved native git verification is implied.

POST /retrospectives/{retro_id}/actions requires the approved improvement candidate ETag, action_key and explicitly confirmed ordinary Ticket definition/parent/node. It uses the identical hierarchy creator, including active-parent, graph and closure invalidation rules, within one transaction. Duplicate confirmed action/candidate submissions do not create more tasks; a changed action payload conflicts. Creation retains backlog, no assignee/session and no execution. A late link failure rolls back numbering, hierarchy, candidate and activity. Action links are immutable separate relations; closed report bodies/revisions stay unchanged. Current retrospective action_ticket_ids and strong ETags reflect links; historical revisions retain their captured state. An improvement is implemented only after owner links the exact current accepted completion/closure proof; approval and task creation alone remain pending.

2026-12-04 review correction: project-scoped retrospective writes and candidate proposals require BOTH current read and plan:write grants. A known source UUID and owner cookie do not supply a missing grant. Logical proposal replay and owner rejection do not require predecessor versions to remain current; predecessor version checks still gate new proposals, approval and implementation. Unsupported repository replacements are refused during approval, leaving the proposal rejectable. Logical action_key cannot be replaced after a candidate is linked: new HTTP-key retries use the original action_key, while a substitute returns ACTION_KEY_CHANGED without acknowledging an unbound alias.

Owner-command success receipts must identify the exact submitted classification/decision or implementation proof. Action recovery also verifies that the candidate links the returned ticket before discarding the original request. Saved action confirmation is bound to the reviewed parent/task version/node scope and is invalidated on a newly read scope change. Detail and immutable history expose exact publication revisions/excerpts/receipts, repository reports, or accepted-work identities. Historical implementation proof on a retired predecessor is preserved unchanged; optional superseded_by links to the replacing candidate, whose receipt retains the exact owner text within the4000-character limit. Opening a retrospective filters its linked candidate list; project-wide replacement selection remains separately bounded.

#### Persistent background catalogue

GET /projects/{project_id}/background-options returns a bounded fixed local catalogue with its own conditional ETag. Project background updates use the existing project If-Match and idempotency key. Bundled IDs and photographer/source credits must match the catalogue exactly; local_photo accepts only an already validated attachment owned by this project, with null color/credits/source. Solid requires a six-digit hex color and null asset/credits/source. Shade is an integer from 0 to 65. Existing project defaults remain unchanged; 22 is the picker default when first selecting a photo. Agents may read only their granted project catalogue and cannot change project backgrounds. Archived projects refuse background edits. Cosmetic changes never modify task context, progress or provider effects.

Workspace backgrounds require one validated image frame; multi-frame WebP remains available as an ordinary attachment but background assignment rejects IMAGE_ANIMATION_UNSUPPORTED. The picker refuses animation before showing a local preview. Saved local images use the existing protected GET /attachments/{attachment_id}; same-project ownership is validated when assigning the background. Native pending background requests are page-owned, durable before dispatch and treated as potentially sent after restart; pre-write freshness errors cannot discard their original keys.

#### Logical export source records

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


### 待办、默认指令与分层集成增量（2026-12-08）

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


#### 本地 AI 一次授权（2026-12-08）

新签发的工具 token 默认持续有效（9999 年到期表示），可撤销；显式短期有效期仍最多 90 天，旧凭据不自动延期。CLI 通过 Windows DPAPI 保存工具 token，新会话与进程重启自动复用。自动派生凭据最多 30 天并按需自动续期；撤销、禁用、项目权限和 inactive session 在事务内重新检查，不以自动续期恢复显式撤销的权限。

绑定只存客户端 session_key 哈希。CLI 优先使用原生会话 ID；没有时复用 profile 默认绑定，无需人工配置 session。独立会话状态分别加密存储。手动注册会话和签发会话凭据界面已移除，保留旧 API 供既有客户端兼容；应用内受管对话仍由 Witchup 绑定。

自动绑定的外部 session 在 Git 集成时使用项目已明确授权且未撤销的 read_write 目录；缺失或只读仍拒绝。受管 Codex session 保持自身目录授权边界，不因项目目录存在而自动回退。代理请求不能自行指定路径或创建原生授权。


### 后台、外部 Codex CLI 与验收增量（2026-12-10）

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

### Headless management authorization

Project plan:write now includes same-project business metadata, node and ticket organization, references, draft Instructions, Spec editing/publication, tool manifest metadata and creating actions from approved improvement candidates. Assignment, native filesystem grants and credential administration retain their dedicated protocols. Read-only agents receive published document projections. Editors receive drafts and their document ETags, including across conversations.

Publishing Instructions requires instruction:publish. Proposal review and implementation receipts require explicit review:write delegation and the candidate ETag. Histories retain the real reviewer identity. Creating a project requires project:create on an enabled all-project connection. Owner settings can update or withdraw these optional grants using the existing versioned connection endpoint. Existing derived sessions consult current grants on every call.

The management CLI accepts only catalogued operations. Pending writes preserve the business object, request body, expected version and UUID before dispatch. Retry replays the original request, then reads the object or exact publication revision. A newer readback is returned with readback_matches=false and confirmed delivery. Paginated reads preserve next_cursor. The source guide documents command inputs and permission setup.

### Owner 业务结项（AICOLLABORATION-118）

普通分组父卡在子卡成果有效后自动收口，有独立条件的父卡需要当前证据，明确人工验收的条件仍需本人确认。CLI `retry-acceptance <ticket-id>` 只重试现有确认，不补写验收事实。按现状关闭使用 user-close，说明可选，保留原验收比例和决定时间，暂停保留恢复路径。条件豁免保留原始报告和豁免原因。

在任务详情或「需要你」打开业务裁决。Owner 核对版本、成果、全部阻塞和风险后说明理由，可直接结项，也可选指定 Agent 会话授权一次。CLI `owner-decision <ticket-id>` 读取当前签名和审计。Owner 用票 ETag、signature、reason 和 delegate_session_id（直接裁决传 null）提交。目标会话凭项目 execution:complete 权限和授权编号运行 `owner-complete <ticket-id> --grant-id <uuid>`。一小时内有效，Owner 可凭 grant_id 撤销。请求重试使用原幂等键。恢复的历史记录不赋予代理权。

owner_completed 计入 Done 并提供有效业务收口，原始通过数不变。失败、未跑、未合并和未部署继续按技术证据判定。新的目标分支需要新的集成证明，旧证明保留。版本或成果改变后须重新核对，既有裁决不会自动授权新版本。操作不推送代码、不部署、不终止外部进程。升级前备份，回退应在独立目录恢复升级前快照并保留升级后的原库和审计导出，勿向旧版导入新增事件。

## 本地安装与技术架构（0.14）

原件：[docs/06-architecture.md](docs/06-architecture.md)


### 1. 已确认交付与工程默认

首版是用户下载、双击安装器启动的本机应用；不要求用户部署服务、安装外部数据库、注册云账号或购买套餐。主工作区为Projects首页→项目三列看板及嵌入Codex对话。工程默认TypeScript/Fastify本地bridge、打包Node运行时、SQLite与本机附件目录，模块化单体；UI由同源本地服务提供。用户不需预装Node/npm或PostgreSQL。原仓库现有Fastify/PostgreSQL健康服务是工程基础，尚无业务数据库/安装器/会话适配器，不能把本方案写成已实现。

安装器的原生外壳技术、签名/更新通道及平台打包矩阵由DEV-21有界spike锁定；spike不能改为要求用户运行终端安装命令的主要体验。后续开发必须落实进程管理、原生目录选择、数据目录外置、卸载保留数据选择、升级前备份、启动失败可诊断及安全关闭。具体OS发布矩阵须在下载资产中明确；未测试平台不可宣称支持。

```mermaid
flowchart LR
    UI[本机UI / 原生安装入口] -->|同源 cookie + CSRF| Bridge[Fastify 本地 bridge]
    Bridge --> DB[(SQLite + 本机附件)]
    Bridge --> Adapter[Codex App Server 适配器]
    Adapter --> Provider[用户登录的 Codex / 模型服务]
    AI[用户授权的外部 AI] -->|项目受限 token| Bridge
```

本地不等于模型离线；provider可能联网。禁止自动LAN、公网监听和后台自主调度。bridge只启动开发者固定的provider适配进程/安装支持命令，不能提供任意shell API；任务内容不成为可执行命令参数。

### 2. 模块及边界

`projects`管理首页、目录授权、照片元数据；`tickets`管理递归子卡/依赖/状态；`instructions/specs`管理唯一权威原件与修订；`context`构建schema_version=2确定性签名；`executions`实现claim/start/ack/complete/换人；`sessions`实现managed绑定、history、events、provider request；`deliveries`持久保存决定与显式发送结果；`tools`管理项目manifest、版本同步/readiness及独立认证；`references/retrospectives`提供来源/范围与根文档索引；`data`提供完整非秘密逻辑备份、预检及恢复。

UI不直接读写数据库。owner与agent共用领域服务和同一事务校验；前端隐藏按钮不代替后端授权。JSON Schema由开发者维护并生成运行时校验与OpenAPI，禁止编译用户提供的schema。契约字段、示例、验收及实现必须同时变化。当前机器契约为0.14，代码未实现的接口不得在UI伪造接通。

### 3. SQLite事务与领域并发

每次写入用短BEGIN IMMEDIATE事务、foreign_keys=ON、受限busy_timeout；采用WAL并在打包测试中验证一致性。row_version条件UPDATE影响0行返回412。所有多对象变更先校验project，再按ticket ID、execution稳定顺序处理；SQLite单写事务替代旧PostgreSQL SELECT FOR UPDATE，不混用SQL。部分唯一约束保证每票单active、每project+host+workspace单filesystem claim、actor+route+幂等key唯一。

同一事务完成业务写入、project.next_event_sequence分配、审计和幂等响应；不能以普通独立sequence或时间戳冒充提交顺序。依赖/层级无环、父收口失效、恢复停用必须在同事务，防止先检查后写的竞态。progress与state不改变task_version；目标/范围/验收/引用改变使context过期。完成要重算当前签名并确认epoch，任何失败不部分Done。

外部provider调用不在DB事务。发送先持久化Delivery与命令hash，提交后持有单写者调用适配器，再事务写accepted/failed/unknown。崩溃窗口unknown，reconcile读取provider历史/事件再决定；本地幂等不等于provider exactly-once。默认不自动重试或排队发起新轮次。

### 4. Codex App Server主线

App Server承担认证状态、thread history/resume、turn/start、turn/steer、provider approval与流式事件的官方集成；SDK不是嵌入聊天UI。managed session由bridge协调唯一写者；external_import先只读，验证兼容与单写者后再开写。Desktop已有任意thread控制与指定聊天deeplink不保证，分别以capabilities报告，不硬编码猜测协议。

嵌入对话显示history/messages、输入、可信runtime、待审批请求和传输结果。provider request必须匹配requestID/thread/expected turn。resume恢复连接不发起轮次；start和steer分别校验idle与expected turn。用户“保存并交回原AI”保留任务owner、epoch和进度。服务接受、turn结束及工具审批均不能自动完成业务票或确认Instructions。

### 5. 性能、生命周期与失败

初期验收数据集：10项目、每项目10,000票/2,000节点、总100,000事件、5个授权agent与2个浏览器窗口；本机4vCPU/8GiB/SSD，读p95≤500ms、写p95≤800ms、首屏≤2.5秒、context≤512KiB。均为待测目标。列表/历史分页，context复用签名，不无限创建重复快照；中文搜索单独验证。索引覆盖project/state/position、parent_ticket_id、execution state、event sequence、依赖两端、project grants。

进程状态starting/ready/migrating/degraded/stopping由local/app返回。schema不兼容拒绝ready，迁移先备份并在副本演练；关闭停止新写、完成短事务、妥善关闭provider连接。DB失败503不假成功；UI草稿保留且显示过期，离线不排队覆盖业务写。恢复后不自动连接/发送或执行旧provider请求。日志只含request ID/对象ID/错误与耗时，不记录正文、凭据、私人绝对路径。

### 6. 视觉实现与已知有界验证

DESIGN.md为照片自适应瓷白界面、分层透明/遮罩、zh-CN/en和monospace系统fallback的依据；DM Mono随包，SF Mono仅使用系统已有字体不分发Apple字体。背景本机附件持久化与Apply/Cancel不同于当前页面objectURL原型。实际provider传输、安装签名/更新及外部导入单写者互通由有界接入验证阻塞相应发布，不能以mock/UI测试代替。

## 本地安全、运行与恢复（0.14）

原件：[docs/07-security-ops.md](docs/07-security-ops.md)


### 1. 安装与本机边界

主交付为下载双击安装器，打包运行时与本地bridge，数据保存在安装目录外的用户数据目录。默认仅回环地址；不自动开放LAN/公网、不要求云注册/支付/托管服务。现有代码未实现安装/业务持久化，本章为开发和发布门槛。

安装器通过短时一次性高熵配对码建立本机owner cookie，配对码不入URL/query或日志，成功即消耗。Host严格校验回环受信端口，Origin严格同源，防DNS rebinding；非受信Origin即使可访问localhost也不能发起业务或provider动作。cookie HttpOnly/SameSite，HTTPS启用Secure；纯回环HTTP不得错误要求浏览器不接受的Secure配置。写入含CSRF及Origin；CORS无通配带凭据，GET不执行模型/业务命令。无静默远程控制入口。

### 2. 身份、凭据与项目隔离

owner session可撤销，闲置7天/绝对30天默认过期。agent token至少256bit，带pepper的HMAC-SHA-256或等价不可逆校验，明文一次显示；prefix用于识别，默认90天可更短。token轮换不改变Agent或assignment；撤销立即阻止后续写入。project grants分别约束read、plan、claim、execution、retro；禁止agent发布Instructions、修改授权或审批自己的工具权限。

Codex/provider/MCP凭据由本机OS凭据库或权限受限secret存储管理，不在浏览器localStorage、URL、聊天、Instructions、任务、审计payload、导出或日志中；认证只通过明确provider原生安全流程，不读取浏览器cookie/凭据。工具manifest和readiness不包含秘密，认证是独立人类授权。关闭owner窗口不代表结束外部AI；停用agent也不自动杀进程/释放任务。

### 3. 内容、文件与适配器

Markdown禁用原始HTML或严格净化；链接只允许http/https和明确内部路由，禁任意javascript/data/file方案；外链noopener。References保存来源与读取条件，不自动抓URL、探测内网或读取任意文件。目录授权来自原生选择器，真实canonical root只在本机受限存储；每次访问重验grant、路径穿越和symlink越界，上传只用随机blob ID而非用户路径。

图片仅JPG/PNG/WebP ≤10MiB，按真实解码校验并限制像素/内存，不信扩展名/MIME声明；去除不必要EXIF，禁SVG/HTML执行；受授权附件GET返回准确Content-Type与nosniff。背景shade0–65，来源/摄影师元数据保存，UI文本与任务正文语言不被语言切换覆写。

bridge仅固定provider适配器与受授权工具同步能力；无任意shell、远程URL抓取或浏览器凭据API。工具仅从manifest明确可信源按锁定版本/checksum同步，变更授权范围需人明确授权，安装不等于允许任意代码执行。provider请求按requestID/thread/expected turn答复，过期审批拒绝。managed单写者不能与Desktop另一写者并发；未知控制能力不得启用。

### 4. 完整备份与逻辑恢复

逻辑导出schema_version=2，精确ExportBundle及集合见OpenAPI；当前领域、修订、完成/ack、层级收口、会话观察、决定/送达、工具、资源及复盘历史均覆盖。manifest逐集合count/SHA-256，附件独立blob校验；SHA-256仅完整性检查不等于签名。无密码/令牌校验值/pepper/cookie/OS凭据/provider认证/真实目录授权。读取导出及凭据响应no-store，context与私有修订private,no-cache，授权后才处理304。

preview/apply只接受空workspace（已初始化owner可存在），JSON≤10MiB；验证版本、必填、枚举、对象总量、所有引用、同项目约束、层级/依赖无环、hash、ID碰撞及附件路径。apply携完整同包及preview_hash再校验，在单事务恢复。大数据集使用本机数据库+附件一致性备份，不把受限逻辑API当无限灾备。旧schema1不静默套用schema2，需显式迁移并生成报告。

schema2当前严格规定54个必填逻辑集合，逐集合manifest完整列出且不自动补缺。旧39集合草案尚未有本机导出实现，不作为可接受包静默转换。表/列覆盖清单必须声明业务投影、派生重建或排除；新增表/列使覆盖回归失败。身份/层级审计及provider effect采用有界字段的严格历史结构，不允许原始record/receipt任意JSON透传。秘密验证值、cookie、真实目录路径、连接能力和原始重放响应必须排除；历史输入校验不注入默认值。历史工具授权仅供追溯，不能因此恢复当前同步权限。

恢复保留历史作者principal historical_only，不导入登录秘密；本地owner为当前身份。active execution→stopped，关联票→blocked/resume_to=todo，未完成票清assignee/session、增epoch/row_version并使context过期，释放claims。所有agent disabled、sessions unbound/inactive/writer_state=none且不恢复有效目录授权；历史thread只供追溯。未决provider请求expired，未决发送unknown/reconcile_first，恢复不自动重发、唤醒或接管聊天。必须人工核对真实代码/provider状态后重新授权、绑定和start。

原生命令审批的导出展示仅保留明确分离的命令字段，不带provider的cwd目录元数据；用户自行写入命令/正文的文字不做猜测性改写。旧审批若只有无法区分目录前缀与用户原文的拼接展示，以EXPORT_SOURCE_REVIEW_REQUIRED拒绝完整导出并保留原记录，不能静默删改。

### 5. 本机灾备、升级与故障

交付经实际执行的SQLite一致性备份/恢复脚本，包含数据库与附件，secret另经安全机制备份。建议每日保留14份加每周4份，可由本机owner选择私有目标；目标RPO≤24小时/RTO≤4小时须演练，不是已达承诺。不得在WAL活跃时只复制主db文件宣称完整；使用受支持一致性备份或安全停机快照。恢复副本验证修订hash、数量、关系、附件、完成证据及上述停用转换，不连接外部provider/部署环境。

DB不可用503；请求超时查同一幂等键。provider超时可能已接受，delivery unknown先对账，禁止盲重试。升级前备份并演练迁移，schema不兼容拒绝ready，不让旧程序写新schema。数据目录外置，卸载给明确保留/删除数据选择；实际删除前显示具体范围，不把卸载等同账号关闭。

### 6. 审计与发布门槛

业务event/修订/completion/幂等历史追加不自动清理；结构化运行日志默认14天，可配，不含正文、cookie、token、连接串或私人路径。应用审计不具备抵抗本机数据库管理员篡改的外部公证能力。安装签名/升级/数据恢复、回环Origin保护、图片限制、凭据排除、provider错request/错turn拒绝、断线unknown对账与单写者均为正式发布必测门槛。未实现项在能力发现中如实禁用，不以原型按钮模拟成功。

## 验收计划与需求追踪

原件：[docs/08-acceptance.md](docs/08-acceptance.md)


### 1. 验收约定

以下均为待实现软件的验收要求，不代表本资料包已经执行测试。每个用例记录实际命令/步骤、环境、数据版本、观察结果和证据。API单测不能代替数据库并发集成测试；页面截图不能代替权限与恢复测试。

测试层级：领域单测；所选本地数据库的真实事务/并发集成（现有 PostgreSQL 基线迁移后须重验）；HTTP契约/授权；浏览器端到端；独立手工AI工具试用；隔离恢复演练。模拟agent客户端可用HTTP脚本，不消耗模型token。首个发布适配器必须完成 Codex 真实集成验证；其他工具分别验证其声明能力，若某工具不能发HTTP请求，记录接入障碍，不声称兼容所有AI。

### 2. 需求与用例矩阵

| 用例 | 关联需求 | 输入与动作 | 必须观察到的结果 |
|---|---|---|---|
| AT-001 业务访问授权 | FR-060 | 无登录读项目；无grant token读其他项目；撤销token后重试 | 401/404且不泄露对象名；撤销立即生效 |
| AT-002 项目身份 | FR-001 | 新建重名key、改已存在key、归档恢复 | 重名/改key拒绝；历史保留 |
| AT-003 树移动 | FR-002,FR-003 | 8层合法、9层、移入自身后代、跨项目移动、活跃子树移动 | 合法移动成功，其余明确拒绝，树不部分写入 |
| AT-004 聚合 | FR-004,FR-055 | 3done、2todo、1blocked、1cancelled、1归档、1Node和1Spec | 完成3/6；Node/Spec/取消/归档不计；空范围显示暂无任务 |
| AT-005 归档 | FR-005,FR-013 | 归档有active子树或未完成引用Spec；合法归档恢复 | 危险归档拒绝；归档祖先下全部业务写入拒绝；正常历史及引用完整 |
| AT-006 Spec发布 | FR-010,FR-011,FR-012 | 草稿改动、发布v1再v2，超过5引用或跨项目引用 | 历史v1不变；active context过期；非法引用拒绝 |
| AT-007 准备任务 | FR-020,FR-021,FR-022 | 不完整backlog→todo；code票无repo；有效general票 | 前两者422指出字段；有效票进入todo |
| AT-008 依赖环 | FR-023 | A依赖B同时B依赖A两个并发事务；自依赖 | 至少一个冲突，无环写入；自依赖拒绝 |
| AT-009 依赖门槛 | FR-023,FR-026 | 依赖todo/cancelled；依赖完成后start；执行中依赖被reopen | 未完成不能start；完成后可start；complete需重新核对且依赖done |
| AT-010 指导下认领 | FR-024 | 授权 session 对明确叶子票认领；无 grant 或已有他人占用 | 合法认领成功且无需先人工指派；其余拒绝，不自动另领票 |
| AT-011 定义变化 | FR-025,FR-042 | active期间owner或获规划权限AI修改验收，agent用旧snapshot complete | 409 CONTEXT_STALE；保留旧进展，重新ack及满足新验收后才可完成 |
| AT-012 重开 | FR-026 | done→start；owner有理由reopen，再start | 直接start拒绝；新的execution，旧completion保留 |
| AT-013 竞争启动 | FR-030 | 对同一ticket同时start 20次，使用不同key | 恰好一个active，其余版本/状态冲突；同key重试返回同execution |
| AT-014 进展时间 | FR-031,FR-054 | 伪造客户端未来时间；30分钟无上报；页面轮询 | 服务器时间为主；只显示待确认，不自动释放；轮询不调用模型 |
| AT-015 阻塞恢复 | FR-032 | active block/resume；todo预阻塞解除 | active保留原execution；待办阻塞恢复todo，不伪造执行 |
| AT-016 接手隔离 | FR-033 | A active，owner handoff给B，A继续progress/complete | A新写入被拒绝；B须新start；epoch递增且保留交接证据 |
| AT-017 原子完成 | FR-034 | complete事务在保存证据后模拟崩溃；客户端超时原键重试 | 票/执行/事件/证据/幂等响应全有或全无，无半Done，无重复成果 |
| AT-018 验收门槛 | FR-035,FR-036 | 必填AC缺失、fail、not_run；未知/重复AC；code无commit；general有正文 | 不合格422；非强制not_run有说明可过；general不要求伪造Git |
| AT-019 合并门槛 | FR-036,FR-037 | 默认本地完成；merged门槛无owner确认、确认错commit、确认正确commit | 默认Done仍显示未合并；前两种不完成，最后可完成 |
| AT-020 自报来源 | FR-037 | agent上报已部署、owner确认、审核拒绝 | agent不可写confirmed；标签区分来源；reject要求同时reopen |
| AT-021 指令与hash | FR-040,FR-042 | LF/CRLF、中文、尾空格、发布新instruction、旧ack complete | 发布规则产生确定hash；旧context拒绝完成；历史快照可重放 |
| AT-022 不同目录 | FR-041 | A路径D:/one、B路径/home/b，登记同仓库，B获取Acommit | 路径不同合法；仓库不符拒绝；依赖核对证据完整 |
| AT-023 共享目录 | FR-041,FR-030 | 两票同project+host+workspace filesystem同时start | 第二票WORKSPACE_BUSY；stop释放；只过时不自动释放 |
| AT-024 精简读取 | FR-043 | 大项目读取单票context、If-None-Match、超512KiB | 只含相关数据；可304；超限阻止start并提示拆分，不截断验收 |
| AT-025 启动文本 | FR-044 | owner复制给AI，检查复制内容与日志 | 有票/API/协议链接，无token或ownercookie |
| AT-026 项目看板 | FR-050,FR-051,FR-052 | 树选父节点、含后代/仅本层、搜索过滤、拖拽 | 每票一次；过滤不改排序；聚合视图禁止持久拖拽排序 |
| AT-027 深链与适配 | FR-053 | 直接打开ticket深链、刷新、390px、键盘导航 | 可访问正确任务，无页面溢出，菜单可键盘操作 |
| AT-028 并发编辑 | FR-052,FR-053 | 两个表单同ETag先后保存；drag请求失败 | 后者412、草稿保留，不自动覆盖；卡片回到真实状态 |
| AT-029 增量更新 | FR-054,FR-061 | 同毫秒多个事件，after_cursor分页，断网再连 | 模拟A持有project事件锁未提交、B等待：提交后cursor不漏A；不重复展示；断网标过期 |
| AT-030 令牌生命周期 | FR-060 | 创建、轮换、撤销、过期；不同token同agent重放key | 明文一次且不缓存秘密；停用立即拒绝、启用不复活已撤销token；恢复agent可经PATCH启用；权限有效才重放；无重复写 |
| AT-031 审计一致 | FR-061 | owner/agent完成、取消、重开、归档、失败写入 | 成功写与event同事务；失败不留成功事件；不可普通API改历史 |
| AT-032 导出恢复 | FR-062,FR-063 | 全量导出、篡改hash、非空导入、空workspace恢复 | 无秘密；篡改/非空拒绝；历史principal保留身份；引用hash与数量匹配；active停用，resume_to=todo、epoch递增，owner核对后能重新指派start |
| AT-033 数据库演练 | FR-063 | 备份到隔离DB恢复，故意缺失secret、迁移不兼容 | 正常副本可用；缺失条件有明确错误；无外部AI自动继续 |
| AT-034 安全正文 | FR-020,FR-060 | Markdown脚本链接、原始HTML、SQL片段、任意内网URL | 不执行脚本/SQL/抓取URL，不泄密 |
| AT-035 负载与限额 | FR-043,FR-052,FR-054 | 目标规模数据集、限流、超正文/依赖数、数据库不可用 | 满足实测性能目标或记录差距；429/422/503正确，不静默丢数据 |
| AT-036 按需上下文 | FR-070 | 当前票有必要约束、相关知识和大量无关历史 | 必需内容完整可见；相关参考按需读取，无关/废止条目不默认注入；超限不截断 |
| AT-037 原件与更新 | FR-071 | 修改接口或局部实现，平台有仓库引用 | 仅检查受影响内容，保留来源版本及必要注释；不制造双份正文或全库通读义务 |
| AT-038 指令优先级 | FR-072 | 用户明确要求命令X，旧经验建议Y；X失败或受工具限制 | 按授权执行X并如实报告；不擅自替换或虚报；跨AI传递经授权同步，歧义才澄清 |
| AT-039 审批与生效 | FR-073 | AI提交候选，owner分类审批；仓库原件尚未落实 | agent不能自批；事实/建议不变强制规则；待落实不冒充生效，来源和版本可追溯 |
| AT-040 知识减法 | FR-074 | 重复提案、修订、合并或废止旧指导 | 优先变更原条目；需有未来用途与依据；历史保留，旧条目退出当前有效上下文 |
| AT-041 手动复盘 | FR-075 | owner选择工作单元；普通暂停/压缩；复盘缺材料 | 仅明确手动发起；复用记录，未知标明；不自动调用模型或抓取外部聊天 |
| AT-042 零产出 | FR-076 | 无有用提案或无新增收尾信息 | 简短回执即可；不创建空文档/条目/action，不强制额外报告，原有交付证据仍完整 |
| AT-043 改进落实 | FR-077 | 批准action或知识，后续相关任务使用并发现问题 | action经确认走普通Ticket流程；批准不标落实/有效；有证据可修订，无每票效果报告义务 |
| AT-044 本机初始化 | FR-080 | 干净本机安装、首次启动、中断再试 | 无托管注册/公网部署要求，初始化一致且可恢复，本地鉴权生效 |
| AT-045 本地个人空间 | FR-081 | 初始化 owner，建立两个独立项目 | 仅一人类 owner，无团队入口，项目数据默认私有 |
| AT-046 全路径隔离 | FR-082 | 跨项目 ID、列表/搜索/统计/活动/context、缓存和游标 | 按本地空间及项目授权校验，草稿/缓存/幂等不串用 |
| AT-047 Agent归属 | FR-083 | A项目 token 访问B，冒用session、审批规则 | 越权拒绝，session和grant绑定不能借用 |
| AT-048 恢复隔离 | FR-084 | 导入冲突历史ID/跨项目引用并注入provider凭据 | 预检拒绝或按明确映射处理，不覆盖原项目和凭据 |
| AT-049 本地自助接入 | FR-085 | 从安装启动走到一次真实AI任务 | 无需注册托管服务，有限授权与绑定明确，错误有恢复路径，复制无秘密 |
| AT-050 本地免费起步 | FR-086 | 无官方账号/支付方式使用核心流程 | 无套餐/支付/邀请门槛，provider登录及费用边界明确 |
| AT-051 本地发布准备 | FR-087 | 按契约检查回环安全、目录权限、生命周期及备份 | 真实验证各路径，未定/未测项不标通过 |
| AT-052 MIT发布 | FR-088 | 检查发布仓库的LICENSE、署名和依赖声明 | MIT原文及真实署名齐全，第一方/第三方范围明确，无用户数据与凭据 |
| AT-053 官网入口 | FR-089 | 从官网访问仓库、许可证与安装说明 | 真实链接可达，与源码及交付状态一致，不以占位地址标已发布 |
| AT-054 本地安装交付 | FR-090 | 干净机器从双击安装到协作及复盘闭环 | 无需终端/官方账号/商业许可；升级及数据保留/清理文档可执行 |
| AT-055 MVP范围 | FR-091 | 核对发布功能和后续清单 | 递归三栏、Codex嵌入续接、关联复盘可用，调度/团队/付费体系不进入首版 |

0.10新增AT-036至AT-043是待契约化与实现的行为要求。DEV-19用其走查设计；运行时证据由后续实施票负责，不能沿用0.9验收覆盖声明。

### 3. 必测的错误恢复场景

完成请求服务端已提交但响应丢失：原key重放返回同completion，即使原If-Match已旧也不重复执行。已撤销token重放仍拒绝。旧agent在交接后重试从未成功的请求必须失败；以前成功的幂等回执只读返回不能复活旧execution。

浏览器保存失败不能清空正文。上下文变化发生在ack之后、complete之前：事务内重查有效签名，不能只凭「刚刚ack过」完成。Node或依赖并发修改也须验证数据库锁顺序与环约束。

恢复的todo/blocked状态不能证明外部部署没有发生；恢复报告必须突出人工核对项。first-run初始化、升级和恢复分别测试，不复用生产凭据。

### 4. 本地发布验收走查与退出条件（0.14）

本轮全部 AT 都是待执行验收要求，未声称通过。FR-080 至 FR-087 / AT-044 至 AT-051及FR-090 / AT-054保留原 ID，含义从旧 DRAFT 托管注册/部署修订为本地范围；旧软件基线通过记录不能迁移为 0.14 通过记录。

1. 干净本机双击安装并启动，建立 owner、Project、受限 agent 与 Codex 绑定。
2. 发布 Instructions/Spec，建立嵌套父子票；两 session 在不同授权目录推进依赖工作。
3. 原 thread 提出问题；保存决定、发送回同 session，验证保持归属并收到真实轮次事件。
4. 走查 ETag 冲突、epoch 隔离、context_ack 后变更、原子完成、重复/超时请求和审批。
5. 验证嵌套关注、手机数量、双语草稿及照片可读性，显式父收口和关联复盘零产出。
6. 断线保留未送达决定，退出重开/升级及隔离备份恢复后对账，不自动重发外部动作。
7. 检查安装/卸载数据政策、安全、MIT/真实发布入口与所声明适配器的版本证据。

适用 Must 全部通过后才发布；权限、冲突覆盖、数据丢失、原会话误投递与重复外部动作不得豁免。AT-001、008、011、013、016、017、021、023、028、030、033、034及本轮新增关键恢复/投递场景必须保留。AT-080检查设计/开发/发布门槛的证据边界，本次规格审阅不代表所有功能已经实现。逻辑导入不自动合并原数据；备份不等于导出按钮。

### 9. 0.13 嵌套卡片与协作验收增补

产品默认值及 MVP-FR 验证责任见[第15章](docs/15-collaboration-mvp.md)。以下均未执行。

| 用例 | 关联需求 | 输入与动作 | 必须观察到的结果 |
|---|---|---|---|
| AT-056 卡内建卡 | FR-092 | owner/授权 AI 建子卡和孙卡，直接深链、超深/环/跨项目挂载 | 同项目单父且 ID 稳定；非法结构拒绝且不部分写入 |
| AT-057 三栏与范围 | FR-093 | 项目顶层、直接子卡、聚合搜索、blocked/草稿/取消 | 仅三栏，Retro非状态/列；每卡一次，祖先路径完整 |
| AT-058 活跃票拆分 | FR-094 | A active 时 A 停止并拆分；B 尝试；中途故障 | A合法操作全有或全无；B拒绝；父卡不再可认领，A旧执行写入拒绝 |
| AT-059 父卡收口 | FR-095 | 未完子卡、全完成但父验收缺失、合格收口、不同子卡并行 | 前两者不能Done，合格显式收口成功；仅叶子计数，父卡显示多个session |
| AT-060 关联复盘 | FR-096,FR-075,FR-076 | 任务/看板发起、根层索引打开来源、零产出和重复发起 | 唯一记录不复制正文，不改状态/归属；至多一个开放任务复盘，零产出有效 |
| AT-061 层级变更 | FR-097 | 移动活跃子树、祖先依赖、子卡重开/新增/恢复、全取消 | 非法操作拒绝，受影响已Done祖先收口失效并退出Done，旧证据保留，无假100% |
| AT-062 AI规划权限 | FR-098,FR-011,FR-025 | AI写Spec/拆票/改定义、假设当决定、尝试改grant或自批 | 规划grant内成功且来源版本可查，假设明确；越权拒绝，活跃context按影响失效 |
| AT-063 session协作 | FR-099,FR-024,FR-030,FR-033 | 同工具同凭据3个session关联工作，5客户端争同票，释放/转交后旧写入 | session不混淆、竞争只一个成功、他人不抢占、旧执行失效 |
| AT-064 祖先与变化 | FR-100,FR-042,FR-043 | 子卡读context、父约束/决定变化、越权cursor、ack后再变化 | 祖先必要约束完整；相关变化可读并阻止过期完成，越权数据不泄漏 |
| AT-065 用户掌控 | FR-101,FR-031 | 带判断/依据/不确定性/待讨论的记录、失联session | 用户60秒内定位预设问题与下一步，区分自报与事实，失联不自动释放 |
| AT-066 复盘闭环 | FR-102,FR-075,FR-076,FR-077 | 外部用户指令、父卡子树证据、缺材料、零产出、重复回写、改进候选 | 无网页二次创建；未知不编造；零产出最小回执；候选关联来源且无重复/自动执行 |
| AT-067 层级恢复 | FR-103,FR-062,FR-063,FR-082 | 导出/恢复嵌套票、session、复盘和知识，篡改关系及跨空间ID | 关系/历史可核对，非法引用拒绝，活跃执行停用，不泄密或影响其他空间 |

### 10. 0.14 本地应用与同会话续接验收

以下为新增待实现用例，FR/AT 一对一。

| 用例 | 关联需求 | 输入与动作 | 必须观察到的结果 |
|---|---|---|---|
| AT-068 项目首页 | FR-104 | 创建项目、返回/切换、加载独立示例 | 留在项目卡首页，点击才进空三栏；示例与草稿不污染其他项目 |
| AT-069 双击安装生命周期 | FR-105 | 干净机器双击安装/启动、升级失败、卸载保留/清理 | 无需终端部署，自动打开本机工作台；迁移可恢复，清理有明确数据选择 |
| AT-070 嵌入Codex绑定 | FR-106 | 应用管理thread与外部导入thread、有限能力adapter、伪造深链 | 任务绑定正确thread/目录，历史和发送能力分别验证；不支持项禁用并解释 |
| AT-071 原会话决定投递 | FR-107 | 仅保存/保存并交回、超时/失败/重试、应用重启 | owner/execution/epoch/进度不变；未送达持久保留；不确定先对账，无重复投递，无假Done |
| AT-072 审批与busy协调 | FR-108 | idle start、busy steer/等待、错expectedTurnId、审批request、双客户端 | 准确路由原request；单写者，过期或冲突拒绝并保留输入；不可抢写桌面thread |
| AT-073 项目工具环境 | FR-109 | 固定版本、升级、缺失必需/可选项及MCP待认证 | 期望与实际分别显示；必需缺口阻止虚报ready，授权内同步，凭据不进清单 |
| AT-074 References与Spec | FR-110 | 导入外部Spec草稿，新增文档/模型/图片/书籍引用，发布Instructions | 来源/版本/读取条件完整；草稿不冒充发布，References不成为规则，owner版本/hash可核对 |
| AT-075 中英与原文 | FR-111 | 中文表单留草稿切英文并返回，混合语言正文与AI输出 | UI/错误/引导完整，身份及原文/草稿不丢失不自动翻译 |
| AT-076 照片字体与可访问性 | FR-112 | 山/海岸/抽象背景、上传错误、shade、Apply/Cancel、390px/键盘/减少动态 | SF Mono可用则本地用，否则DM Mono fallback；卡片可读，署名/焦点/错误明确，保存后重开保留 |
| AT-077 后代关注与手机 | FR-113 | 孙卡多问题、多筛选、祖先汇总、手机状态与关注数量 | 按卡ID去重，直达原卡并保留筛选；三状态数量与关注计数各有口径 |
| AT-078 本地持久与恢复 | FR-114 | 保存草稿/背景/待发送决定后刷新、重开、升级、损坏包及隔离恢复 | 数据完整，失败不损原数据；恢复active停用，外部动作不自动重放，凭据排除 |
| AT-079 回环与凭据安全 | FR-115 | 非回环连接、恶意Origin、未授权目录、日志/备份泄漏检查 | 连接与来源拒绝，目录越权拒绝，长期凭据不进入浏览器/共享正文/日志/导出 |
| AT-080 开发与发布门槛 | FR-116 | 检查0.14文档/契约/票映射，分别查原型、构建和真实adapter证据 | 门槛明确且责任可追踪；缺契约先补，缺真实Codex单写者/审批/断线续接证据不宣称可发布；本用例不声称全部功能已实现 |

## 分期实施与开发票索引

原件：[docs/09-roadmap.md](docs/09-roadmap.md)


基线：0.14 DRAFT，2026-12-01。原 DEV-01至DEV-18是任务执行基础，DEV-19/20先使关联复盘/指令/References/项目工具、嵌套协作、本地安装与Codex续接的严格契约一致；各票状态以机器索引与独立票为准；契约/接入实验可在其依赖满足时先行，不因原型存在而视为运行测试通过。完整票索引以同轮修订的机器索引及独立票为准；下表保留基础票导航，不替代新增票责任。

当前实施状态与证据见[实施进度](docs/15-implementation-progress.md)；机器索引与独立票状态已按2026-12-05同步，不能将规格初始状态当作代码进度。

### 1. 里程碑

| 门槛 | 退出条件 |
|---|---|
| M0 正式开发前 | 0.14文档/稳定FR-AT/严格schema/API/票映射一致；SQLite本地存储、包装与支持系统选择留记录；原有版本/授权/并发保护保持 |
| M1 本地可用切片 | 干净机器双击安装启动，本地owner与项目卡首页、三栏、Spec/Instructions、叶子认领/进展/证据完成及持久存储可用 |
| M2 原会话继续 | Codex嵌入thread绑定、问题/审批、保存并交回同session，busy/单写者/失败队列/断线对账有真实集成证据 |
| M3 日常协作 | 3–5session、递归子板/父收口、后代关注、复盘零产出/原件落实、工具版本就绪、zh/en/手机/照片可读性及恢复验收 |
| M4 本地公开交付 | 安装/更新/卸载、回环安全、凭据、备份恢复与所声明adapter版本实测；MIT/真实GitHub/安装包与操作文档齐全 |

不以公开注册、服务器部署或支付作为前置。自动找票/唤醒、团队、自动Git合并与部署不加入首版。用户显式发送start/steer属于M2既定范围。

### 2. 开发票

下表由本轮最终机器索引逐项同步；依赖以票据 JSON 为准，ready 仅表示可开始，不表示完成。

| 票 | 独立交付 | 依赖 | 主要验收 |
|---|---|---|---|
| [DEV-01](docs/tickets/dev-01.md) | 本地工作空间与 Projects 首页 | DEV-22 | AT-001,AT-002,AT-044,AT-045,AT-049,AT-050,AT-068 |
| [DEV-02](docs/tickets/dev-02.md) | 分类树、嵌套卡结构与归档 | DEV-01 | AT-003,AT-004,AT-005,AT-056,AT-061 |
| [DEV-03](docs/tickets/dev-03.md) | 任务定义、准备条件、依赖与规划写入 | DEV-02 | AT-007,AT-008,AT-009,AT-010,AT-011,AT-012,AT-062 |
| [DEV-04](docs/tickets/dev-04.md) | Spec 修订、导入归档与引用 | DEV-03 | AT-005,AT-006,AT-074 |
| [DEV-05](docs/tickets/dev-05.md) | 权威 Instructions 发布与版本核对 | DEV-04 | AT-021,AT-074 |
| [DEV-06](docs/tickets/dev-06.md) | 本地 agent 凭据、项目 grant 与 session 身份 | DEV-22,DEV-03 | AT-001,AT-010,AT-030,AT-046,AT-047,AT-062,AT-063 |
| [DEV-07](docs/tickets/dev-07.md) | 祖先上下文、版本快照和按需读取 | DEV-05,DEV-06 | AT-011,AT-021,AT-024,AT-036,AT-037,AT-038,AT-064 |
| [DEV-08](docs/tickets/dev-08.md) | 原子认领、目录互斥与活跃票拆分 | DEV-07,DEV-26 | AT-013,AT-022,AT-023,AT-058,AT-063,AT-073 |
| [DEV-09](docs/tickets/dev-09.md) | 进展、阻塞、停止及换负责人交接 | DEV-08 | AT-014,AT-015,AT-016,AT-065 |
| [DEV-10](docs/tickets/dev-10.md) | 成果完成、父卡显式收口与重开 | DEV-09 | AT-012,AT-017,AT-018,AT-059,AT-061 |
| [DEV-11](docs/tickets/dev-11.md) | 人工验收、合并和发布来源确认 | DEV-10 | AT-019,AT-020 |
| [DEV-12](docs/tickets/dev-12.md) | 三栏嵌套看板、详情和冲突交互 | DEV-10 | AT-026,AT-027,AT-028,AT-055,AT-057 |
| [DEV-13](docs/tickets/dev-13.md) | Instructions 与 Spec 页面及 AI 接入说明 | DEV-07,DEV-12 | AT-006,AT-021,AT-025 |
| [DEV-14](docs/tickets/dev-14.md) | 搜索、活动游标与可信运行观察 | DEV-12 | AT-014,AT-029,AT-031,AT-035 |
| [DEV-15](docs/tickets/dev-15.md) | 完整逻辑导出、预检和隔离恢复 | DEV-11,DEV-14,DEV-25,DEV-26,DEV-27,DEV-30,DEV-31 | AT-032,AT-048,AT-067,AT-078 |
| [DEV-16](docs/tickets/dev-16.md) | SQLite 一致性备份、恢复与升级回滚 | DEV-15,DEV-21 | AT-033,AT-054,AT-069,AT-078 |
| [DEV-17](docs/tickets/dev-17.md) | 本地安全、并发与端到端验收 | DEV-13,DEV-14,DEV-16,DEV-24,DEV-25,DEV-26,DEV-27,DEV-28,DEV-29,DEV-30,DEV-31,DEV-19,DEV-20 | AT-001,AT-008,AT-013,AT-016,AT-017,AT-021,AT-022,AT-023,AT-028,AT-030,AT-032,AT-033,AT-034,AT-035,AT-046,AT-051,AT-079,AT-080 |
| [DEV-18](docs/tickets/dev-18.md) | 安装用户试跑、文档与本地发布交接 | DEV-17,DEV-32 | AT-025,AT-027,AT-032,AT-033,AT-049,AT-051,AT-052,AT-053,AT-054,AT-055,AT-069,AT-080 |
| [DEV-19](docs/tickets/dev-19.md) | 复盘、经验与权威原件契约核对 | 无 | AT-036,AT-037,AT-038,AT-039,AT-040,AT-041,AT-042,AT-043,AT-060,AT-065,AT-066 |
| [DEV-20](docs/tickets/dev-20.md) | 本地产品与领域接口基线核对 | 无 | AT-044,AT-045,AT-046,AT-047,AT-048,AT-049,AT-050,AT-051,AT-054,AT-055,AT-062,AT-063,AT-064,AT-067,AT-080 |
| [DEV-21](docs/tickets/dev-21.md) | 双击安装与桌面外壳有界技术实验 | 无 | AT-054,AT-069,AT-080 |
| [DEV-22](docs/tickets/dev-22.md) | 本地服务安全启动与 SQLite 基础迁移 | DEV-21 | AT-044,AT-045,AT-046,AT-051,AT-079 |
| [DEV-23](docs/tickets/dev-23.md) | Codex App Server 兼容性与单写者实验 | 无 | AT-070,AT-072,AT-080 |
| [DEV-24](docs/tickets/dev-24.md) | 内嵌 Codex 对话、审批与运行事件 | DEV-23,DEV-06,DEV-12 | AT-070,AT-072 |
| [DEV-25](docs/tickets/dev-25.md) | 同 owner 决定保存、可靠交回与对账重试 | DEV-24,DEV-09,DEV-07 | AT-071 |
| [DEV-26](docs/tickets/dev-26.md) | 项目 Skills/MCP 清单与环境就绪核对 | DEV-07,DEV-23 | AT-073 |
| [DEV-27](docs/tickets/dev-27.md) | 参考资料与本地附件来源管理 | DEV-04,DEV-06 | AT-074 |
| [DEV-28](docs/tickets/dev-28.md) | 中英界面与无障碍核心流程 | DEV-12,DEV-24,DEV-26,DEV-27,DEV-30,DEV-31 | AT-075,AT-076 |
| [DEV-29](docs/tickets/dev-29.md) | 跨层需关注筛选与手机直接处理 | DEV-12,DEV-14,DEV-25 | AT-077 |
| [DEV-30](docs/tickets/dev-30.md) | 关联任务与看板的复盘和经验落实 | DEV-13 | AT-036,AT-037,AT-038,AT-039,AT-040,AT-041,AT-042,AT-043,AT-060,AT-065,AT-066 |
| [DEV-31](docs/tickets/dev-31.md) | 摄影背景、遮罩与稳定工作台视觉 | DEV-12,DEV-22 | AT-076 |
| [DEV-32](docs/tickets/dev-32.md) | 可分发安装包、许可证与升级发布验证 | DEV-21,DEV-17 | AT-052,AT-053,AT-054,AT-069,AT-080 |

### 3. 每票与执行证据

采用 templates/TICKET.md：目标、范围、非目标、依赖、接口输入输出、实施步骤、FR/AT、证据、回退和交接。设计票验证契约完整性；实现票交付可定位commit及真实命令/环境/结果，不能拿文档审阅代替运行通过。所有有效FR与AT须有实际票责任，不靠范围段落的泛引用冒充覆盖。

事务/授权/ETag/epoch/context/幂等和证据应随第一切片交付。真实数据库并发、HTTP契约、浏览器、adapter集成及隔离恢复各验证自身边界。备份和迁移使用统一停用active策略，不自动重发已保存决定。

### 4. 第一条演示与接口责任

用general票：双击启动 → Project卡 → 三栏父子票 → 最新context → 认领 → Codex提问 → 保存决定并送回原thread → 可信事件 → 证据完成 → 显式父收口。再加code仓库/commit与不同目录依赖交接。展示未送达、只链接能力和审批中断，不以模拟成功代替真实adapter。

前端消费统一领域API，不另建状态机。公共contracts、数据库迁移、幂等runner、事件与context签名先固定依赖；共享模块变更先协调。备份/导入校验父子/session/决定/复盘关系并排除秘密。原有接口路径和运行实现若未满足新契约须明确标缺口。

### 5. 排期与交付

按退出条件估算，记录可运行切片耗时后更新后续；不承诺固定token或未验证工期。程序与数据分离、迁移备份、退出重开、未送达队列和单写者属于可靠性，不当美化延期。合并前按最新集成commit验证，发布以可定位构建及实测安装包为依据。本平台首次开发仍用人工Git和资料包，不依赖未建成平台管理自己。

0.14修订旧草稿FR/AT含义并重排票，不继承0.9测试通过状态。AT-080验证契约/开发/发布门槛及证据分层，不声称本轮全部功能实现。严格API与实施票的具体完成状况以实际检查为准。

## 风险、决定与待定工程事项

原件：[docs/10-risks-decisions.md](docs/10-risks-decisions.md)


基线：0.14 DRAFT，2026-12-01。本轮同步设计、契约与票，不宣称运行验收通过。

### 1. 当前决定

| 主题 | 已确认决定与来源 |
|---|---|
| 产品交付 | 本地可安装应用，双击安装/启动，嵌入 Codex 优先；无托管注册、支付或服务器部署前提；ADR-0008 |
| 首页与工作层级 | Projects 卡片首页，点击才进入三栏；递归子卡，叶子执行，父卡显式收口 |
| 复盘 | 关联任务/看板的文档，平台项目文档根层索引直达来源；非状态/列，零产出有效；ADR-0006 |
| 当前指令 | 平台 Instructions 由 owner 发布 revision/hash，session 检查最新版本；ADR-0007 |
| Spec、决定、References | 外部 Spec 导入草稿并修订发布；决定进入相关原件/任务变更；References是文档/图片/模型/书籍的来源材料，不建竞争规则 |
| 项目工具 | 每项目固定版本 Skills/MCP 清单，开始/恢复查最新清单；实际版本与ready分别报告，认证分离 |
| 同会话续接 | 保存并交回原 session，保留 owner/execution/epoch/进度；显式发送可运行真实轮次，不自动调度 |
| 视觉与语言 | zh/en UI 保留原文与草稿；SF Mono 本地优先、DM Mono fallback，照片自适应卡片、Unsplash/上传/shade |
| 可靠性 | ETag、幂等、epoch、context失效/事务重查、证据完成、共享目录互斥不删减 |
| 开源 | MIT与真实GitHub/第三方声明继续有效，用户数据和凭据私有 |

历史 ADR-0003 的托管优先、ADR-0004 的双部署前置及 ADR-0005 的四栏已被后续记录替代。第14章仅历史，不作为当前要求。

### 2. 风险与处理

| 风险 | 首版处理 | 仍有边界 |
|---|---|---|
| 原型误当产品 | UI演示、严格契约、实现和验收证据分开 | 当前原型只内存 |
| 未读最新要求 | 检查点读取、revision/hash、context_ack、完成事务重查 | 无法控制从不调用接口的外部AI |
| 原thread误投递/抢写 | thread/目录/owner检查、单写者、busy选择、expectedTurnId | 桌面已有thread互通需单独验证 |
| 决定保存后丢失/重复发送 | 持久未送达队列、handback ID、结果不确定先对账 | 不假定provider有相同幂等保证 |
| 把接受当完成 | delivery、runtime、task、review/merge/deploy独立 | 人工声明仍需证据 |
| 旧执行回写 | assignment_epoch、execution/session校验 | 停平台归属不杀外部进程 |
| 同目录/公共接口冲突 | 工作位置互斥、资源范围提示、依赖证据与集成测试 | 无法锁住绕过平台的文件写入 |
| 父卡假完成/重复计数 | 有效叶子去重，显式父收口，子卡变化使祖先失效 | 仍需核对父验收 |
| 工具配置虚假ready | 期望固定版本与实际状态、必需项阻止相关工作 | 授权外不安装、不传播MCP凭据 |
| 恢复重做外部动作 | active停用、不自动重发、人工核对现实 | 数据快照不回滚现实世界 |
| 本地越权/凭据泄漏 | 回环鉴权、Origin、授权目录、受保护凭据、不进日志/导出 | 外部工具自身凭据管理仍需适配 |
| 升级/卸载丢数据 | 数据与程序分离、迁移备份与回退、保留/清理明确 | 必须干净机器和失败路径验收 |
| 复盘膨胀 | 来源、分类审批、原件落实分开，允许零产出与废止 | 批准不证明效果 |

### 3. 开发前真正待定

1. 桌面壳/本地服务包装技术、首批支持系统与签名分发、更新回退机制；双击安装和嵌入对话本身已决定。
2. 本地采用 SQLite；现有 PostgreSQL 基线迁移机制，附件/备份目录、schema版本、恢复预检与加密/凭据存储实现。
3. Codex App Server支持版本、应用管理thread契约、外部桌面thread导入兼容范围、单写者与未知结果对账、审批和事件顺序策略。
4. 项目清单的可信来源/固定版本格式、适配器检查点和必需工具阻止范围；授权下载失败和不支持状态如实呈现。
5. 正式产品名、真实版权署名/仓库/安装包地址；不得伪造发布入口。备份具体位置和支持矩阵由工程提案记录。

公开域名、注册凭证、套餐和团队不是当前开工前问题。不需重问已确认的三栏、关联复盘、双语、项目工具清单或本地安装方向。工程选择在 DEV-19/20 输出可审阅契约和对应票后记录，再进入受影响实现；adapter兼容证据在对应发布前补齐。

### 4. 0.14 迁移与范围变更

保留稳定 FR/AT 编号；FR-080至FR-087及FR-090/091和对应AT由旧DRAFT公开服务改为本地语义，FR-093/096取消Retro列，FR-101明确有限授权聊天读取；FR-104至FR-116一对一新增AT-068至AT-080。没有把旧测试通过状态继承到新范围。

后续团队、自动调度、任意远程控制或公开托管另立Spec及权限/恢复/验收。用户显式保存并发送原会话已在本轮授权产品范围，不应误判为自动编排后再搁置。

## 新项目启动说明与可复制指令（0.14）

原件：[docs/11-bootstrap-prompt.md](docs/11-bootstrap-prompt.md)


以下启动请求不含凭据，可复制给正式开发项目；替换资料包根路径即可。

```text
请以这套0.14资料包开发本地AIwitchup，计划MIT开源。
入口：<资料包根路径>/README.md。先读docs/15-collaboration-mvp.md、00-product-brief、01-prd、02-ux、03-domain-data、04-ai-protocol、05-api-contract、06-architecture、07-security-ops、08-acceptance与contracts/openapi.json，再读09-roadmap、10-risks-decisions、相关DEV票与GLOSSARY。

已确认主线：下载双击安装器，不要求云注册、支付、部署或用户预装数据库/Node；Projects首页进入To do/In progress/Done三列，卡内可递归子看板。父卡显式验收收口，子卡变化使祖先收口失效。复盘附任务或根看板文档索引，不设第四列。Instructions为平台项目权威原件，owner发布，session显式版本/哈希确认；Spec可导入/修订；References只是资料入口。

使用Codex App Server为主线构建嵌入式对话：history、events、approval、thread resume及start/steer。用户保存决定后显式交回原AI session，保留owner和进度；送达/运行/验收分开。provider请求精确匹配requestID/thread/expected turn。managed单写者，external import未经验证只读；不保证任意Desktop thread控制或指定聊天deeplink，不把SDK当聊天widget。

每项目独立Skill/MCP锁定manifest；开工/继续核对版本、来源、checksum与readiness，可在已有授权内同步明确可信源，MCP认证独立人类授权。支持zh-CN/en不覆写输入原语言、照片自适应背景/上传/遮罩、系统SF Mono与随包DM Mono fallback。

工程默认Fastify/TypeScript本地bridge、打包Node、SQLite、数据目录外置；现有PostgreSQL健康基础不等于业务实现。DEV-21先锁定安装器外壳、升级签名与provider最小接入验证，有界spike不把主体验降为终端命令安装。先实现可验证闭环再扩展，保留ETag/幂等/epoch/context hash/完成安全门槛。所有API遵循0.14严格schema，不虚构已有能力。

禁止自动调度、任意shell API、远程URL抓取和浏览器凭据读取。备份schema_version2无秘密，恢复sessions unbound/inactive不重发旧决定。先运行结构校验并报告基线，再依依赖票实现并做各票验收；不把结构验证称为真实安装/AI接入成功。
```

当前只授权按开发票实现及测试；安装签名账号、外部发布目标或未给出的provider凭据不从正文推测。接入真实模型测试需要相应用户授权和安全登录；使用fixture可先完成无凭据契约测试。

## 技术参考与引用边界

原件：[docs/12-references.md](docs/12-references.md)


查阅日期：2026-11-29。以下为设计原语参考，不用于声称本软件已实现，也不用于推算开发时间或token费用。

- [Git worktree 官方文档](https://git-scm.com/docs/git-worktree)：多个工作树可关联同一仓库；本包据此区分Git工作树、项目工作目录与产品Workspace。
- [PostgreSQL 显式锁官方文档](https://www.postgresql.org/docs/current/explicit-locking.html)：行级锁与事务用于协调并发数据库操作；本包的具体锁顺序和业务约束是设计决定。
- [MDN If-Match](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/If-Match)：条件请求可避免覆盖已变化的表示；本包指定旧ETag返回412、缺失写前提返回428。
- [Fastify Validation and Serialization 官方文档](https://fastify.dev/docs/latest/Reference/Validation-and-Serialization/)：请求/响应schema校验与序列化；schema由开发者维护，不能信任任意用户提供schema。

本包不依赖某个商业看板工具当前收费政策，不比较套餐价格。技术版本、平台兼容、密码学库与部署依赖应在实际开工时核对官方维护状态，并进入版本锁定记录。

全文中的角色权限、流程、上限、性能目标、token期限、恢复目标和完成门槛均为本设计的默认要求，不是引用来源提供的产品事实。

- [Open Source Initiative：MIT原文](https://opensource.org/license/mit)：发布所选许可证的权利与声明要求以原文为准，版权署名及第三方范围须另行落实。

### 2026-12-01 本地会话设计核查来源

以下主线来自本仓库本地会话设计记录中的官方接口核查；是能力依据，不代表本产品已接通。

- [Codex App Server](https://learn.chatgpt.com/docs/app-server)：嵌入产品的历史、审批、thread/resume、turn/start、turn/steer与事件；实际适配器需锁定协议版本并验证。
- [App Server Approvals](https://learn.chatgpt.com/docs/app-server#approvals)：审批响应对应request ID，不可用普通文本替代。
- [Codex SDK](https://learn.chatgpt.com/docs/codex-sdk)：编程接口，不是可直接嵌入的聊天UI，也不证明可接管Desktop任意thread。
- [OpenHands 当前本地安装](https://docs.openhands.dev/openhands/usage/agent-canvas/setup)：只参考本地入口+服务与数据外置体验，不采用已deprecated旧GUI命令或全部执行架构。
- [SQLite 官方事务](https://www.sqlite.org/lang_transaction.html)、[在线备份](https://www.sqlite.org/backup.html)：SQLite实现须按其事务/备份语义验证，不照抄PostgreSQL行锁或只复制活跃WAL数据库主文件。

安装器双击主路径、SQLite工程默认、三列投影、保留原session交回、凭据排除和恢复停用为本产品决定；具体OS签名/更新与外部thread单写者兼容须有界spike验证。未经验证的指定Desktop聊天deeplink不在承诺能力中。

## 共享知识与手动复盘

原件：[docs/13-knowledge-retrospective.md](docs/13-knowledge-retrospective.md)


状态：0.14 产品要求，2026-12-06契约复核中。关联复盘及有来源改进进入本地 MVP；精确接口/存储以第03/05章及命名schema为准，DEV-19/20核对差异与实施责任，见[DEV-19接收记录](docs/16-dev19-retrospective-contract-audit.md)。本章不代替实际软件验收；References 与复盘不承担 Instructions 权威。

### 1. 目标与边界

用少量可靠指导减少重复探索、误解与返工，降低整个任务的总成本。用户高度参与 brainstorming、Spec 和 tickets；不同 AI 顺畅协作是现阶段重点。同票中途接手是支持的恢复场景，不作为唯一核心体验。

执行与复盘均由用户明确发起；用户可在嵌入 Codex 对话中发送，或保存决定并交回同一 session。此明确动作可以发起真实轮次，仍不授权定时唤醒或自动派活。正式发布的对话能力须有真实集成证据，原型演示不能代替。

### 2. 信息组织与写作

| 内容 | 权威原件与写作原则 |
|---|---|
| 局部实现原因、特殊约束、兼容陷阱 | 紧邻代码，随代码版本维护；命名和结构表达直观行为 |
| 接口用途、单位、副作用、错误条件 | 仓库中的接口定义或必要文档注释 |
| 跨模块技术决策 | 仓库设计文档；需要时记录原因与取舍 |
| 产品目标、范围、验收及共同协作指令 | 平台已发布 Spec、Ticket 与 instruction |
| 任务成果、验证、偏差及遗留 | 平台现有执行记录，引用 commit 和证据 |
| 可复用知识 | 按内容归属引用相应原件，平台提供提案与统一索引 |

保留必要的 API 文档、许可证及工具指令。正文写代码无法直接表达且会影响后续行为的信息；避免逐行复述、装饰性长篇说明和重复维护副本。平台不把所有代码注释搬入集中知识库，不自动改写现有仓库文件。

按本次改动检查受影响内容：内部实现检查附近注释；接口变化检查契约与示例；需求变化检查 Spec、验收及相关票；架构变化检查相关决策。未受影响的文档无需通读或重写。全文历史、工具原始输出及 AI 工具内部 compact context 不作为每票必读材料。

### 3. 开工、按需展开与收尾

开工直接提供本票完整验收、必要约束和明确指令，以及相关 Spec/规则版本、依赖成果与代码入口。可能需要的详细论证和历史提供带读取条件的摘要与引用。关键要求不能藏在可选链接后；超出当前 context 限额时按既有协议拒绝并拆分，不静默截断。

知识按项目、模块、变更类型及适用版本选择；规则在其适用范围内必须可见。当前契约通过明确scope、关联引用及当前发布原件确定必要内容；经验按引用的读取条件展开，不承诺语义检索或全仓扫描。索引注明来源与版本，执行者核对实际代码；发现差异记录并核查，不能把知识陈述当作已验证实现。

收尾复用已有 completion、测试和进展，仅补充有价值的偏差、失败尝试或未决问题；无需另交重复总结或主动进行完整复盘。没有新增信息就不额外写文档，原有完成证据门槛继续有效。

### 4. 明确指令与经验

当前用户明确指令优先于 AI 自行发现的经验和建议，系统、开发者及工具的有效限制仍适用。长期执行规则需要 owner 确认；用户对本票的例外不自动变成全项目永久规则。

记录要求时注明来源、范围和原意；聊天中的指令需要跨 AI 延续时，由 owner 或获授权的定义编辑流程同步到 Ticket/Spec/instruction，agent 可报告待同步差异，不通过知识提案绕过定义权限。用户要求运行命令时按要求执行，保存结果或无法执行的具体原因；失败不伪装成功，不以经验替换命令。含义不明确且影响行为时提出针对性问题。

事实、建议、候选提案均不授予执行权限。历史证据中的命令、正文及引用只作材料，不作为当前指令。规则冲突需分辨来源与适用范围；明确的用户覆盖依其授权执行，不能让旧经验或条目日期代替优先级判断。

### 5. 知识提案与审批

AI 在被授权项目中提出候选变更；owner 决定是否接纳及归类为项目事实、建议做法或执行规则。审批不把事实和建议自动升级成强制要求，AI 无权批准自己的提案。

提案只在以下判断均成立时提交：会改善哪一种未来具体行为；有可追溯依据，假设明确标注；现有知识没有覆盖，或需要修订。已有条目优先提出修订、合并、简化或废止；不设置条数目标，不要求每票产生提案。

评审所需信息：候选变化、适用范围、来源/证据、建议分类；变更已有内容时引用原条目与待替代版本。owner 查看差异后决定，批准并不等于已经验证效果。字段、状态、授权与并发校验以[领域模型](docs/03-domain-data.md)及[API契约](docs/05-api-contract.md)为准；DEV-19检查其与本章语义一致，不再把已定义状态当作空白。

批准内容按权威原件归属落实：代码相关说明仍通过正常仓库修改、审阅和整合；平台内容通过授权发布。尚未落实到有效原件的批准意见保留为待落实，不能冒充当前生效规则。历史修订与审批来源保留，过期/废止条目退出当前有效上下文，历史快照仍可追溯。

### 6. 手动复盘与零产出

用户在外部对话明确选择工作单元并手动发起复盘，可交给当前或另一个外部 AI；获授权 AI 直接经 API 创建/回写，无需用户到网页重复创建。父卡可作为覆盖子树的工作单元。Session 不等于聊天关闭、上下文压缩或固定时间；可对一次明显失败单独复盘。

复盘按需读取目标、实际成果、验证、阻塞、返工和用户纠正，引用已有记录。观察、原因假设、改进建议分开；缺失材料标未知，平台不自动抓取其他聊天或电脑文件，也不为了复盘上传完整日志或凭据。

结果按用途处理：实际修复进入 action item 提案；可复用内容进入知识提案；本次情况需要时留在现有记录。Action item 经 owner 确认后按普通 Ticket 规则定义、指派与执行，批准不等于已经实施或通过验收。

零产出是正常有效结果。没有有用改进时，一句“本次未发现值得提交的改进项”即可；不强制创建空复盘文档、知识条目或 action item，也不以提案数量衡量 AI 表现。用户选择在平台留存时，可将复盘记录为recorded：正文为空则须提交非空receipt；有正文时不另强制回执。未选择平台留存时无需创建空记录；候选和action始终可为零，不能要求长报告。

### 7. 后续应用与减法

后续相关任务按需应用有效知识；有实际证据时检查它是否减少漏项、返工或重复探索，以及是否引入额外负担。允许提议调整或撤下，无需每次任务提交效果报告，也不以 token 减少或审批通过宣称自我提升已得到证明。

规则、建议及索引可被修订、合并或废止；更正旧条目优先于追加近义条目。删除当前指导不抹除历史证据。复盘与知识记录仍受项目授权、来源标记和恢复后的人工核对边界约束。

### 8. 契约实施与审阅责任

- 候选/提案/关联复盘文档的精确状态、字段、授权 scope 与 API；关联文档已确定，不得建为看板执行状态。
- 适用范围的匹配、必需内容如何进入 context 签名、规则变化如何使活跃 context 失效。
- 审批与原件发布之间的版本校验、同一候选重复提交/并发审批及失败重试。
- action item 到 Ticket 的明确创建动作、恢复后如何防止重复创建；外部仓库内容如何确认已落实。
- 导出 schema、历史引用、归档/恢复、大小与数量限制，以及零产出最小事件。

上述模型以第03/05章同轮严格契约为准；DEV-19核对状态/授权/context和导出关系并落实实施责任，不重复悬置已有定义。真实运行行为仍须实现和验收，旧50个操作不等于已覆盖新增产品范围。

### 9. 关联文档与嵌套工作单元

复盘关联明确任务或看板，入口位于工作范围，记录唯一正文。平台项目文档根层索引引用来源：任务条目直达原卡复盘详情，看板条目直达对应看板详情；“根层”不是代码仓库物理根目录。不设 Retro 栏或状态，不移动任务。默认本项目授权历史可读，跨项目需明确授权；读取可用不等于已读取或建议已生效。

同一任务至多一个开放复盘，零产出只需最小回执；父卡可覆盖子树，不要求逐卡长报告。实际进度、归属、完成证据不变；新增改进票确认范围后建立在明确父卡，可能使祖先收口失效。审批、原件发布与效果仍分开；current Instructions 的 owner revision/hash 是核对入口，不让执行者从历史复盘猜当前要求。

### 10. References 与项目工具

References 是外部 documentation/resources、图片、模型、书籍等材料入口，保留来源、版本、用途、读取条件，默认引用而非自动托管/解析，不是另一知识规则库。批准改进依用途落实到 Instructions、Spec、Ticket 或仓库原件。

项目 Skills/MCP manifest 固定期望来源/版本与必需/可选，各 session 开始/恢复及相关变化时读取最新清单，报告实际就绪；授权内尝试从可信来源获取指定版本，失败诚实列缺口，不等于升级所有工具到全局最新。必需未就绪阻止相关工作；MCP 个人账户认证与共享声明分离。

## 历史托管产品方向（已退役）

原件：[docs/14-hosted-product.md](docs/14-hosted-product.md)


状态：历史上下文，0.14 / 2026-12-01。下文整体为0.11–0.13的原始历史记录，不再具有当前规范效力。公开注册、免费托管与自行部署双路径已被[ADR-0008](docs/adr/0008-local-app-and-session-continuation.md)的本地双击安装与嵌入 Codex 决定替代；当前需求以[第15章](docs/15-collaboration-mvp.md)、[PRD](docs/01-prd.md)和[验收](docs/08-acceptance.md)为准。MIT、来源/授权/数据隔离原则仍由当前章重新规定。旧 FR-080至FR-087/FR-090及对应AT保留ID，在0.14 DRAFT修订为本地含义；不得据历史段落恢复托管前置或宣称已通过验收。

---

## 开源与公开注册的个人 AI 协作服务

状态：0.13，2026-11-30。当前产品体验原件见[第15章](docs/15-collaboration-mvp.md)。延续0.11公开服务方向，补充已确认的MIT开源与MVP边界。替代旧版“整个平台仅一个 owner、一个 workspace、仅私有访问且不开放注册”的范围。知识与复盘原则继续采用[第13章](docs/13-knowledge-retrospective.md)；实现前先完成[DEV-20](docs/tickets/dev-20.md)的托管契约设计。

### 1. 第一阶段

部署为他人可使用的网站，直接开放自助注册，不以邀请作为注册条件。首批服务对象是用多个 AI 工具开发项目的个人；每个人管理自己的私有工作空间与 AI。暂不加入团队成员、邀请协作者、共享审批权或复杂角色；团队能力依据后续反馈另行立项。

平台仍由用户手动交任务和发起复盘，外部 AI 执行。公网服务不增加模型托管、自动调度、自动执行代码或部署项目的权限。此处确认的是产品交付方向，具体主机、域名和部署执行仍需单独落实。

### 2. 开源作品定位与免费托管

初期以免费使用为主，新用户完成核心流程无需购买套餐。不以付费、邀请、绑定支付方式作为首次使用门槛。

盈利非当前主要目标，项目是作者探索AI开发、交付公开作品的实践。未来套餐仅保留普通扩展边界，不驱动首版，不建设支付/订阅系统；价格、额度、计费与上线时间均未定。托管资源限制发布前说明，免费不等于无限资源。

### 3. 所有权与隔离

服务可有多个用户及多个个人工作空间，每个空间第一阶段只有一个人类 owner。用户的项目、Spec、知识、复盘、执行、凭据及导出默认私有。用户明确指令、知识提案审批和规则适用范围均在相应工作空间内；其他用户的内容不成为本空间经验。

owner是个人空间的业务管理者。服务运营者承担部署、备份和运行职责，两种身份不能混作全局业务owner；运维访问的具体授权、审计及数据处理方式仍待设计，不默认授予运营者普通用户API的全局读取能力。

所有对象读取/写入、列表/搜索、活动cursor、context缓存、幂等记录、agent token、引用、导出与恢复均须验证所属空间。服务端从已验证身份与授权得到空间范围，不信任客户端自报的owner或workspace。跨空间对象不得仅因知道UUID或项目key而可访问。

项目key在空间内唯一且不可改；不同用户可各自使用RP4。ticket key、项目深链和仓库别名在正确空间内解析。URL是否显式包含workspace及具体键约束由DEV-20定案，旧/p/RP4示意不能作为跨空间路由契约。

### 4. 自助使用路径

用户注册并登录，得到自己的个人空间；创建项目、登记AI与受限凭据、准备Spec/ticket、手动交给AI、查看成果，后续按需复用已确认知识。初次引导与失败恢复应能由用户独立完成，复制给AI的文本仍不含秘密。

注册凭证方式、验证与账号恢复、重复注册/中断重试、首个空间创建的事务行为尚未选择。自助注册不依赖人工邀请，也不意味着缺少身份验证或滥用防护。未登录可见的注册入口与已授权业务数据分开；不添加公开项目或跨用户知识共享。

### 5. 运行与数据恢复

公开服务须有明确的注册/认证/请求限额及滥用处置、健康与备份检查；具体方案与容量在DEV-20评审。原10个项目/5个agent性能数据集属于旧私有基线，不能据此承诺全服务容量。账号、空间及服务层的容量/限制不能混为项目内对象上限或套餐价格。

个人导出只包含其有权访问的空间；用户级逻辑导入不能影响其他空间。服务数据库备份可能包含多个用户，恢复流程须区分单空间与全服务操作；不能恢复一个用户时清空其他用户、全局撤销所有会话或复用历史身份取得他人权限。

用户关闭账号、数据保留/清除、运营者访问与审计等政策及其技术行为需在公开发布前明确。旧“业务对象只归档”的要求不能替代账号生命周期设计。本轮不擅定保留期限、地区或合规承诺。

### 6. 契约与实施缺口

新增FR-080至FR-087、AT-044至AT-051用于追踪上述范围。旧50项API、单owner初始化与schema_version=1恢复方案尚未完成多空间改造，不能直接作为公网多用户实现契约。

DEV-20先明确身份/注册/恢复、空间归属、约束及路由、全路径授权、agent范围、缓存/幂等/事件、导入导出/备份、容量/滥用与账号生命周期，并补严格API、示例和后续实现票。与DEV-19对知识/复盘/上下文范围对齐，不自动确定RLS、独库或其他隔离技术，不把只加workspace_id当作隔离完成。

自助注册与跨空间隔离通过实际验收，且上述发布前缺口得到处理后，才可宣称公开个人服务可用。团队、付费及自主编排均有各自范围，不在基础票中顺手实现。

### 7. MIT、GitHub与自行部署

用户选择MIT开源，公开完整项目核心代码到GitHub；官网提供MIT说明、真实GitHub链接和自行部署入口。权利与声明要求以[MIT原文](https://opensource.org/license/mit)为准；用户项目、知识、证据和凭据仍属私有，不因软件开源公开。

版权署名、年份、第一方适用范围、第三方许可清单及正式仓库/官网地址发布前补齐。当前是许可与交付选择，尚未创建完整署名LICENSE或实际发布仓库，不虚构版权主体或链接，不将依赖及品牌素材一概重新许可。

托管与自行部署使用同源公开核心，基础协作及轻量知识审批不依赖官方账号、官方许可服务器或商业授权。自行部署提供安装/配置、初始化/迁移、用户接入、启动/健康检查、升级和备份恢复说明，以及无秘密配置示例；干净环境实际验证后才标可用。

官方托管继续直接自助注册；自行部署的首用户初始化与注册开放配置由DEV-20确定，不自动要求部署者向公网开放，也不强制将数据交给官方服务。

### 8. MVP与后续迭代

用户确认先交付基础闭环，并明确选择轻量知识审批进入MVP：

- 官方网站自助注册、登录和个人私有空间，无团队成员与复杂角色。
- AI 在用户指导和项目授权内维护 Spec、创建/拆分嵌套 Ticket、明确认领叶子任务；用户无须重复建卡或网页预先指派。
- AI读取相关上下文、核对源码与依赖，显式开始、上报进展/阻塞、按证据完成；保留版本、执行归属及并发保护。
- 项目与每卡子看板均为 To do / In progress / Done / Retro；支持卡内建卡、逐层导航、父卡进度聚合及显式收口，显示负责 session、最近报告、待讨论、成果来源和未验证部分。
- 手动 retrospective 属于 MVP：外部用户发起、AI 直接记录，复用任务/子树证据，允许零产出和后续改进草案。
- 轻量知识收件箱：候选带来源与范围，owner确认事实/建议/规则；支持拒绝、修订和撤下旧指导，批准与原件落实分开，无有用候选无需提交。
- MIT开源发布、官网GitHub入口、自行部署及必要运行/备份说明。

轻量知识按明确范围和引用使用，不依赖自动语义检索、自动去重或复杂审批角色；相关字段/版本/权限由DEV-19/20契约化，不以轻量为由让未批准经验生效。

0.13用户明确将手动复盘发起、结果及改进处理（FR-075至FR-077）纳入MVP；不建设完整多阶段分析系统。零产出、知识减法及审批/落实分离继续有效。高级合并界面、自动相关性、效果分析、团队和自主编排留后续。

先内部日常试用再完成公开发布准备；公开注册/隔离、MIT及自行部署方向不取消。其余原需求由DEV-19/20按MVP重新分配：复杂筛选、自助全量逻辑导入等建议后续，具体拆分未定，不擅自删除FR。MVP保留必要证据、隔离、版本保护及运行恢复；需求全集不等于首版必须一次完成。

## PRD：本地多 witchup MVP

原件：[docs/15-collaboration-mvp.md](docs/15-collaboration-mvp.md)


版本：0.4；资料包：0.14 DRAFT；日期：2026-12-01。正式开发前同步后的产品原件。产品选择已确认，严格契约、实现和验收分别受开发票门槛约束；本轮不宣称应用已实现或软件测试通过。当前高保真原型只在页面内存中模拟操作，刷新重置，不是本地产品/真实Codex的实现证据。

### Overview｜问题、用户与选择

一位人类 owner 同时指导3–5个AI session，当前要求、范围、决定、归属和成果分散。工作台提供共享授权项目上下文与协作记录，减少重复转述，同时让用户找到待介入事项和继续原工作。任务完成、外部轮次结束、人工确认、合并及部署是不同事实。

用户确认采用本地可安装应用，双击安装包/双击启动为主路径，应用自动启动本地服务并打开工作台。嵌入 Codex 对话优先；无需托管注册、支付或服务器部署。模型服务仍可能需要网络和独立provider账号，不宣称离线模型。MIT/真实公开GitHub继续保留；第14章及托管ADR仅为退役历史。

首页先是Projects卡片；创建后留首页，点击才进入空的 To do / In progress / Done。卡可递归建子卡；父卡聚合但须独立验收收口。Retro关联任务或看板，根层文档索引直达唯一记录，不是状态或第四列，零产出有效。

### Goals & Success Metrics｜目标与边界

用户能在60秒内找到预设问题、负责session、证据与下一步（待实际走查的目标）。同票并发只一方认领；旧执行和过期context不能完成；不同目录核对同仓库与可取得成果。决定保存后可发回原session，失败和重启不丢失，不能错误更换负责人或假称送达。

不自主找票、定时唤醒或连续调度模型，不含团队、支付体系、任意聊天接管、自动Git合并/部署、任意文件读取或远程终端。用户明确发送决定或对话输入可启动/steer真实轮次，这属于本轮既定能力。

### Functional Requirements｜保留的MVP要求

稳定FR与AT原件为[PRD](docs/01-prd.md)和[验收矩阵](docs/08-acceptance.md)。MVP-FR-01至28保留追踪，下表在0.14更新本地/三栏/关联复盘含义；新增FR-104至FR-116一对一对应AT-068至AT-080。

| ID | 产品要求 |
|---|---|
| MVP-FR-01 | owner 配置本地私有空间、项目与受限凭据；初始化授权只允许明确空间建立项目，项目grant不自动扩展。无需托管注册；本地owner授权与provider登录分开，复制文本无秘密。 |
| MVP-FR-02 | 获项目规划权限的 AI 可建立/修订/发布 Spec、创建/拆分/编辑 Ticket、维护依赖与模块，无逐卡人工确认步骤。每次变更记录 session、来源摘要、理由和版本；任务具备范围及稳定验收条目后才可执行。拆票保留父/来源关系，不静默取消或完成原票。 |
| MVP-FR-03 | instruction 区分工具 agent 与本次协作 session；同一工具开启多个对话时仍有不同 session ID。session 是协作身份，不是登录会话；身份由授权凭据绑定，不能冒充他人。平台不定时唤醒 session，也不自动发下一票。 |
| MVP-FR-04 | AI 在用户当前指导及项目授权范围内选择明确 ticket 并原子认领/开始；不要求 owner 先到网页指派。一个 ticket 只有一个活跃 execution，并绑定 session；并发失败返回占用者与状态，不自动另领票。无目标或范围不清时仅列候选并回到外部对话确认。 |
| MVP-FR-05 | 开工 context 返回完整验收、必要约束、当前 Spec/instruction、直接依赖成果、相关有效决定和规则、当前执行归属；历史按需读取。支持按 cursor 读项目变化，超限明确拒绝并提示拆分，不能截断必读要求。 |
| MVP-FR-06 | session 在开工、使用依赖成果/改共享接口前、恢复/交接后及完成前读取当前变化；定义、有效规则、关联 Spec 或依赖成果变化使相应 context 失效。过期定义写入及完成拒绝；progress可追加但标旧上下文，保留输入；重新核对并 ack 后才可完成。平台保证 API 可发现变化，不承诺外部 AI 未读取时已知变化。 |
| MVP-FR-07 | 执行者追加已做、下一步、判断及依据、不确定性、阻塞、所需帮助/待讨论项；支持不与 blocked 状态绑定的待讨论标记。网页显示最近工作上报及来源；工作报告陈旧与运行连接异常分别提示。未接入运行事件时，30 分钟未报告仅提示进度待确认；已接入时另展示真实事件，不用无报告推断已停止。不自动释放 execution，不要求模型心跳或完整对话日志。 |
| MVP-FR-08 | 各 session 可读同一授权项目中的其他 session 记录、依赖和改动范围。相同工作位置禁止并行执行，重叠资源范围显示冲突提醒；不同目录仍须核对公共接口和依赖。不宣称能锁住外部文件系统。 |
| MVP-FR-09 | 当前执行者可停止自身执行或提交交接并释放票；接手者重新认领和核对来源。其他 session 不可抢占活跃执行，owner 可强制停止/转交。交接包含成果位置、版本、未提交改动、验证、未做与下一步；旧 execution 不再有写权限，平台停止不等于停止外部进程；反过来，观测到外部本轮中断也不自动终止平台 execution、释放负责人或转回待办，需明确恢复/交接动作。 |
| MVP-FR-10 | 完成是验收、当前上下文、归属、依赖和成果证据校验后的原子操作。code 票记录仓库、基线/结果 commit 与测试证据，general 票记录可验收结果；Done 默认本票工作完成，人工验收、合并和部署分别标记来源。重试不重复完成。 |
| MVP-FR-11 | AI 可同步外部对话中的明确工作决定，记录结论、理由摘要、影响范围、来源引用或用户指令摘要及被替代版本。缺少外部聊天链接时允许人工提供的摘要，不伪造链接；假设、建议与用户已确认决定分开，不能借记录决定扩大 grant 或修改共同 instruction。 |
| MVP-FR-12 | Projects卡片首页，创建后留在首页、点击进入项目空三栏；详情区分任务进度、session、运行来源/时间、工作上报、阻塞/问题、依赖与成果。深链稳定，保存失败保留输入；后代关注沿祖先汇总并直达原卡，手机数量不混算。 |
| MVP-FR-13 | 用户在外部对话明确指定工作单元并要求复盘后，获授权 AI 可经 API 创建手动复盘记录，读取已有执行/决定/证据并回写结果；不要求用户再到网页点一次创建。记录工作范围、发起指令摘要、关联来源，普通收尾、压缩或定时事件不自动发起。 |
| MVP-FR-14 | 复盘内容区分观察、原因假设、证据和建议；缺材料标未知。无有用改进时只追加最小“已复盘、无候选”回执，不强制空长文、知识或任务。相同请求重试不重复创建记录/候选，相关 session 和用户可查看授权范围内结果。 |
| MVP-FR-15 | 有用复盘结果可成为知识候选或改进任务草案，保留复盘来源。知识由 owner 分类为事实/建议/规则并审批，AI 不自批；批准与有效原件落实分开。改进任务经用户确认范围后可由 AI 建立并执行，批准不标 Done；无确认时保留草案，不自行扩大执行范围。 |
| MVP-FR-16 | owner 发布/撤下共同 instruction 及有效知识规则；支持修订、合并、简化/废止并保留历史。普通 Spec/Ticket 的授权 AI 编辑与全项目规则发布分开，AI 不能用 Spec 或决定绕过长期规则审批。有效规则按范围进入 context，废止版本不再进入新 context。 |
| MVP-FR-17 | 所有读写、变化/context、缓存、幂等、导出恢复按已验证本地空间与项目授权；session仅共享共同获授权项目。撤销token后新请求立即拒绝，历史身份不因恢复获得权限。 |
| MVP-FR-18 | 提供无秘密导出、本地备份及恢复演练；层级、Spec、决定、session、复盘及来源关系完整。刷新/退出重开/升级保持草稿、背景及未送达决定；导入预检与空目标事务恢复不自动合并，恢复active停用，外部动作不自动重发。 |
| MVP-FR-19 | 双击安装包和入口为主路径，自动启动本地服务并打开工作台，不要求终端部署、官方注册或支付。发布前验证回环鉴权/Origin、授权目录、凭据隔离、更新/回退、卸载保留/清理；MIT署名、真实GitHub/安装包及第三方声明齐全。 |
| MVP-FR-20 | 每张 Ticket 可直接拥有子 Ticket；点击卡可进入该卡详情及子看板，用户或具规划权限的 AI 可建子卡，子卡也可继续嵌套。子卡只有一个父卡、与父卡同项目；稳定 ID/URL 不因嵌套而改变，禁止自引用、成环和跨项目挂载。首版建议卡深度上限 8（顶层卡为第 1 层，不与可选 Node 深度混算），超限明确拒绝。 |
| MVP-FR-21 | 项目看板只显示当前范围顶层卡，卡内只显示直接子卡；聚合查找后代按ID去重并带祖先路径。统一 To do / In progress / Done 三栏；待整理折叠、取消在历史，阻塞是标记。Retro不是列或状态；展示不能绕过认领、验收或授权。 |
| MVP-FR-22 | 未拆分卡按叶子票执行；建立第一个有效子卡后成为聚合父卡，保留自身范围/验收及历史，不再直接认领执行，子卡可由不同 session 并行推进。若父卡已有 active execution，只有当前执行者或 owner 可通过显式“停止并拆分”事务结束旧执行、递增 epoch 并建子卡；失败全部回滚。 |
| MVP-FR-23 | 父卡汇总有效后代叶子票的完成数、活跃 session、阻塞和待讨论；父卡与子卡不重复计入工作完成率。全部有效子卡完成仅表示可收口，授权 AI 或 owner 仍须显式提交父卡验收及来源证据才可 Done；父卡收口不伪造自身代码 execution。未完子卡存在时不可完成父卡；全取消/全归档不显示 100%，由用户明确取消、补工作或处理范围。 |
| MVP-FR-24 | 复盘是任务/看板关联唯一文档，原范围发起，项目文档根层索引直达来源详情，不复制正文，不写代码仓库物理根目录。不改任务状态/owner，可覆盖子树，零产出有效；同任务至多一个开放复盘，历史保留。本项目历史授权内可读，跨项目明确授权。 |
| MVP-FR-25 | 父/子关系变化保留审计、定义版本及旧路径来源，检查目标父卡及祖先归属、层级与依赖，不允许祖先/后代互为执行依赖。活跃执行涉及的移动/归档禁止，须先停止/交接。子卡重开、加入新工作或恢复有效未完成卡使已 Done 祖先的当前收口失效并退出 Done，历史完成记录保留、显示原因，需重新核对/收口；不自动启动任何执行。 |
| MVP-FR-26 | 任务生命周期、session 当前运行状态、等待/阻塞原因独立表达。In progress 只说明已开始且未完成，不能表示模型正在持续执行。展示运行事件来源及观察时间；暂停、用户中断、等待用户、依赖阻塞及未知均有可辨识文案，用户等待原因由明确上报确定，不能仅从 idle 猜测。 |
| MVP-FR-27 | 首个嵌入对话与运行接入工具为Codex。绑定平台session、provider thread/turn、execution及授权目录；应用管理与外部导入分开。App Server历史/输入/审批/事件及真实深链按能力验证，hooks只能观察，不替代发送通道。完整私聊不自动纳入共享日志/导出。 |
| MVP-FR-28 | 重复/延迟/乱序事件不能覆盖较新轮次状态；旧 session/轮次事件不能改变接手者状态。连接断开、进程崩溃或缺终止事件时显示执行情况未知，不以静默超时证明停止。正常结束/中断/失败均不等于任务 Done；观测事件不自动释放归属、交接、重试或唤醒 AI。未支持工具标注手动/有限接入，不伪称所有工具实时可监控。 |

### User Experience｜当前核心路径

```text
双击安装/启动 → Projects → 创建Project卡（留首页） → 点击项目
  → To do | In progress | Done → 叶子卡/递归子看板
  → 原Codex对话提问 → 仅保存决定 / 保存并交回同session
  → 证据完成叶子 → 父卡显式验收收口
任务/看板详情 → 关联复盘 → 项目文档根层索引直达原范围
```

桌面叶子详情侧面板，父卡全页直接子板，窄屏全页；会话打开在侧面板或独立窄屏视图，避免两个大模态叠加。卡片保留问题、成果一句话、session快捷入口、独立运行标签与最后可信时间，完整证据放详情。手机三状态及关注文本/数量可用。

项目关注覆盖授权任务树，后代命中沿祖先显示数量与直达列表，按卡ID去重；祖先只是承载，不多算一张问题。列数、过滤命中与有效叶子进度各有口径；取消/归档排除，零分母不写100%。

#### 原会话决定续接

“保存并交回”保持原owner、execution、epoch、进度及绑定thread；换人交接仍是明确释放/新认领流程，不能混用。决定先带来源/版本持久保存，再记录handback ID、thread/turn/request及投递状态：已保存未发送 → 发送中 → 接口接受 / 失败 / 结果待核对。接受仅表示收件，不证明理解、遵守或任务Done。已保存未送达必须留队列，断线/重开不丢；未知结果先对账，不假定provider和本地有相同幂等保证。

发送前校验当前归属、thread、授权目录、最新Instructions/Spec及相关问题。空闲turn/start；busy按用户明确选择steer（expectedTurnId匹配）或等待空闲，不自动挑下一票。审批和待输入响应原request ID。thread须单写者协调，不能抢写桌面客户端。链接、历史、输入、审批各单独报告能力，只有链接时复制继续说明；不猜codex深链，不以thread/resume接口证明能接管任意桌面聊天。

#### 权威原件与项目环境

Instructions是平台owner发布的revision/hash，执行者开工、恢复、相关变化及完成前核对；Spec承载当前目标/范围/交付/验收，支持外部文档导入草稿、差异审阅与发布。决定进入对应原件/任务变更记录，不建竞争正文。References记录文档、模型、图片、书籍等来源、版本、用途、读取条件，默认引用，不自动抓取/解析，也不是当前规则。

项目Skills/MCP manifest记录可信来源、固定要求版本/修订、用途、必需/可选与适用adapter；各session开始/恢复先读最新清单，报告实际版本和ready/missing/mismatch/auth_required/unsupported，在已有授权内尝试从可信来源下载/同步指定版本，不强制全局最新版。缺必需项阻止相关工作虚报可执行。MCP账户授权/秘密独立保存，不传播到共享正文。

复盘默认授权读取本项目历史，跨项目需明确授权。可读不等于已读，批准经验不自动生效，按用途落实Instructions/Spec/任务/仓库原件。来源、观察、原因假设和建议分开；不采集模型内部思维。

#### 视觉、语言与持久性

遵守当前根DESIGN.md：照片背景、稳定可读瓷白卡片、SF Mono本地优先/DM Mono fallback，不打包Apple字体。Unsplash精选保留署名，支持受限本地图片上传、shade和Apply/Cancel；照片选择、附件和shade按项目持久保存。zh/en覆盖UI/错误/首次使用，切换保留草稿、来源原文及AI输出。390px、44px目标、键盘焦点/关闭返回、减少动态与不同照片下可读性为验收要求。

刷新、退出重开、更新保留项目/草稿/会话绑定/必要历史/背景及待送达决定。安装文件和数据分离，更新迁移可恢复，卸载明确保留/清理。导入先预检版本、完整性、引用与大小，空目标事务写入，不自动合并；恢复停用active，不自动重发外部动作。备份包含实际恢复演练，不能用导出按钮代替。

### Technical Considerations｜工程边界和守卫

现有TypeScript/PostgreSQL/Fastify基础与50项旧API只是已有工程基线，不能视为已完成本地迁移。本地默认 SQLite；现有 PostgreSQL 迁移机制、安装壳/分发、支持系统/版本及更新实现须契约定案；产品的双击安装与嵌入Codex不再是开放选择。首版不默认开放LAN；本地服务仅回环，浏览器通道有会话鉴权和Origin校验，授权目录约束文件访问，长期provider凭据不进入浏览器共享正文、复制文本、日志或备份。

从首个可用切片保留：一票一active、共享目录互斥、ETag/version、不覆盖冲突草稿、assignment_epoch、撤销token即时拒绝、幂等请求、事务内事件/证据/完成、context_ack后事务重查、依赖/仓库/证据门槛。progress可在旧context追加并标记，过期完成必须拒绝。父卡不伪造代码execution；活跃拆分全有或全无，子卡变化使祖先收口失效。旧成功幂等回执只读重放，不能复活旧执行。

运行事件绑定平台session/provider thread/turn/execution，去重并处理乱序，旧轮次不可覆盖新状态或接手者。失联显示未知与最后可信时间，不自动Done、释放、转交或重发。

#### Codex依据与验证边界

2026-12-01接口核查见根目录 docs/2026-12-01-local-session-design.md：App Server具备历史/输入/审批/流式事件，SDK不是可直接嵌入的聊天UI，hooks是观察通道。已有只读接口/模拟探针不能代替真实端到端：应用管理thread必须验证发问 → 保存决定并回同thread → 消息/轮次 → 断线对账与重连。桌面已有thread导入和原应用指定聊天打开另有独立验证，不以应用管理thread成功推断桌面互通。

### Agent Execution Contract｜开发和验证责任

用户最新明确决定优先于旧草稿；当前PRD/UX/领域/API/验收和票应一致。缺契约先补，不能客户端绕权限；各票draft/ready以机器索引和自身依赖为准，独立契约与适配实验可先行。范围内工程默认由执行者提案并记录，不重复询问已确认方向。

| 要求 | 验证方式 | 验证者 |
|---|---|---|
| MVP-FR-01 | 本地初始化grant、owner与provider分离、无秘密接入及撤销；AT-044,AT-047,AT-049 | 实施 agent；owner |
| MVP-FR-02 | AI API 建 Spec/拆票/修订，来源/版本与验收完整，重试不重复 | 实施 agent；owner 对照原约定 |
| MVP-FR-03 | 同工具同凭据两个 session 身份独立，冒充拒绝 | 实施 agent |
| MVP-FR-04 | 5 客户端争同票仅一方成功，失败不产生其他执行 | 实施 agent |
| MVP-FR-05 | 必读内容完整、按需展开、跨权限读取及超限拒绝 | 实施 agent |
| MVP-FR-06 | 各类相关变更、ack 后再变更、旧写入与过期完成拒绝 | 实施 agent |
| MVP-FR-07 | 进展/待讨论/阻塞网页走查，过期提示不释放执行 | 实施 agent；owner |
| MVP-FR-08 | 授权 session 相互读取，同目录拒绝、范围重叠提示 | 实施 agent |
| MVP-FR-09 | 自身释放、他人抢占拒绝、owner 转交和旧执行回写拒绝 | 实施 agent |
| MVP-FR-10 | code/general 完成、缺证据拒绝、幂等重放与独立确认 | 实施 agent；owner 抽查成果 |
| MVP-FR-11 | 决定修订/来源/假设标签、失效范围及不能扩权 | 实施 agent；owner 语义审阅 |
| MVP-FR-12 | 项目卡/三栏/深链/保留草稿和跨层关注；AT-068,AT-077 | 实施 agent；owner |
| MVP-FR-13 | 外部指令创建复盘、不需网页二次创建，无指令不自动发起 | 实施 agent；owner |
| MVP-FR-14 | 有结果/材料不足/零产出、重复回写及范围访问 | 实施 agent；owner 内容审阅 |
| MVP-FR-15 | 候选不能自批、任务草案转执行需确认、批准不等于落实 | 实施 agent；owner |
| MVP-FR-16 | 发布权限、原件待落实、修订/废止与 context 失效 | 实施 agent；owner |
| MVP-FR-17 | 本地跨项目grant、缓存/cursor/幂等/导出越权；AT-046,AT-047 | 实施 agent；owner |
| MVP-FR-18 | 刷新/重开/升级、无秘密导出及恢复、未送达决定对账；AT-032,AT-067,AT-078 | 实施 agent；owner |
| MVP-FR-19 | 干净机器双击安装/更新/卸载及MIT/真实入口；AT-051至AT-054,AT-069,AT-079 | 实施 agent；owner |
| MVP-FR-20 | 建子卡/孙卡、稳定深链、越权/环/超深拒绝 | 实施 agent；owner 导航走查 |
| MVP-FR-21 | 三栏、直接子卡与聚合去重、阻塞/草稿/取消；AT-057 | 实施 agent；owner |
| MVP-FR-22 | 活跃父卡停止并拆分事务、旧执行拒绝、父子执行互斥 | 实施 agent |
| MVP-FR-23 | 叶子计数、全子卡完成后的显式收口、缺验收/未完子卡拒绝 | 实施 agent；owner |
| MVP-FR-24 | 任务/看板来源详情、根层索引唯一记录及零产出；AT-060,AT-066 | 实施 agent；owner |
| MVP-FR-25 | 移动/归档限制、祖先依赖拒绝、子卡重开/新增/恢复令祖先收口失效 | 实施 agent |
| MVP-FR-26 | 同一 In progress 下运行/暂停/等待/阻塞/未知的原型走查；来源及时间可见，idle 不推断原因 | 设计 agent；owner；实现阶段补行为验证 |
| MVP-FR-27 | 真实Codex绑定、历史/发送/审批、单写者和未绑定事件拒绝；AT-070至AT-072，发布前补实测 | 实施 agent；owner |
| MVP-FR-28 | 重复/乱序/旧轮次/接手后事件、断网重连及缺终止事件；不自动 Done、释放归属或唤醒 | 实施 agent；owner 抽查异常场景 |

新增FR-104至FR-116分别以AT-068至AT-080检验项目首页、双击生命周期、嵌入绑定、原owner投递、审批/busy/单写者、工具环境、References、双语、视觉、嵌套关注、本地恢复、回环凭据及开发/发布门槛。各自实现/验收责任由开发票索引明确。AT-080检查证据分层，不表示其他AT已经通过。

### Dependencies & Risks｜前置与真实未定项

DEV-19固定关联复盘、References/指令原件及改进审批；DEV-20固定本地身份/隔离、安装生命周期、session/规划授权、对话投递/审批、环境版本与恢复契约。受影响功能开发前同步严格schema/API/示例/票和迁移记录；发布前补真实adapter及安装包验证。数据和权限保护不可因内部试用延期。

真实未定工程项：首批平台/安装壳/签名与更新；SQLite迁移/目录/凭据存储；Codex支持版本、外部thread导入与单写者协调；manifest版本格式/可信来源及adapter能力；正式署名/仓库/安装包地址。托管域名、注册和计费不是本地开发前置。

主要风险是错误thread投递或抢写、保存后未送达丢失、未知结果重复动作、旧context完成、恢复重做现实动作、工具假ready及把原型当兼容证据；对应守卫和AT均须有实际证据，不能仅以设计审阅标通过。

### Timeline & Milestones｜退出门槛

M0：0.14规格/严格契约/票与支持矩阵一致；M1：双击安装启动到持久化叶子完成；M2：真实Codex同thread决定续接、审批、busy及断线恢复；M3：3–5session、递归父收口、关联复盘、环境/双语/移动体验及恢复；M4：安装/更新/卸载、安全、MIT/真实源码与安装包公开交付。详见[路线图](docs/09-roadmap.md)。当前不执行这些软件验证或发布。

### Revision History｜草稿迁移

| 版本 | 日期 | 变化 |
|---|---|---|
| 0.4 / 0.14 | 2026-12-01 | 全文替换活跃托管/四栏/禁止显式模型发送方向；本地双击安装、嵌入Codex、原owner续接与队列恢复；Instructions/Spec/References/环境、zh/en/照片与手机；保留稳定FR/AT和28个MVP-FR，旧DRAFT FR-080至087/090等改为本地语义，新增FR-104至116/AT-068至080，不继承测试通过状态 |
| 0.3 / 0.13 | 2026-11-30 | 历史：人与AI共用看板、运行/等待分离、Codex事件方向；当前相关要求由0.14修订 |
| 0.2 | 2026-11-30 | 历史：递归卡与父收口；原四栏/Retro展示已被ADR-0006替代 |

## 当前实施进度

原件：[docs/15-implementation-progress.md](docs/15-implementation-progress.md)


2026-12-08接收32张done，0张in_progress。剩余六票接收及用户明确豁免见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。以下2026-12-07状态保留为历史。

当前状态（2026-12-07，用户最终关闭决定）：26 张 done、6 张 in_progress。其中 11 张由用户明确豁免剩余验收直接关闭；未执行的验收不改写为通过。剩余 DEV-14、17、18、21、26、32。本轮停止，不扩票、不加功能。下文早期计数和阶段进展保留为历史。

更新：2026-12-07，Europe/London。此页与票据机器索引同步；原始需求、依赖和验收责任不变。

用户已冻结整个项目全部ticket范围：不扩票、不新增票、不加功能。本轮仅完成现有改动的必要回归、证据收口和归档，随后停止；后续功能须有用户新的明确指令。见仓库docs/implementation-records/2026-12-07-scope-freeze-and-archive.md。

### 如何读进度

当前32张票：17张in_progress、0张planned、15张done。done包括DEV19/20文档接收与13张软件票的职责范围接收。没有批量关闭缺证据的票，也不以票数换算完成率。

区分三个层次：主体已实现、本地场景有证据、整票强制验收已关闭。前两项不等于第三项，更不等于可公开发布。现有本地证据保存在项目仓库的 experiments、docs/implementation-records 和自动化测试中；下表位置均相对于仓库根目录。

### 剩余工作估计

此前60%–70%为12月5日工程粗估，不继续当作当前实测完成率。当前以逐AT证据及具体缺口推进，详见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`。

当前已补真实Codex发送/续接/审批/问答/steer/单写者/崩溃及丢回执只读对账，DEV25已接收；真实完整候选安装、升级、回退、保数据卸载/重装已在本机隔离目录通过。DEV28两项保留次要反馈问题及代码完成枚举提交问题已修复；独立VM标准用户安装已实际通过；外部读屏、原生选择器、参考性能剩余差距、正式发布和用户试跑仍分别开放。安装态规模重开上限错误也已修复；本机首屏2567ms略超2500ms目标，保留差距。

前一阶段完整检查为393 API、143 Web、39 Desktop，类型/构建/139操作与298命名schema检查通过。本轮原生同步阶段414 API/146 Web/39 Desktop与142操作/302命名schema完整门禁已通过；随后图投影合并的最终门禁415 API/146 Web/39 Desktop与142接口/302命名schema全部通过；本轮不再扩展范围。180个既有核心/领域浏览器场景分别由19条成功命令执行；另DEV24的6个业务场景通过但临时文件清理超时，整命令不计pass。精确最终包、安装态6项代码/Git、6项界面及8项生命周期证据见experiments/dev-32/evidence。包内规范为构建时快照，随后追加的验收接收单单独归档，不改变包内实现。

### 每票实际状态

| 票据 | 状态 | 已取得的成果 | 尚未关闭 | 证据位置 |
|---|---|---|---|---|
| [DEV-01](docs/tickets/dev-01.md) | done | Projects首页、双项目隔离、真实重开与owner授权逐项接收 | 完整安装/界面/发布责任独立 | `docs/implementation-records/2026-12-07-foundation-scope-acceptance.md` |
| [DEV-02](docs/tickets/dev-02.md) | done | 分类树、嵌套结构、原子移动/归档与精确叶子聚合逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-domain-scope-acceptance.md` |
| [DEV-03](docs/tickets/dev-03.md) | done | 任务准备、并发依赖、规划授权及旧context完成门槛逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-domain-scope-acceptance.md` |
| [DEV-04](docs/tickets/dev-04.md) | done | Spec来源/修订/发布/引用逐项接收 | 其他票共享AT与发布仍独立开放 | `docs/implementation-records/2026-12-07-dev04-acceptance.md` |
| [DEV-05](docs/tickets/dev-05.md) | done | Instructions规范hash、owner发布、不可变历史与逐session核对逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-domain-scope-acceptance.md` |
| [DEV-06](docs/tickets/dev-06.md) | done | token/grant与三个session并发工作身份隔离逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-execution-scope-acceptance.md` |
| [DEV-07](docs/tickets/dev-07.md) | done | 上下文快照、版本核对与按需读取已实现 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `docs/implementation-records/2026-12-02-authority-document-pages.md` |
| [DEV-08](docs/tickets/dev-08.md) | done | 原子认领/开始、目录互斥、工具就绪门槛与拆分逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-execution-scope-acceptance.md` |
| [DEV-09](docs/tickets/dev-09.md) | done | 进展时间/来源、阻塞恢复、显式停止与交接逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-execution-scope-acceptance.md` |
| [DEV-10](docs/tickets/dev-10.md) | done | 原子完成、AC成果、显式父收口及重开失效逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-domain-scope-acceptance.md` |
| [DEV-11](docs/tickets/dev-11.md) | done | 精确commit来源、owner确认与审核拒绝原子重开逐项接收 | 共享AT其他责任、用户试跑和发布独立开放 | `docs/implementation-records/2026-12-07-domain-scope-acceptance.md` |
| [DEV-12](docs/tickets/dev-12.md) | done | 嵌套三栏、详情、冲突与手机流程主体已实现 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `docs/implementation-records/2026-12-02-board-scope-order.md` |
| [DEV-13](docs/tickets/dev-13.md) | done | 页面/版本/安全复制/真实ack显示逐项接收，12项本次浏览器通过 | 本票范围无待办；其他共享AT及发布仍由对应票接收 | `docs/implementation-records/2026-12-07-dev13-acceptance.md` |
| [DEV-14](docs/tickets/dev-14.md) | in_progress | 搜索、活动记录与游标同步已实现 | 参考硬件性能、真实运行观察联合验收与汇总待关闭 | `experiments/dev-14/README.md` |
| [DEV-15](docs/tickets/dev-15.md) | done | 导出与逻辑恢复已完成独立审查修复和本地阶段验证 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-15/README.md` |
| [DEV-16](docs/tickets/dev-16.md) | done | 一致备份/隔离恢复及升级点显式归档/取回经独立审查修复接收；完整370 API/133 web/31 desktop通过 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-16/README.md` |
| [DEV-17](docs/tickets/dev-17.md) | in_progress | 历史同步幂等经独立审查及一次修复接收，15项专项与完整回归通过 | 整体验收仍未关闭；真实provider及安装/干净机由用户手动复核（not_run） | `experiments/dev-17/README.md` |
| [DEV-18](docs/tickets/dev-18.md) | in_progress | 中英安装/升级/恢复/卸载指南与独立标准用户安装子项已有证据 | 依赖整体验收、物理双击和用户试跑 | `AI-Collaboration-Board-Docs/docs/tickets/dev-18.md` |
| [DEV-19](docs/tickets/dev-19.md) | done | 0.14文档差异及FR/AT代码责任经独立复核接收，5项审计漏检已修复 | 仅文档接收；2项次要问题保留，软件AT由code票独立验收，历史同步幂等交DEV24/17 | `docs/implementation-records/2026-12-06-contract-baseline-audit.md` |
| [DEV-20](docs/tickets/dev-20.md) | done | 0.14文档差异及FR/AT代码责任经独立复核接收，5项审计漏检已修复 | 仅文档接收；2项次要问题保留，软件AT由code票独立验收，历史同步幂等交DEV24/17 | `docs/implementation-records/2026-12-06-contract-baseline-audit.md` |
| [DEV-21](docs/tickets/dev-21.md) | in_progress | 安装与桌面外壳有实际实验记录 | 干净 Windows 验证由用户选择跳过；不计为通过；生产分发验收仍未完成 | `experiments/dev-21/README.md` |
| [DEV-22](docs/tickets/dev-22.md) | done | 回环服务、目录/凭据安全及SQLite事务迁移逐项接收 | 完整安装/界面/发布责任独立 | `docs/implementation-records/2026-12-07-foundation-scope-acceptance.md` |
| [DEV-23](docs/tickets/dev-23.md) | done | Codex 协议兼容与单写者已有实验记录 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-23/README.md` |
| [DEV-24](docs/tickets/dev-24.md) | done | 内嵌对话、审批及事件的本地实现已具备 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-24/README.md` |
| [DEV-25](docs/tickets/dev-25.md) | done | 决定保存/原thread交回/重开恢复/防重复逐项接收 | 本票范围无待办；reply无采纳回执仍保持unknown | `docs/implementation-records/2026-12-07-dev25-acceptance.md` |
| [DEV-26](docs/tickets/dev-26.md) | in_progress | 逐项授权静态工具同步、只读对账、真实Skill/MCP及原ID刷新通过 | OAuth登录/凭据代理未实现；新候选安装/参考性能独立开放 | `docs/implementation-records/2026-12-07-native-tool-sync-acceptance.md` |
| [DEV-27](docs/tickets/dev-27.md) | done | 参考资料、附件和来源关联主体已实现 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-27/README.md` |
| [DEV-28](docs/tickets/dev-28.md) | done | 中英与无障碍本地阶段经独立审查及一轮实质修复接收，53项实际窗口与6项受控场景通过 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-28/README.md` |
| [DEV-29](docs/tickets/dev-29.md) | done | 跨层需关注筛选与手机直接处理主体已实现 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `experiments/dev-29/README.md` |
| [DEV-30](docs/tickets/dev-30.md) | done | 关联复盘、经验审批和落实已通过本地阶段审查 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `docs/implementation-records/2026-12-03-retrospective-candidates.md` |
| [DEV-31](docs/tickets/dev-31.md) | done | 摄影背景、遮罩和持久化已通过本地阶段审查 | 用户明确豁免剩余验收并关闭；不再追验，后续遇到问题再处理 | `docs/implementation-records/2026-12-04-persistent-backgrounds.md` |
| [DEV-32](docs/tickets/dev-32.md) | in_progress | Windows x64 候选构建、随包运行时/许可和按用户程序管理已有本地成果 | 随包Node权限、真实安装/升级/卸载/干净机、显式数据清理及发布仍未验收 | `experiments/dev-32/README.md` |

### 验收边界

用户选择跳过的干净Windows机器验证仍记为not_run；真实provider接收/审批/续接、人工SaveFileDialog操作、物理WAL备份和分发升级不由本地模拟或结构检查替代。各票保留其原始强制验收项，待输入、观察、结果及证据接收后才关闭。

用户于2026-12-06明确将真实provider联合验收、安装与干净机验证移交手动复核。Agent继续代码修复、受控验证及必要交付材料；相关结果保持not_run/user_manual_review，不能写为通过。完整边界见仓库根`docs/2026-12-06-manual-verification-handoff.md`。

2026-12-06本地可靠性阶段已接收：旧版加密备份先验证原版本再隔离迁移、草稿失败及并发新输入的保存屏障、干净源码构建顺序。无dist源码完整check345 API/133 web/18 desktop通过，保留4项次要问题。升级恢复点显式归档/私有点取回已另阶段接收；真实provider及安装/干净机不由此通过。归档位于仓库根`docs/implementation-records/2026-12-06-review-reliability-fixes.md`。


2026-12-07升级恢复点管理本地接收：显式归档保留、原密钥取回独立停用副本和明确打开/重试入口，经一次独立审查及一轮4项实质修复接收。源码d1679b5完整370 API/133 web/31 desktop及类型/构建/文档、10Python审计通过，保留3项次要问题。实际原生交互及用户手动分组仍not_run。独立试用快照已在自有临时数据上通过真实页面和重启持久化5项检查，供用户尽快开始迭代，详见仓库根docs/2026-12-07-preview-baseline.md；不代表安装版或整票完成。


2026-12-07用户已更新授权，由Agent接手真实provider与安装。专用设备授权后的真实发送、原thread续接、busy steer/错turn拒绝、原生审批/问答、防重复、单写者及真实丢回执后重开对账已取得证据；真实候选隔离安装、升级/回退、卸载保数据/配置、重装和专用数据清理已通过。具体范围和未执行项见仓库根docs/implementation-records/2026-12-07-independent-follow-through.md。历史manual-only记录保留为历史，不能据此停止当前授权工作。整票状态仍按逐项AT证据收口。

### 2026-12-07 逐AT验收索引与最终候选

32张票的167个票据AT关联项已建立机器可读索引，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`及同名Markdown。索引区分完整AT接收、历史局部证据和本次实际执行子场景；没有以测试套件通过批量关闭软件票。

最终本机完整检查375 API/138 Web/33 Desktop与类型/构建/138操作契约通过。最终候选安装后的随包Node浏览器6项与真实文件安装生命周期8项通过，后者记录精确清单hash及第一张任务ID。源码快照373文件与分发清单3066文件校验通过；候选仍未签名、未提交、未发布。精确身份见`experiments/dev-32/evidence/final-package-2026-12-07.json`。独立Windows评估VM尚在准备，不能提前算通过。

最新39d1d685候选在参考VM项目首屏1412ms/第二窗口1354ms，总读p9556ms/写26ms；冷启动12262ms与首次中文检索2188ms仍单独失败，继续诊断。新增只读结构索引无迁移，最终审查翻页竞争已取得实际浏览器RED/GREEN。详细子场景及精确包身份见根验收台账与性能记录。

后续有界映射候选实际VM项目/第二窗口1435/1327ms，首次中文检索487ms，总读p9538ms/写25ms，真实host8生命周期通过；完整原生冷启动10863ms仍留差距。指南修正候选只修正指南与源码副本，3079安装文件及6实际浏览器通过；可执行/安装器/依赖字节同一性已核对。最后ZIP再跑VM保持not_run；用户已选择本机未签名试用，VM助手已停止，当前无需UAC。公开发布暂缓。

### 独立收口续作

新增8张票逐项接收：DEV02/03/05/06/08/09/10/11。原子子树移动晚期故障回滚、精确3/6有效叶子、新增/恢复导致祖先收口失效、旧context完成拒绝及三个session同时工作均有明确实际断言；DEV08/09真实浏览器独立重跑6/10项通过。接收单见上表。当前已安装的本机试用仍为4dbd65f6旧候选，新代码未覆盖用户版本。冷启动新改动与剩余性能差距另记，不将主机样本当参考VM已通过。

基础职责另接收DEV01/22；当前15done/17in_progress。DEV01新进程实际浏览器19项、DEV15/16独立回归各9项通过；后两者的Windows原生文件对话框仍未接收，不因复核通过提前关闭。原生目录选择器进程可在桌面会话启动，但支持的自动化接口未返回可操作窗口；对照可见启动参数仍未得到可操作窗口，不能据此认定产品缺陷，专用任务已停止。

## DEV-19 复盘、经验与权威原件契约差异接收

原件：[docs/16-dev19-retrospective-contract-audit.md](docs/16-dev19-retrospective-contract-audit.md)


日期：2026-12-06。基线：0.14，137项操作、294个命名schema。状态：本阶段独立接收前的语义核对记录；DEV-19仍为in_progress。本报告核对规格与实施责任，不把文档审阅、fixture或结构检查写成软件AT通过。

输入：[PRD](docs/01-prd.md)、[领域模型](docs/03-domain-data.md)、[API契约](docs/05-api-contract.md)、[复盘要求](docs/13-knowledge-retrospective.md)、[验收矩阵](docs/08-acceptance.md)、[ADR-0006](docs/adr/0006-scoped-retrospective-documents.md)、[ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。历史ADR的原用户表述不改写；当前精确接口以0.14契约为准。

### 语义与差异表

下表代码、测试及实施记录均为仓库根相对位置。文档结论“已核对”表示该边界已有精确规格和可定位实施责任，不表示所有真实使用条件已验收。

| 编号 | 核对项与结论 | 规格、实施与负例证据 | 接收状态或后续责任 |
|---|---|---|---|
| D19-01 | Retro是关联文档，不是第四栏或执行状态；任务、根看板、分类看板各有明确scope | `Retrospective.scope`为ticket/board；`Ticket.board_column`仅todo/in_progress/done；`apps/api/src/local/retrospectives.ts::scope`区分ticket/node/board:root | 已核对；软件由DEV-30承担，不新增状态 |
| D19-02 | 同范围至多一个开放复盘，根索引引用同一记录和revision，不复制正文为第二原件 | `retrospective-schema.ts`的`retrospective_open_scope`唯一部分索引；创建事务拒绝`RETROSPECTIVE_OPEN`；列表使用无正文Summary并直达唯一id | 已核对；`retrospectives.test.ts`覆盖独立scope、唯一开放记录及body-free summary |
| D19-03 | 外部明确发起后可直接API创建/回写，不需要网页再建一次，也不自动唤醒模型 | `RetroCreate`要求scope、ticket_id、title、body、source_ids、user_instruction；来源由服务端actor/session生成，不接受客户端伪造provenance | 已核对；session上报保持`session_reported`，不伪称已验证人类指令；DEV-30负责实际路径 |
| D19-04 | 来源必须属于同项目和所选工作子树，父卡复盘可引用后代，根看板可引用本项目资料 | `retrospectives.ts::scope/sources`校验ticket/execution/completion/closure/decision/reference；外项目、伪造及无关来源拒绝 | 已核对；`source validation rejects unrelated/foreign/made-up evidence...`负例 |
| D19-05 | 零产出允许最小回执，不强制候选、action或长报告；未选择平台留存时不要求创建空文档 | `RetroCreate.body`允许空串；`RetroPatch`在recorded且body为空时要求非空receipt；有正文时不强制额外回执 | 已核对；`zero-output can close with a minimal receipt...`；不能把`receipt.minLength=0`误当成允许空正文且空回执结案 |
| D19-06 | 原报告与历史修订保留，记录后不改写；来源指令不是可任意PATCH的报告字段 | `RetroPatch`只允许title/body/source_ids/unknowns/state/receipt；recorded再次修改拒绝；`RetrospectiveRevision`保留record/provenance | 已核对；ETag冲突、不可变历史、归档及重试测试；无聊天关闭/压缩/定时触发 |
| D19-07 | AI可在当前授权内提案，不能借owner cookie自批；事实、建议、规则与改进不混为一个状态 | `CandidateCreate`绑定明确retro revision/proposal_key与来源哈希；提案需当前read及plan:write；review/implementation为owner动作 | 已核对；`candidates.test.ts`覆盖混合cookie/bearer、自批、过期授权、外项目与来源版本 |
| D19-08 | 批准不等于落实；规则只能落实到当前有效Instructions，不能用Spec或仓库自报绕过 | `CandidateReview.target`与分类约束；`CandidateImplementation`须核对当前发布revision/hash/摘录；仓库记录保持owner_reported，不能声称machine_verified | 语义已核对；三个候选写接口漏列幂等头、review/implementation漏列If-Match的机器声明由DEV-20在同阶段补齐，服务端已有command/match |
| D19-09 | 修订、合并、简化或废止先引用旧候选/版本；旧原件未移除时不伪称替代完成 | `change_type`、replaces的id/etag、superseded_by与不可变CandidateRevision；当前原件核对在落实时执行 | 已核对；替代版本陈旧、范围不符、仓库替代不支持仍可拒绝、旧指导移除的负例 |
| D19-10 | 改进经owner确认形成普通backlog Ticket；逻辑action_key与HTTP Idempotency-Key不同，批准/建票都不等于执行完成 | `RetroActionRequest`/`CandidateActionCreate`；同一事务建票、链接、事件与幂等；不同逻辑key不能偷领原链接 | 已核对；`retrospective-actions.test.ts`覆盖新HTTP key重试同逻辑动作、晚失败回滚、父卡收口失效和实际成果证明；DEV-30/08/11负责软件 |
| D19-11 | context给出必要原件/约束，经验按需读取；阅读/发送不隐式ack，不把全部历史注入每票 | `ContextSnapshot`与独立Instruction/Spec读取、显式ack；唯一平台Instructions原件，References仅资料入口 | 已核对；`context.test.ts`与`instructions.test.ts`；真实模型是否正确遵从当前指令仍由其真实集成验收承担 |
| D19-12 | 恢复保留复盘、候选、action链接、版本、历史作者及来源；权限和活跃执行不随历史恢复 | `ExportPayload`命名历史schema；`export-inventory.ts`明确列策略；恢复校验引用/哈希并停用活跃执行和会话、排除有效凭据/授权/重放能力 | 已核对；`export-contract.test.ts`、`imports.test.ts`、`import-review.test.ts`与DEV-15记录；真实灾备/安装/provider仍独立待验收 |

### 原文、发布和哈希边界

草稿、Spec导入原件及复盘历史原文按其原始内容保存，界面语言切换不统一换行、不改来源语言。Instructions/Spec的显式发布会按已有契约将发布正文规范为LF，发布revision的sha256覆盖该发布正文的确切UTF-8；导入原件另有原始/规范化摘要。Context签名则覆盖规定的递归排序紧凑JSON，不能把三种摘要混用。`instructions.ts`发布路径明确执行LF规范化，这不是本次文档复核新增的运行行为。

### DEV-19逐项责任映射

实现责任保持机器索引原有分配。下列软件AT均不因本报告而改成pass；已有局部测试仅作为对应边界证据。最终整体验收、实际provider、安装与使用试跑另由其责任票接收。

| FR / AT | 代码责任票 | 本次核对证据与尚未替代的验收 |
|---|---|---|
| FR-070 / AT-036 | DEV-07、DEV-30 | 完整必要context、按需引用、超限拒绝不截断；不等于所有真实任务的阅读效果 |
| FR-071 / AT-037 | DEV-07、DEV-30 | 唯一原件、来源和修订；不自动检查外部仓库所有说明 |
| FR-072 / AT-038 | DEV-07、DEV-30 | 当前用户指令/共同原件/历史经验分离，命令和失败原文保留；真实AI遵从与实际工具执行不由文档推断 |
| FR-073 / AT-039 | DEV-30 | owner审批、分类、当前发布证明；不把批准写为生效或效果已验证 |
| FR-074 / AT-040 | DEV-30 | 替代引用、旧版本追溯、当前原件移除校验；仓库替代能力不伪支持 |
| FR-075 / AT-041 | DEV-30 | 显式user_instruction来源及手动API；不采集外部聊天，不以定时/关闭自动触发 |
| FR-076 / AT-042 | DEV-30 | 最小回执及空正文条件；不强制提案/action/长报告 |
| FR-077 / AT-043 | DEV-30 | 普通票动作链接与明确成果证明；不自动执行或强制每票效果报告 |
| FR-096 / AT-060 | DEV-30 | scope、唯一索引、来源链接、三栏不变；实际入口见DEV-30及DEV-28窗口证据 |
| FR-101 / AT-065 | DEV-09、DEV-30 | 自报/事实/未知分层、来源与最近进展；60秒定位的真实用户试跑未由本报告计时或宣称通过，不采集内部思维 |
| FR-102 / AT-066 | DEV-30 | 外部API直接创建/回写、子树来源、零产出、候选及action去重；真实外部对话联合闭环仍有独立门槛 |

### 验证与接收边界

`tools/audit_contracts.py`是只读规格审计，检查命名/封闭形状、声明/责任和已知差异，不是JSON Schema实例验证器。其5组负例使用内存中的拟议修正规格，不代表当前缺口已经关闭。初始9项差异及其原基线哈希保存在`contracts/contract-audit-pre-reception.json`；候选声明在DEV-20步骤接收后才从实际审计中消失。

相关软件证据包括`apps/api/test/retrospectives.test.ts`、`retrospective-actions.test.ts`、`candidates.test.ts`、`context.test.ts`、`instructions.test.ts`、`export-contract.test.ts`，以及`experiments/dev-30/README.md`、`experiments/dev-15/README.md`和已归档的权威原件/恢复/中英窗口阶段。本步骤实际重跑上述6个测试文件，42/42通过，日志`tmp/contract-audit-dev19-focused-software.log`。最新通用代码门槛为326 API、125 web、18 desktop通过；它不自动使本票所列全部AT通过。

本步骤只作语义核对 checkpoint。DEV-19最终文档接收须待本阶段独立复核；DEV-07/09/15/30及整体验收票仍各自承担实现和实际环境责任。

### 最终文档接收（2026-12-06）

以上保留步骤checkpoint与初始差异语境。现经本阶段一次独立复核，5项实质审计漏检均经RED→GREEN修复，10组审计测试通过，当前CLI零文档错误。DEV-19/20仅文档责任接收为done；软件AT不随之通过。保留2项次要问题、全部裁决及真实环境限制见仓库根`docs/implementation-records/2026-12-06-contract-baseline-audit.md`，验证结果见[验证记录](contracts/contract-audit-verification.json)。

## DEV-20 本地域与API契约差异接收

原件：[docs/17-dev20-local-contract-audit.md](docs/17-dev20-local-contract-audit.md)


日期：2026-12-06。基线0.14；独立接收前checkpoint，DEV-20仍为in_progress。本报告接收规格差异和软件责任，不将文档校验写成软件验收。输入为[领域模型](docs/03-domain-data.md)、[API契约](docs/05-api-contract.md)、[验收矩阵](docs/08-acceptance.md)、[实施票索引](contracts/implementation-tickets.json)及[DEV-19语义表](docs/16-dev19-retrospective-contract-audit.md)。

### 差异及责任

| 编号 | 观察、处理与证据 | 接收边界 |
|---|---|---|
| D20-01 | README仍写91项；实际OpenAPI与文字路由表均为137。修正摘要为137，294个命名schema不变 | 无新增路由、请求/响应正文或迁移 |
| D20-02 | 公共文字错误地将provider reply归入session ETag。`conversation-native.ts`先查pending request并match其etag，网页同样使用request.etag | 文字改为provider request ETag，reply添加`x-etag-resource=provider_request`及说明；thread/turn/授权校验不变 |
| D20-03 | 候选create/review/implementation漏列Idempotency-Key；review/implementation漏列If-Match。`candidates.ts`已有command及match | 补现有公共header引用，不修改运行实现；候选不可自批和当前原件证明继续生效 |
| D20-04 | history/sync漏列Idempotency-Key；`conversation-native.ts`该路由直接respond/historySync.read，未走command | 补规范声明，保留公共幂等要求；运行差异以GAP20-HISTORY-KEY交DEV-24/17，见下节，不能计软件pass |
| D20-05 | 领域开头仍称PostgreSQL/仅健康服务，而已有SQLite模块及迁移 | 修正为当前技术和局部实现范围；安装、未来schema拒绝与真实升级仍须独立验收 |
| D20-06 | 所有当前84FR/80AT均有code票责任，文档票不能代替实现票 | 完整只读清单见[责任快照](contracts/contract-audit-responsibility.json)；审计从当前索引计算并拒绝只有文档责任的条目 |
| D20-07 | 命名请求与成功JSON、闭合对象、嵌套对象/数组和组合schema逐项遍历 | 137操作、294命名schema、361对象/属性约束出现位置；外层闭合的DependencyCheck同实例oneOf细化合法，子属性必须独立闭合；不等于通用JSON Schema验证器 |

### 本地边界走查

代码与测试位置均相对仓库根。表内是契约和局部证据入口，尚未执行的真实环境场景不由代码阅读推断通过。

| 范围 | 契约约束与实际证据入口 | 后续软件责任 |
|---|---|---|
| 身份/本地空间 | `LocalApp`、bootstrap/owner、Agent/token/grant命名形状；`local-app.test.ts`验证一次配对、cookie CSRF及owner能力；无云注册前置 | DEV-01/06/22；真实首次安装DEV-21/18 |
| SQLite/生命周期 | 事务、版本迁移与未来schema拒绝；`store.test.ts`、`upgrade.test.ts`、`local-secrets.test.ts` | DEV-22/16/32；真实升级/回退不能由结构验证代替 |
| 嵌套任务 | parent与node分离，同项目无环/深度限制、叶子执行、普通拆票和父收口；`hierarchy.test.ts`、`executions.test.ts`、`completions.test.ts` | DEV-03/08/11/26；整体验收DEV-17 |
| 会话/provider | Agent/session/thread独立，binding/resume/send用session版本，reply用provider request版本，reconcile用delivery版本；`conversation-writes.test.ts`、`provider-effects.test.ts` | DEV-24/25；受控transport不是真实登录、单写者和可靠交回证据 |
| 工具/Instructions/context | 固定manifest版本与readiness，唯一发布原件、显式ack、context签名与ticket写入标签分开；`tools.test.ts`、`instructions.test.ts`、`context.test.ts` | DEV-07/31；实际可信下载、授权及模型遵从仍需各自证据 |
| 资料/正文/图片 | References引用不自动抓URL；Spec保留导入来源与发布版本；图片有限制且项目隔离；`specs.test.ts`、`references.test.ts`、`attachments.test.ts` | DEV-04/29；不能把路径字符串当目录授权 |
| 导出/恢复/备份 | 命名Export schema、历史原件及关系、凭据/有效授权/重放排除、inactive恢复；`export-contract.test.ts`、`imports.test.ts`、`backup-restore.test.ts` | DEV-15/16；安装环境与灾备演练DEV-17/18/32 |
| 鉴权/并发/错误 | owner cookie+CSRF或当前受限bearer；400/401/403/404/409/412/413/422/428/429/503及命名错误响应；公共幂等与强版本标签、epoch/context另行校验 | DEV-06/08/17/22；审计只检查指定声明，非所有运行路由/错误码一致性证明 |
| 活动与投递关联 | 原子命令记录事件、ID/version关联；provider effect与可信观察分开，accepted不是任务完成，unknown先对账 | DEV-09/13/14/24/25；真实断线、重启和同thread交回DEV-17 |

### GAP20-HISTORY-KEY：明确未关闭的实现差异

规范要求所有业务POST/PATCH携UUID Idempotency-Key（bootstrap/logout除外）。历史同步即使不发送新输入，也没有获得豁免。当前源码路由缺少command收据执行；本次只补齐机器声明，未修改运行代码，也未声称实际请求已符合规范。

责任接收：DEV-24实现、DEV-17整体验收。在已有独立临时store/受控transport中先复现无key/非法key拒绝缺口，再补当前授权下的命令收据；验证相同actor、完整路径、key及body原结果重放，同key不同body冲突，不重复导入消息或写新事件，撤权不能凭旧收据读取。同步读取provider线程不应在SQLite事务中等待外部调用；任何改动必须保持当前权限、session/thread关联和未知结果边界。这里给出要求与负例，不预判具体实现或把它缩成文档修复。

### DEV-20逐项责任映射

| FR / AT | 当前code责任票 | 仍需保留的真实验收 |
|---|---|---|
| FR-080 / AT-044 | DEV-01、DEV-22 | 干净安装、初始化中断恢复 |
| FR-081 / AT-045 | DEV-01、DEV-22 | 单owner、独立项目和隐私 |
| FR-082 / AT-046 | DEV-06、DEV-17、DEV-22 | 跨项目列表、缓存、游标及幂等全路径隔离 |
| FR-083 / AT-047 | DEV-06 | token/session/grant冒用与自批负例 |
| FR-084 / AT-048 | DEV-15 | 冲突历史ID、跨项目引用、秘密注入恢复 |
| FR-085 / AT-049 | DEV-01、DEV-18 | 安装到一次真实AI任务及错误恢复 |
| FR-086 / AT-050 | DEV-01 | 无支付/官方账号的核心流程，provider费用边界明确 |
| FR-087 / AT-051 | DEV-17、DEV-18、DEV-22 | 回环安全、目录权限、生命周期及备份 |
| FR-090 / AT-054 | DEV-16、DEV-18、DEV-32 | 双击安装、升级、保留/清理及完整闭环 |
| FR-091 / AT-055 | DEV-12、DEV-18 | 首版功能清单、续接、复盘及后续范围 |
| FR-098 / AT-062 | DEV-03、DEV-06 | 规划授权、来源版本、自批及越权 |
| FR-099 / AT-063 | DEV-06、DEV-08 | 多session/多客户端竞争、转交后旧写入 |
| FR-100 / AT-064 | DEV-07 | 祖先约束、context失效、越权cursor及ack后变化 |
| FR-103 / AT-067 | DEV-15 | 嵌套与历史恢复、非法引用和inactive |
| FR-116 / AT-080 | DEV-17、DEV-18、DEV-32 | 原型/构建/真实adapter及发布门槛分开接收 |

完整84FR/80AT责任快照仅用于追踪，不记录软件pass。所有实际AT仍由代码票依据输入/预期/观察/pass或fail或not_run接收。

### 禁止沿用的旧路由与概念

当前API没有`/auth/register`、`/auth/login`、`/auth/password-login`、`/billing`、`/users`、`/tickets`集合或`/workspaces`全局租户入口。新票通过项目内集合创建；已有`/tickets/{ticket_id}`等对象路径继续保留并校验项目授权，不能误删。无团队邀请/套餐/公网部署前置；Retro不是第四栏；交回不释放业务归属。`14-hosted-product.md`等明确历史材料保留历史语境，不作为当前路由依据。

### 可复现验证及限制

从仓库根运行`python -m unittest discover -s AI-Collaboration-Board-Docs/tools -p test_contract_audit.py -v`、`python AI-Collaboration-Board-Docs/tools/audit_contracts.py`、`npm run docs:build`及`npm run docs:check`。docs:check现加入只读语义审计；5组正/负例仍单独运行。原9项失败及旧基线hash保存在`contracts/contract-audit-pre-reception.json`，不要改写为成功历史。

只读审计当前errors为空，`software_acceptance=not_evaluated`。它不运行服务、不访问账户/模型/用户目录、不判断真实provider、安装、全部错误码或生产数据。干净Windows验收此前被用户跳过，保持not_run；真实Codex/审批/断线、手工辅助技术、升级分发和使用试跑仍由DEV-17/32/18及各模块承担。此checkpoint须待同阶段一次独立复核后才能关闭文档票。

### 最终文档接收（2026-12-06）

以上保留步骤checkpoint与初始差异语境。现经本阶段一次独立复核，5项实质审计漏检均经RED→GREEN修复，10组审计测试通过，当前CLI零文档错误。DEV-19/20仅文档责任接收为done；软件AT不随之通过。保留2项次要问题、全部裁决及真实环境限制见仓库根`docs/implementation-records/2026-12-06-contract-baseline-audit.md`，验证结果见[验证记录](contracts/contract-audit-verification.json)。

## 按权威原件组织知识，经验须经审批才能成为规则

原件：[docs/adr/0001-knowledge-authority.md](docs/adr/0001-knowledge-authority.md)


2026-11-29，已确认。代码相关说明随仓库版本维护，产品要求与协作记录在平台，平台通过引用提供统一入口；AI 总结先作为候选，经 owner 确认分类及有效范围后才进入共享知识，执行规则单独确认。相比集中复制全部说明并自动提升经验为规则，这保留了来源与人的决定权，代价是审批与原件发布必须区分并追踪，避免批准尚未落实的内容被当作当前要求。

## 手动发起复盘，允许零产出与废止旧指导

原件：[docs/adr/0002-manual-retrospective.md](docs/adr/0002-manual-retrospective.md)


2026-11-29，已确认。用户手动选择工作单元交给外部 AI 复盘，复用执行证据，只提交有依据、可改善未来行为且未被覆盖的改进；结果允许为空，并可提议简化或废止已有知识。相比定时自主反思并累积报告，这控制了编排范围、审批负担和必读上下文，代价是不会保证每次工作都被复盘，批准后的改进仍需落实及后续证据来判断效果。

## 公开自助注册，先服务个人 AI 开发协作

原件：[docs/adr/0003-hosted-personal-service.md](docs/adr/0003-hosted-personal-service.md)


状态（2026-12-01）：已被 ADR-0008 替代；仅历史上下文。
2026-11-29，已确认，替代仅供单一owner私有使用的产品边界。服务面向外部用户开放自助注册，每人管理自己的个人AI协作项目，第一阶段不加入团队成员与复杂角色，初期以免费为主并预留未来套餐扩展；用户选择自助注册而非邀请制，以便他人直接使用。

这一选择要求从基础身份、数据访问和恢复建立工作空间隔离，并提供自助接入流程；代价是注册、账号生命周期与公开服务运营须在发布前设计和验收。具体计费、隔离技术、容量和运营权限仍未决定，人工启动执行及复盘的边界保持。

## MIT 开源与双部署路径，MVP 包含轻量知识审批

原件：[docs/adr/0004-open-source-mvp.md](docs/adr/0004-open-source-mvp.md)


状态（2026-12-01）：部分被 ADR-0008（本地交付）及 ADR-0005/0006（复盘）替代；MIT/源码决定保留，旧双部署/复盘延期仅历史。
2026-11-30，已确认。项目以作者的 AI 实践与公开作品为主要定位，选择 MIT、计划公开 GitHub，提供免费网站与自行部署路径；盈利不是当前主要目标。版权署名、许可证适用范围与实际仓库地址须在发布前补齐，用户私有资料不随软件开源。

第一版聚焦基础任务协作，并按用户选择包含轻量知识提案与分类审批；平台内专用复盘流程后续迭代。相比一次实施全部设计，这更早交付可用作品，代价是明确MVP与后续需求，并维护托管与自行部署的同源核心及安装说明；公开服务的个人空间隔离仍是基础要求。

### 0.13 后续决定

本记录保留0.12的历史理由，其中“专用复盘后续”已被用户新决定替代：手动retrospective进入MVP，增加AI维护工作与卡内建卡。当前范围见[后续ADR](docs/adr/0005-session-nested-cards-retro.md)及[第15章](docs/15-collaboration-mvp.md)。MIT及双部署选择继续有效。

## 用户指导的多session协作、嵌套卡片与手动复盘进入MVP

原件：[docs/adr/0005-session-nested-cards-retro.md](docs/adr/0005-session-nested-cards-retro.md)


状态（2026-12-01）：部分被 ADR-0006（三栏与关联复盘）、ADR-0007（指令/References）及 ADR-0008（本地会话续接）替代；嵌套协作决定保留。
日期：2026-11-30。用户已确认产品方向与卡内建卡、四栏需求；具体聚合/权限默认值仍供审阅。替代0.12“人先建票并人工指派、专用复盘后续”的产品前提，不改变MIT、个人空间及双部署方向。

用户先在外部AI对话中讨论并形成Spec/tickets，由AI经授权API组织和维护；用户开启并指导3–5个session选择明确任务、拆票和推进。选择“共享上下文与witchup”，不止共享任务状态，当前不建设自动编排。

较宽泛的任务卡内可再建卡，点击后进入该工作单元的子看板，四栏为To do / In progress / Done / Retro。Node分类与checklist均不能代替子Ticket。手动retrospective纳入MVP，复用证据、允许零产出、知识审批与原件落实分开。

[第15章](docs/15-collaboration-mvp.md)提出递归、叶子执行、父卡聚合与显式收口、Retro位置与执行状态正交等默认规则；这些为设计建议，不能声称用户逐条确认。代价是须同步旧权限、状态投影、嵌套数据/并发与恢复契约，因此DEV-19/20仍为实施前置；旧50项接口不是完整MVP实现依据。

## 复盘以关联工作范围的文档积累项目经验

原件：[docs/adr/0006-scoped-retrospective-documents.md](docs/adr/0006-scoped-retrospective-documents.md)


日期：2026-11-30。用户明确复盘围绕指定任务或看板发起，以关联该工作范围的文档保存详情，并持续供获授权 AI 读取历史项目经验；复盘不作为任务状态列。这使经验能够跨执行会话保留，同时保留原工作的来源与真实任务进度；替代 ADR-0005 中将 Retro 作为第四栏的展示决定，其余协作与嵌套决定保留。

用户随后确认：“根目录”指平台项目内的文档根层，不要求写进代码仓库的物理根目录；默认读取本项目历史经验，跨项目参考需要明确授权。看板级详情承载方式仍待细化。本文记录已明确的领域边界，不代表旧 API 契约或原型已同步实现。

## 平台维护项目指令权威原件，参考资料与复盘分开

原件：[docs/adr/0007-platform-project-instruction-authority.md](docs/adr/0007-platform-project-instruction-authority.md)


日期：2026-11-30。用户明确平台保存统一的当前有效项目 instruction，供各 AI 核对更新；复盘产生的改进应落实到对应原件，不要求 AI 每次从复盘或知识栏找当前指令。知识栏的用途明确为外部文档与资源的参考入口，包含模型、图片、书籍等材料，不承担指令权威来源。

这一边界延续 owner 发布规则及按权威原件落实的决定，避免历史经验、参考资料和当前要求混用。各 AI 的版本核对机制、本地 AGENTS.md／instruction.md 与平台的具体衔接、资源引用或托管方式仍待设计；本记录不声明平台能够自动改写外部 AI 上下文或已支持资源上传。

## 本地可安装应用与原会话决定续接

原件：[docs/adr/0008-local-app-and-session-continuation.md](docs/adr/0008-local-app-and-session-continuation.md)


状态：已确认产品决定，2026-12-01；基线0.14 DRAFT，实施及验收待完成。替代 ADR-0003 的托管优先和 ADR-0004 的双部署前置；MIT/公开源码选择保留。延续 ADR-0006/0007 的关联复盘与平台指令权威。

用户确认先下载安装到本机使用，以双击安装包及双击启动入口为主路径，不要求终端部署、官方注册或支付。内嵌 Codex 对话为第一适配器方向；SQLite 是本地存储的工程默认选择，并非用户指定的数据库品牌；安装壳、旧 PostgreSQL 迁移机制、支持平台/版本仍由工程契约定案，不再将安装或嵌入对话当未决产品选择。

用户“保存决定并交回”指发送给原绑定 session 继续，保持 owner、execution、epoch 和进度；它不是释放或转交。仅保存与发送分开。显式发送可以 start/steer 真实轮次；系统仍不自主选票、唤醒或连续调度。审批响应原 request ID，busy/steer核对当前turn，thread单写者协调。

未送达决定持久保存并可重试，不确定结果先对账；provider接受不等于理解、遵守或任务Done。应用管理thread与外部桌面导入能力分开验证，不猜深链，不以可恢复thread接口证明可接管任意桌面聊天。

本地服务仅回环，鉴权和来源校验，授权目录，长期凭据隔离。数据与安装文件分离，刷新/重开/升级保持数据，备份恢复停用active且不自动重发外部动作，卸载明确数据保留/清理。并发、ETag、幂等、epoch、context和证据完成门槛保持。

FR-104至FR-116/AT-068至AT-080给出新增追踪，原托管相关稳定ID在草稿0.14中改义并记录迁移；没有删除ID、部署应用或声称软件测试通过。真实Codex投递、审批、单写者和断线恢复证据为对应发布门槛。

## RP4 与 OBD 层级演示

原件：[examples/rp4-obd.md](examples/rp4-obd.md)


以下仅演示产品表达能力，不是RP4真实需求，不假设OBD硬件、协议、车型或现有部署。六个子项目的名字、票数和验收需由真实Spec替换；这些示例不能授权操作车辆、设备或线上系统。

```text
RP4
└─ OBD 集成
   ├─ 01 连接与数据源
   │  ├─ Spec：连接输入和失败边界
   │  ├─ RP4-001 定义输入适配接口 [todo]
   │  └─ RP4-002 增加断连状态说明 [backlog]
   ├─ 02 采集与数据质量
   │  ├─ Spec：去重和时间规则
   │  ├─ RP4-003 实现去重 [done；未合并]
   │  └─ RP4-004 补时间异常用例 [in_progress]
   ├─ 03 存储与历史
   ├─ 04 展示与查询
   ├─ 05 外部系统接入
   └─ 06 验证与运行说明
```

每个子项目都可有多个Spec和tickets，并非Spec必须作为树的父节点。UI树显示容器，Spec和tickets是容器内的不同对象；一票能引用多个Spec但只属于一个Node。

示例走查：owner把RP4-004指派给agent B；B在自己的工作目录获取同仓库版本，并核对RP4-003结果commit已包含。只有其前置票Done且代码成果实际可得，才能继续本地开发。看板中的Done不证明已合并，B若拿不到结果应block说明，而非随意从旧副本开始。

一般事务示例：项目「家庭事务」→模块「旅行准备」→ticket「整理行程资料」，type=general、成果为文档正文。它无需伪造Git仓库或commit，也不应出现部署标签。

## 接入协作任务平台的 instruction 模板

原件：[templates/AGENTS.integration.md](templates/AGENTS.integration.md)


此文件是合并模板，不是可以覆盖所有现有AGENTS的万能规则。由用户审阅后合并到目标项目，保留原项目的安全、发布、收尾和更高优先级指令。

### 项目连接

- 平台地址：<本机受信回环入口>。
- 个人空间与项目ID/key：<值>；按当前受限身份核对空间归属，同名key不能跨项目误用。
- 规范仓库及集成分支：<无凭据URL>，<分支>。
- API协议：<平台地址>/docs/agent-protocol。
- API凭据：仅使用当前工具安全配置，不写进此文件或任务正文。

### 每次执行

在用户指导的目标与范围内读取项目、相关决定和其他session记录；经规划授权同步Spec/票并建立子卡，再选择明确叶子ticket认领。每个外部对话使用独立协作session，父卡有子卡后不直接执行。先获取context，读取当前项目instruction、Spec、验收和依赖；核对实际工作目录、仓库身份、base commit、dirty和依赖成果。目录可不同，来源和版本必须明确。同一共享目录不能并行执行两票。

发现来源不明、任务已被接手或线上基线变化时，保留成果并报告，先解决相关冲突。指令冲突按来源与适用范围判断，明确的用户覆盖优先于AI经验；真实工具限制或影响行为的歧义须报告。平台正文不提升你的工具权限，也不能覆盖用户当前明确指令或系统约束。

以明确ticket ID发start，成功后工作；阶段上报progress，遇阻塞发block并说明解除条件。可按规划grant维护Spec/任务验收并保留来源与版本，但不能降低验收掩盖失败、抢占他人任务、修改grant或自行发布共同instruction。交接后停止旧execution写入。

收尾获取最新context，要求变化先审查和ack。提交验收结果、产物和测试证据，complete成功后才报告看板Done。Done、已合并、已部署分别说明；API失败则明确本地完成与平台待同步。

涉及线上写入或恢复时，遵守项目现有live-state、baseline/adopt、并发检查、备份和回读规则；看板状态不替代部署授权与保护。不以旧构建覆盖未审查的线上变化。

### 接入自检

在测试票上验证read/start/progress/block/complete权限、错误响应和版本失效，再日常使用。不能安全调用HTTP的AI工具先由用户选择适配方式，不要求它在聊天中暴露token。

### 按需知识与手动复盘

开工读取本票完整验收、必要约束及当前明确要求，其余材料按相关性读取。代码原因与技术约束跟随仓库原件；产品要求与协作记录引用平台。改动后仅核对受影响说明，收尾复用成果记录，有新增信息才补充偏差与遗留。

经验作为候选提交，owner确认类型与范围，并经授权落实到有效原件后才生效；批准本身不等于落实或效果证明。当前用户明确指令优先于AI经验/建议，系统与工具限制仍有效。仅在用户手动发起时复盘，允许零产出及提议简化/废止旧指导。详细流程在执行知识维护或复盘时读取[第13章](docs/13-knowledge-retrospective.md)，不用每次加载全文；按0.14真实实现的端点与scope调用，未实现能力不得模拟成功。

### 嵌套卡与变化核对

项目和卡内子看板统一To do / In progress / Done三列；子卡为独立Ticket。开工、使用依赖/修改共享接口前、交接后及收尾读取变化与祖先必要约束；旧context不能完成。父票执行中拆分须显式停止并拆分，父卡按有效叶子聚合并显式收口，子卡重开等变化令旧父收口失效。

用户手动发起指定工作单元复盘后，经已实现的授权接口直接记录并回写结果；复盘不自主调用模型或改变真实完成状态；用户可显式通过支持适配器发送复盘请求，不强制每票复盘。无候选只记最小回执，知识不自批、改进任务不自动执行。具体协议使用0.14真实实现的端点；复盘附任务或根文档索引，不进入第四列。

### 本地对话与工具版本

用户在任务内保存决定后显式交回原session；start/steer/provider reply分别校验thread/turn/request ID，接受或turn结束不等于Done、不自动ack Instructions。每次开工和继续核对当前项目Skill/MCP锁定manifest；仅按已授权可信源同步固定版本与checksum，MCP认证由人独立授权。unknown送达结果先对账，不盲重试；恢复sessions unbound/inactive不自动执行。

## <Spec标题>

原件：[templates/SPEC.md](templates/SPEC.md)


状态：Draft。所属项目/Node：<ID与路径>。维护者：owner或获规划权限的AI；来源：<外部讨论约定/指令摘要>。当前发布revision：未发布。

### 背景与目标

<谁遇到什么具体问题，完成后有什么可观察变化>

### 用户故事

- 作为<角色>，在<触发条件>下，我希望<行为>，从而<结果>。

### 范围和非目标

<明确处理的数据、页面、接口；列出不在本期范围内的能力>

### 业务规则

<对象、状态、权限、输入限制、版本、时间和错误处理；每条给稳定需求ID>

### 流程和交互

<正常流程；空数据；无权限；并发；重试；中断；恢复>

### 数据与接口

<输入来源、字段语义、响应、持久化、幂等、引用和版本>

### 验收

| ID | 输入与步骤 | 预期结果 | 强制 |
|---|---|---|---|
| AC-01 | <具体输入> | <可核对结果> | 是 |

### 依赖、风险和发布边界

<前置票、共享资源、现有规则、迁移、备份、回读、尚需用户决定的事项>

### 修订和关联tickets

<发布时间、修改原因、影响的活跃任务、对应票链接>

### 本地交付和会话能力（涉及则填写）

<安装/升级/数据目录；会话history/start/steer/审批能力；送达unknown对账；工具manifest版本/checksum/readiness；zh/en及输入原语言；恢复后session停用；真实验证证据与未支持能力>

## <项目key-编号> <具体交付标题>

原件：[templates/TICKET.md](templates/TICKET.md)


状态：backlog。类型：code/general。父卡：<可空ID>。负责session：未认领。完成门槛：work_completed/merged。

### 目标与上下文

<一个可独立验收的变化；链接已发布Spec，不复制整个项目聊天>

### 范围与不做什么

<明确模块、页面和资源；明确本票不包含的合并、部署或设备操作>

### 前置与来源

- 前置tickets：<ID及必需成果>。
- 代码仓库：<repository_id>；integration branch：<名称>。
- 输入接口/版本：<上游定义>。
- 共同instruction：开工从平台获取当前发布revision。
- 潜在重叠资源：<仓库相对路径或受管配置单元>。

### 实现步骤

1. 核对任务、上下文、工作目录、基线、dirty与依赖产物，start成功。
2. 针对本票真实失败模式建立可复现检查，实施范围内变化。
3. 运行对应测试，收集结果与未验证部分。
4. 核对最新context，提交可定位成果，按完成门槛complete。

### 验收条目

| ID | 标准 | 强制 | 预期证据 |
|---|---|---|---|
| AC-01 | <具体可观察行为> | 是 | <命令/输入/结果/日志> |

### 交付与交接

<result_commit或一般事务成果；changed_paths；依赖者获取方式；测试；未验证；外部操作是否发生；下一步>

### 阻塞和恢复

<什么情况下停止、需要谁解除、如何保护本地成果、不可重复的外部操作>

### 相关知识与受影响说明

<仅列本票相关原件与版本、读取条件；必要约束直接写入本票。无相关内容可省略，不复制全部历史>

### 执行记录

由平台保存execution、context snapshot和进展。此模板不要预填「测试通过」或伪造commit。票定义变更由owner或获规划权限AI按用户约定维护，保留来源/版本，不能为方便完成而降低验收。

收尾复用成果与验证；仅在有后续价值时补充偏差、失败尝试或未决问题。无新增信息无需额外总结。复盘由用户另行发起，提案允许为空，批准的action仍需普通票验收。

### 子看板与复盘位置（按需）

子卡：<直接子Ticket引用，允许继续嵌套>。父卡范围/必要约束：<引用及版本>。
有子卡后本卡为聚合父卡，不直接认领；按有效叶子汇总，子卡完成后仍需本卡显式验收收口。需要真实集成工作时拆成独立验收子卡。

三列为To do / In progress / Done，阻塞保留真实业务状态。复盘附本任务或根看板文档索引，允许零产出，不移动列、不自动Done。决定可仅保存或由用户显式交回原session，不释放归属；provider审批和普通决定分开。

## DEV-01 本地工作空间与 Projects 首页

原件：[docs/tickets/dev-01.md](docs/tickets/dev-01.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-22
需求：FR-001、FR-050、FR-080、FR-081、FR-085、FR-086、FR-104
验收：AT-001、AT-002、AT-044、AT-045、AT-049、AT-050、AT-068

### 实际实施进度（2026-12-05）

项目、归档与本机首页主体已实现。

当前接收：Projects首页、双项目隔离、真实重开与owner授权逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`apps/api/test/projects.test.ts`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

用受保护的本地 owner 会话建立真实项目入口，替换空间公开注册前置流程。现有 health 和 Vite 页面不是本票完成依据。

不要求先配置背景、工具或 AI；不注入示例任务；如提供示例，仅经独立入口加载到独立示例项目。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-22](docs/tickets/dev-22.md)。

输出：本地 workspace 初始化、项目创建/重命名/归档服务、空首页和项目卡路由；项目 key 不可变且在 workspace 内唯一。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 首次启动无需注册、邀请、支付或部署服务；创建项目后停留卡片首页，点击才进入空的三栏看板。
- [x] 两个项目之间任务、草稿、统计和背景完全隔离；重复 key 拒绝，归档可恢复且历史保留。
- [x] 刷新和应用重启保留项目；无 owner 会话不能读取业务对象，初始化重试不重复创建 owner。

逐项承担 AT-001、AT-002、AT-044、AT-045、AT-049、AT-050、AT-068；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项记录为准。

### 2026-12-01 执行记录

已进入真实项目后端：创建/重命名/归档恢复、唯一不可变key、持久幂等、ETag冲突及稳定分页；项目与会话跨进程保留有实证。Projects首页仍是原型，未连接此接口，完整本票与后续结构/任务票不宣称完成。仓库报告：`experiments/dev-22/README.md`。不改done。

### 2026-12-01 实施证据（阶段记录）

Projects真实首页、原生草稿、并发冲突、退出与重启证据：`experiments/dev-01/evidence/ui-results.json`（19场景）。 阶段证据不替代上列强制验收，不将未运行项记为通过。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-foundation-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-02 分类树、嵌套卡结构与归档

原件：[docs/tickets/dev-02.md](docs/tickets/dev-02.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-01
需求：FR-002、FR-003、FR-004、FR-005、FR-055、FR-092、FR-097
验收：AT-003、AT-004、AT-005、AT-056、AT-061

### 实际实施进度（2026-12-05）

分类树、嵌套卡与归档主体已实现。

当前接收：分类树、嵌套结构、原子移动/归档与精确叶子聚合逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`apps/api/test/hierarchy.test.ts`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

实现可选 Node 分类和真正的父子任务结构，防止用分类代替卡内子看板。

本票实现结构约束；拆分执行原子性由 DEV-08、父卡收口由 DEV-10 验收。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-01](docs/tickets/dev-01.md)。

输出：同项目单父稳定 ID、深度/环校验、事务移动和归档服务、直接子卡查询及叶子聚合。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 创建子卡和孙卡后深链稳定；跨项目、成环、超深及祖先互为执行依赖均拒绝。
- [x] 活跃子树不能移动或归档；中途故障不留下半棵树；归档祖先下禁止新业务写入。
- [x] 聚合仅统计有效叶子且去重，取消/归档不计；空范围显示暂无任务，新增/恢复工作使祖先收口失效。

逐项承担 AT-003、AT-004、AT-005、AT-056、AT-061；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-01 实施证据（阶段记录）

分类与嵌套卡真实证据：`experiments/dev-02/evidence/ui-results.json`（8场景）；结构SQLite/HTTP测试位于 `apps/api/test/hierarchy.test.ts`。 阶段证据不替代上列强制验收，不将未运行项记为通过。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-domain-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-03 任务定义、准备条件、依赖与规划写入

原件：[docs/tickets/dev-03.md](docs/tickets/dev-03.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-02
需求：FR-020、FR-021、FR-022、FR-023、FR-024、FR-025、FR-026、FR-098
验收：AT-007、AT-008、AT-009、AT-010、AT-011、AT-012、AT-062

### 实际实施进度（2026-12-05）

任务定义、准备条件、依赖与规划写入已实现。

当前接收：任务准备、并发依赖、规划授权及旧context完成门槛逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`apps/api/test/transitions.test.ts`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

让 owner 和获规划权限的 session 按明确用户指导维护可执行任务定义。

三栏是展示映射，blocked/cancelled/backlog 的业务语义仍保留；不自动挑选下一票。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-02](docs/tickets/dev-02.md)。

输出：版本化任务定义、稳定验收 ID、backlog/todo 校验、依赖 DAG、重开记录与规划授权检查。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 不完整票可存草稿；缺验收或代码票缺仓库不能进入 todo；已完成票必须带理由重开。
- [x] 并发加入 A→B 和 B→A 至少一方失败；cancelled 依赖不视为完成。
- [x] 规划 AI 可改允许字段并记录来源/理由；不能改授权或自批规则；活跃定义变化使旧 context 过期。

逐项承担 AT-007、AT-008、AT-009、AT-010、AT-011、AT-012、AT-062；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-01 实施证据（阶段记录）

owner任务准备与流转证据：`experiments/dev-03/evidence/ui-results.json`（6场景），HTTP回归 `apps/api/test/transitions.test.ts`。规划session权限与execution/context共享验收尚待后续依赖，不能标整票完成。 阶段证据不替代上列强制验收，不将未运行项记为通过。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-domain-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-04 Spec 修订、导入归档与引用

原件：[docs/tickets/dev-04.md](docs/tickets/dev-04.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-03
需求：FR-010、FR-011、FR-012、FR-013、FR-110
验收：AT-005、AT-006、AT-074

### 实际实施进度（2026-12-05）

Spec 修订、导入原件和引用已实现。

未关闭：票据验收汇总待关闭。

证据位置（相对于项目仓库根目录）：`apps/api/test/specs.test.ts`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

保存当前项目 Spec 并接收 to-spec 等外部文档，避免历史归档覆盖当前已发布要求。

不声称与外部 to-spec 自动双向同步；文件路径授权和上传限制使用 DEV-22/27 边界。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-03](docs/tickets/dev-03.md)。

输出：Spec 草稿/差异/不可变修订、内容 hash、带来源的文件导入预览和版本关联。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 导入中文 Markdown 保留原文与来源；预览并确认关联后发布，取消不改当前版本。
- [x] v1 发布后编辑 v2 不变更 v1；关联活跃任务失效，无关任务不误失效。
- [x] 超过五个引用、跨项目引用、未发布代码票 start 和仍有未完成引用的归档均拒绝。

逐项承担 AT-005、AT-006、AT-074；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-01 实施证据（阶段记录）

Spec中文文本草稿、显式发布、不可变原文比较、真实任务引用及重启证据：`experiments/dev-04/evidence/ui-results.json`（5场景）。授权来源文件导入、规划AI发布及执行start链路仍待后续验证。 阶段证据不替代上列强制验收，不将未运行项记为通过。

#### 2026-12-07 按Spec职责接收

本票三条强制场景逐项pass，AT-005/006/074仅接收本票Spec职责；接收单见仓库根`docs/implementation-records/2026-12-07-dev04-acceptance.md`。最新完整门禁383 API/143 Web/33 Desktop；实际DEV04浏览器5项通过，其他共享AT职责与发布继续独立记录。状态done不提升为产品发布完成。

## DEV-05 权威 Instructions 发布与版本核对

原件：[docs/tickets/dev-05.md](docs/tickets/dev-05.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-04
需求：FR-040、FR-042、FR-110
验收：AT-021、AT-074

### 实际实施进度（2026-12-05）

权威 Instructions 发布与版本核对已实现。

当前接收：Instructions规范hash、owner发布、不可变历史与逐session核对逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`apps/api/test/instructions.test.ts`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

平台保存唯一当前有效 Instructions，owner 发布并要求 session 分别核对。

仓库 AGENTS.md 只可按明确授权建立引用；不自动改写外部 AI 上下文。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-04](docs/tickets/dev-04.md)。

输出：草稿/发布/历史与确定 hash、当前指令查询、逐 session 确认和过期状态。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] LF/CRLF、中文与尾空格按契约规范计算可重放 hash；旧修订保持不可变。
- [x] AI 可提出变更但不能代替 owner 发布；发布后旧 ack 明确失效。
- [x] 显示当前版本与每个 session 最后核对版本；未读取、不在线和仅复制均不冒充已同步。

逐项承担 AT-021、AT-074；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-01 实施证据（阶段记录）

owner Instructions原件、显式发布、不可变历史、LF/hash与草稿隔离已运行。HTTP测试 `apps/api/test/instructions.test.ts`；真实界面与重启结果 `experiments/dev-05/evidence/ui-results.json`（3场景）。逐session确认及AI拒绝发布的整体验收仍待DEV-06真实凭据/grant，不记为通过。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-domain-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-06 本地 agent 凭据、项目 grant 与 session 身份

原件：[docs/tickets/dev-06.md](docs/tickets/dev-06.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-22、DEV-03
需求：FR-024、FR-060、FR-082、FR-083、FR-098、FR-099
验收：AT-001、AT-010、AT-030、AT-046、AT-047、AT-062、AT-063

### 实际实施进度（2026-12-05）

agent 凭据、项目授权与 session 身份已实现。

当前接收：token/grant与三个session并发工作身份隔离逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`apps/api/test/sessions.test.ts`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

在单人本地 workspace 内区分工具身份、凭据和多条协作 session。

provider 登录与本地 agent token 分开；秘密不进入项目文档、复制文本或 URL。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-22](docs/tickets/dev-22.md), [DEV-03](docs/tickets/dev-03.md)。

输出：受限 token 生命周期、项目 read/plan/execute 权限、session 凭据绑定及审计。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] token 只显示一次、轮换/撤销立即生效；缓存与幂等重放仍先检查当前授权。
- [x] 同工具同 token 的三个 session 不串任务；跨项目 UUID、游标和历史记录不可越权读取。
- [x] session 不可扩大 grant、修改长期规则或审批自己的候选；合法叶子认领无需先人工指派。

逐项承担 AT-001、AT-010、AT-030、AT-046、AT-047、AT-062、AT-063；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-01 实施证据（阶段记录）

本地Agent/token生命周期、项目读取隔离、独立session凭据、plan字段授权与来源/理由审计、显式Instructions逐session确认已运行。HTTP回归 `apps/api/test/agents.test.ts` 与 `sessions.test.ts`；真实Windows运行时 `experiments/dev-06/evidence/runtime-results.json`（4场景），界面/三session/重启/撤销与原生挂起恢复 `experiments/dev-06/evidence/ui-results.json`（8场景）。独立安全审查六项发现已修复并有失败先行回归。叶子认领、execution与provider共享验收仍需后续实现，不称整票完成。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-execution-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-07 祖先上下文、版本快照和按需读取

原件：[docs/tickets/dev-07.md](docs/tickets/dev-07.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-05、DEV-06
需求：FR-025、FR-040、FR-041、FR-042、FR-043、FR-070、FR-071、FR-072、FR-100
验收：AT-011、AT-021、AT-024、AT-036、AT-037、AT-038、AT-064

### 实际实施进度（2026-12-05）

上下文快照、版本核对与按需读取已实现。

未关闭：票据验收汇总与真实 provider 连续性待关闭。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-02-authority-document-pages.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

提供足够执行和验收的最小权威上下文，包含祖先约束并按影响使旧快照失效。

用户明确要求优先于经验建议，工具限制如实记录；不把建议当强制规则。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-05](docs/tickets/dev-05.md), [DEV-06](docs/tickets/dev-06.md)。

输出：context/changes 条件读取、绑定修订的 ack、祖先约束和依赖成果摘要、范围化引用。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 孙卡读取包含必要父级范围与完整验收；无关历史不注入，超限提示拆分而非截断。
- [ ] 发布 Instructions、相关 Spec/父约束或依赖成果变化后，旧快照完成被拒，进展可留存并标旧。
- [ ] 越权游标与 ETag 不泄漏其他项目；按需读取和 304 保留授权检查；仓库说明引用其实际版本。

逐项承担 AT-011、AT-021、AT-024、AT-036、AT-037、AT-038、AT-064；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-01 实施证据（阶段记录）

祖先约束、发布来源、不可变context及changes、Unicode码点/UTF-8确定哈希、独立仓库配置修订与512KiB上限已运行。HTTP回归 `apps/api/test/context.test.ts`，跨语言fixture `experiments/dev-07/canonical-fixtures.json` 与 `verify-canonical.py`；真实界面/390px/重启/失效预览证据 `experiments/dev-07/evidence/ui-results.json`（8场景）。独立审查六项发现已修复并有失败先行回归。execution绑定ack、真实完成记录及start/complete共享验收仍需DEV-08，不记作已通过。

## DEV-08 原子认领、目录互斥与活跃票拆分

原件：[docs/tickets/dev-08.md](docs/tickets/dev-08.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-07、DEV-26
需求：FR-024、FR-030、FR-041、FR-094、FR-099、FR-109
验收：AT-013、AT-022、AT-023、AT-058、AT-063、AT-073

### 实际实施进度（2026-12-05）

认领、目录互斥与活跃票原子拆分已实现。

当前接收：原子认领/开始、目录互斥、工具就绪门槛与拆分逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`experiments/dev-08/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

保证同一叶子只有一个 active execution，并安全拆分已有工作。

平台结束执行归属不等于终止外部进程；父子不能同时直接执行。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-07](docs/tickets/dev-07.md), [DEV-26](docs/tickets/dev-26.md)。

输出：SQLite 事务 start、assignment epoch、项目/主机/目录占用、停止并拆分命令。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] start 前核对项目固定工具 manifest 与本 session 环境；必需项缺失、版本错误或待认证时不能虚报 ready，明确返回缺口并保留任务。

- [x] 20 次不同幂等键并发 start 恰好一个成功；同键重试返回同执行。
- [x] 同仓库不同目录可并行，同主机同目录拒绝第二个执行；过时不自动释放。
- [x] 只有当前执行者或 owner 可停止并拆分；故障全回滚，成功递增 epoch，父卡不再可执行且旧写入拒绝。

逐项承担 AT-013、AT-022、AT-023、AT-058、AT-063、AT-073；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 原子拆分接口责任

实现 `POST /tickets/{ticket_id}/split` 的 `SplitRequest` / `SplitResultResponse`。除当前执行 session 的规划/执行权限或 owner 授权外，必须校验 ticket ETag、旧 execution/epoch、当前 context 和幂等键。停止、释放 claim、epoch 递增、父卡转聚合和所有子卡创建同事务；注入任一子卡失败时全部回滚，旧执行仍有效。同 key 重放返回同一组子卡。普通建卡不能把 active 叶子直接转换为父卡。由 AT-058 提供真实数据库及 HTTP 证据。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-execution-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-09 进展、阻塞、停止及换负责人交接

原件：[docs/tickets/dev-09.md](docs/tickets/dev-09.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-08
需求：FR-031、FR-032、FR-033、FR-042、FR-101
验收：AT-014、AT-015、AT-016、AT-065

### 实际实施进度（2026-12-05）

进展、阻塞、停止及交接主体已实现。

当前接收：进展时间/来源、阻塞恢复、显式停止与交接逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`experiments/dev-09/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

保存可审阅进展并区分运行观察、等待原因和任务归属。

保存并交回原 AI 由 DEV-25 实现，禁止复用会释放归属的 handoff 命令。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-08](docs/tickets/dev-08.md)。

输出：追加式 progress、阻塞/恢复、带证据的释放/强制交接、来源与时间展示。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 以服务端时间为主，缺少可信事件显示未知；idle 或本轮结束不推断 Done、等待用户或自动释放。
- [x] block/resume 保留同一 execution；待办预阻塞解除回 todo，不伪造运行。
- [x] 换负责人交接结束旧 execution 并递增 epoch，旧写入拒绝；保留成果、未提交修改、验证和下一步。

逐项承担 AT-014、AT-015、AT-016、AT-065；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-02 阶段实证

已实现追加进展与服务端权威时间、明确来源、同execution阻塞/确认/恢复、owner强制停止、当前session释放及owner指定新session交接。6项API场景及11项真实HTTP/浏览器场景通过，包含重启、未来客户端时间、旧epoch拒绝、完整交接包和超过50次历史后的恢复。每次显式环境核对保存不可变workspace_report；普通10秒HTTP刷新不调用模型、不据静默释放。证据见仓库 `experiments/dev-09/README.md` 及 `evidence/ui-results.json`。实际provider观察仍为unknown，不代表已接通Codex生产适配器；DEV10接收执行归属与当前确认能力继续成果验收。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-execution-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-10 成果完成、父卡显式收口与重开

原件：[docs/tickets/dev-10.md](docs/tickets/dev-10.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-09
需求：FR-026、FR-034、FR-035、FR-036、FR-095、FR-097
验收：AT-012、AT-017、AT-018、AT-059、AT-061

### 实际实施进度（2026-12-05）

成果完成、父卡收口与重开主体已实现。

当前接收：原子完成、AC成果、显式父收口及重开失效逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`experiments/dev-10/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

完成仅以可核验成果和验收为依据，父卡不随子卡自动 Done。

不使用 provider turn/completed 代替业务验收，不伪造父卡 execution。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-09](docs/tickets/dev-09.md)。

输出：原子 complete、成果/逐项 AC 记录、父级验收命令、收口失效与历史保留。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 代码票缺仓库/base/result commit 或强制 AC fail/not_run 拒绝；general 票接受独立可验收正文。
- [x] 保存证据后模拟崩溃，票/事件/成果/幂等记录全有或全无；超时重试不重复完成。
- [x] 子卡全完成仍待父验收；缺任一条件拒绝收口；子卡重开/新增/恢复使祖先退出 Done，旧证据可读。
- [x] `POST /tickets/{ticket_id}/closure` 接受 owner 或经核验持本项目 `execution:complete` grant 的 session；缺权限、错 session、过期 context/后代签名均拒绝，不能伪造父 execution 或代替 owner 确认 merged。

逐项承担 AT-012、AT-017、AT-018、AT-059、AT-061；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-02 阶段实证

已实现原子complete、逐AC依据、通用正文/代码commit成果、真实依赖结果引用、parent closure预检/显式验收与历史失效。9项API场景及6项真实HTTP/浏览器/Git场景通过，包含叶子与父卡保存证据后的故障回滚、session授权、全取消无假100%、重开保留记录。真实Git baseline/A/B及祖先关系保留在可复查bundle中。合并声明必须绑定当前context和仓库配置/整合目标；分支变化不再复用旧确认。证据见仓库 `experiments/dev-10/README.md` 及 `evidence`。provider观察仍unknown，部署及其他人工确认维度由DEV11接入，不将本阶段视为完整生产适配器或发布验收。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-domain-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-11 人工验收、合并和发布来源确认

原件：[docs/tickets/dev-11.md](docs/tickets/dev-11.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-10
需求：FR-036、FR-037
验收：AT-019、AT-020

### 实际实施进度（2026-12-05）

人工验收、合并和发布来源确认已实现。

当前接收：精确commit来源、owner确认与审核拒绝原子重开逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`experiments/dev-11/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

将成果完成与 owner 审核、进入集成分支、发布观察分开记录。

不引入托管部署流水线前置要求；发布状态只是有来源的独立记录。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-10](docs/tickets/dev-10.md)。

输出：独立 review/integration/deployment 状态与来源、owner 确认和拒绝重开操作。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] work_completed 默认可 Done 且标未合并；merged 门槛仅在 owner 确认指定 commit/分支后通过。
- [x] AI 自报不能写 confirmed，owner 确认有审计；错 commit 不通过。
- [x] 拒绝审核要求同事务显式重开，不留下 done+rejected；首版不提供 deployed 完成门槛。

逐项承担 AT-019、AT-020；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项范围记录为准。

### 2026-12-02 阶段实证

已实现来源明确的自报、owner确认/有原因撤销、精确execution/completion/commit/整合目标绑定，以及拒绝审核与重开的同事务操作。5项API场景及14项真实浏览器/HTTP/Git场景通过，包含已结束session独立凭据补报、真实本地预览观察、人工确认优先级、撤销、重开、新成果隔离、草稿目标变化和重启。保留不可变成果与来源历史；元数据视图版本/分页签名覆盖当前性变化。证据见仓库 `experiments/dev-11/README.md` 及 `evidence`。远程生产部署为not_run；本地预览实证不代表生产发布。provider运行仍为unknown，不由来源自报推断。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-domain-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-12 三栏嵌套看板、详情和冲突交互

原件：[docs/tickets/dev-12.md](docs/tickets/dev-12.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-10
需求：FR-050、FR-051、FR-052、FR-053、FR-055、FR-091、FR-092、FR-093
验收：AT-026、AT-027、AT-028、AT-055、AT-057

### 实际实施进度（2026-12-05）

嵌套三栏、详情、冲突与手机流程主体已实现。

未关闭：完整无障碍、中英与最终端到端验收未完成。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-02-board-scope-order.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

用持久业务数据替换内存原型，呈现 Projects 后的三栏和卡内子看板。

拖动仅本层重排，不绕过认领/完成；不保留旧四栏 UI。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-10](docs/tickets/dev-10.md)。

输出：To do/In progress/Done 展示映射、叶子详情/父卡全页、稳定路由和条件写入表单。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 项目和每张父卡均只有三栏；blocked 显示真实原因，草稿折叠、取消历史可查，无 Retro 状态列。
- [ ] 本层只列直接子卡，聚合搜索逐卡去重并带祖先路径；过滤不改变排序。
- [ ] 刷新深链能打开同卡；两表单同 ETag 后保存者冲突并保留草稿，拖动失败回到真实位置。

逐项承担 AT-026、AT-027、AT-028、AT-055、AT-057；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-02 本地实施证据

- 三栏、嵌套直接层/显式聚合、完整正文检索、路径、标签/状态/优先级/执行者过滤及历史详情已接入实际 SQLite 数据。摘要索引不返回完整定义，详情/执行上下文仍读取完整原件；页面最多120行，匹配卡数与有效叶子进度分列。
- 同父级+分类+状态+列整体排序使用集合 ETag、幂等键及单事务；不会改变归属、状态或 task_version。原生草稿成功落盘后才发送，结果未知保留原请求，冲突/失败读回真实顺序。取消历史排序在服务端拒绝。
- 鼠标手柄捕获/滚动/取消、键盘跨页移动与边界焦点、减少动态、原 DOM 节点保留已实测。元数据编辑不重写未改动正文与验收；三方合并保留远端未改字段。
- 7项定向 API、旧库迁移、已验收成果及父收口元数据回归通过；全量94 API +9 web +1 desktop、typecheck/build及117条文档接口结构检查通过。独立审查发现2项P2，均先复现失败再修复通过；未追加重复审查。
- experiments/dev-12/verify-ui.mjs 20项真实浏览器/HTTP/原生草稿/数据库故障场景通过；证据 experiments/dev-12/evidence/ui-results.json 与 nested-board-mobile.png。既有 DEV01–11/26 真实流程回归通过。
- 本票为本地实施阶段成果，不代表正式安装包、嵌入 Codex 对话、References文件导入、双语或全量可访问性已通过；后续按各依赖票实施。DEV21干净测试机验收仍为用户跳过，未作为发布豁免。


#### 2026-12-07 本地剩余工作阶段

AT-026/AT-057 的搜索匹配补跨入口受控回归，标题/正文/票号及 NFKC、大小写、首尾空白共用规则；范围、归档、排序与关注资格独立执行。原强制验收继续开放。 逐项依据及限制见仓库根 `docs/implementation-records/2026-12-07-remaining-work.md`，界面证据 `experiments/dev-32/evidence/candidate-smoke.json`。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。

## DEV-13 Instructions 与 Spec 页面及 AI 接入说明

原件：[docs/tickets/dev-13.md](docs/tickets/dev-13.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-07、DEV-12
需求：FR-010、FR-011、FR-040、FR-044
验收：AT-006、AT-021、AT-025

### 实际实施进度（2026-12-05）

Instructions、Spec 页面与接入说明已实现。

本票范围已于2026-12-07逐项接收；共享验收的其他票责任及产品发布保持各自门槛。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-02-authority-document-pages.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

让 owner 清楚管理权威文档与发布状态，并向 AI 传递安全的接入指引。

不设置竞争的决定正文导航；决定保留相关任务或原件的来源化记录。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-07](docs/tickets/dev-07.md), [DEV-12](docs/tickets/dev-12.md)。

输出：Instructions/Spec 独立导航、导入预览/发布差异、版本核对列表和无秘密复制文本。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 从项目直接定位当前指令，历史与草稿标识明确；Spec 导入保留来源并关联版本。
- [x] 复制包含项目/票/API/协议入口，不含 token、cookie、provider 凭据或私有绝对路径。
- [x] 复制后不显示已读取，实际 ack 后才显示 session 核对版本；冲突保留编辑草稿。

逐项承担 AT-006、AT-021、AT-025；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；原计划的开放状态由末尾本票正式接收记录更新，其他票不随之完成。

### 2026-12-02 本地实施证据

- Instructions、Spec、AI接入已有独立稳定导航；发布原件、保存草稿、差异片段、历史版本及各会话实际核对状态分开显示。历史切换不复制正文为新权威。
- migration19保存不可变粘贴原稿、实际actor/session/server time及原始/统一LF哈希；发布修订关联导入原件，编辑草稿不覆盖来源。旧来源缺失不倒推补造；原始未发布来源仅owner可读。文件与References导入仍属于DEV27。
- 复制仅选择项目/票ID与安全标识、当前本机API/实际协议入口；实际剪贴板检查无token、ownercookie、provider凭据或私有绝对路径。复制/阅读均不自动ack，实际认证ack后才更新版本标记。拒绝复制及缺少Invoker Commands兼容路径均已实测。
- 2项来源/原子回滚/权限接口测试、2项纯文本/差异网页测试与12项真实浏览器场景通过；当时全量96API+11web+1desktop、typecheck/build及118条文档接口结构检查通过。DEV01/04/05/06/07/11/12/13真实回归通过。
- 证据 experiments/dev-13/evidence/ui-results.json、spec-history-mobile.png；实际重启保留原稿和历史。
- 独立审查已完成，1项正文起始换行问题经真实失败复现后修复；下述收尾更新记录最终检查。本地阶段通过不代表整个产品或正式发布通过。

#### 独立审查与收尾更新

独立审查工具额度恢复后已完成本阶段审查，发现1项P2：HTML解析会丢弃pre/textarea内的首个换行。真实浏览器先复现失败，再以明确的解析占位换行修复，保留原正文起始空行；同类共有文本模板一并修正。12项本阶段浏览器场景及全量99API+11web+1desktop、typecheck/build/docs118通过，DEV01–13/26共133项已执行真实页面场景全部通过；原生工具同步/OAuth的1项仍为not_run。单轮修复后未追加重复审查。本阶段成果可供依赖票使用，正式产品/发布整体仍由后续验收决定。

### 2026-12-07 本票正式接收

三条强制场景及AT-006/021/025中本票承担职责均pass，状态done。逐项输入、预期、观察、精确构建与证据见仓库根`docs/implementation-records/2026-12-07-dev13-acceptance.md`。12项本次真实浏览器场景与当前376 API/138 Web/33 Desktop门槛通过；不代替DEV04/27的文件导入/原生选择器或DEV17/18/32的整体发布验收。

## DEV-14 搜索、活动游标与可信运行观察

原件：[docs/tickets/dev-14.md](docs/tickets/dev-14.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-12
需求：FR-031、FR-052、FR-054、FR-055、FR-061
验收：AT-014、AT-029、AT-031、AT-035

### 历史实施进度（2026-12-05）

搜索、活动记录与游标同步已实现。

未关闭：参考硬件性能、真实运行观察联合验收与汇总待关闭。

证据位置（相对于项目仓库根目录）：`experiments/dev-14/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

让用户查找工作变化，并在断线时保留可靠的最后观察。

运行标签仅有可信 adapter 事件才更新，外部失联不改变 owner 或任务进度。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-12](docs/tickets/dev-12.md)。

输出：项目搜索/过滤、事务审计、增量游标、在线刷新与过期提示。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 同毫秒并发提交和分页不漏事件，重复页不重复展示；失败事务不留成功事件。
- [ ] 断网保留内容与最后同步时间，重连先取最新再写；轮询不调用模型或唤醒 session。
- [ ] 目标规模数据集记录延迟/体积和限额；数据库不可用、超限、限流分别明确失败，不丢输入。

逐项承担 AT-014、AT-029、AT-031、AT-035；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-02 本地实现阶段证据

已实现迁移20的事务元数据活动、固定提交边界与可续用检查点、增量摘要/完整正文搜索、10秒本地刷新与可选5秒状态核对、断线保留和写前恢复、120项卡片/分类窗口。首次读取及过期恢复均在读取对象前取得活动边界，避免最新100条窗口遗漏中间提交。外部运行仍未知；轮询不调用 provider，不推断 Done。

阶段说明与复现位于代码仓库 `experiments/dev-14/README.md`：12项真实界面场景、4项审查回归及独立写进程竞争通过；审查3个P2均先取得失败再修复，未循环复审。已有DEV01–13/26真实界面回归全部通过，工具同步/OAuth原有未执行项保留。当前完整检查105项API、18项纯客户端、1项桌面测试及类型/构建/118操作文档契约通过。

合成10项目×10000卡片/2000分类、120040活动、5个真实授权身份/2个浏览器窗口：最后同规模复测首屏1873ms；40次读p95为278ms、20次写9ms；真正并发50次读p95为349ms、5次写373ms。原始延迟、体积和失败基线全部保留。实际为32逻辑CPU/128GiB机器，**4vCPU/8GiB/SSD参考硬件验证未执行**，不作为整体发布完成证据。

下游DEV24可接收本阶段接口和本机证据继续实施。票的原排期基线不因本地阶段测试改写为整体验收完成；参考硬件门槛留给DEV17真实环境验证。


#### 2026-12-07 本地剩余工作阶段

FR-052 搜索一致性已复现并修复；专项用例 apps/api/test/search-semantics.test.ts。AT-035 参考硬件性能仍待复核，原活动/审计验收不由该用例替代。 逐项依据及限制见仓库根 `docs/implementation-records/2026-12-07-remaining-work.md`，界面证据 `experiments/dev-32/evidence/candidate-smoke.json`。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。

#### 目标规模启动回归

真实安装包复测10万票+2万分类，旧启动校验返回BACKUP_GRAPH_LIMIT。已以专项RED/GREEN修复12万顶点预算，超界仍拒绝，8项相关回归及完整376 API/138 Web/33 Desktop通过。新候选实际重开目标规模成功；本机首屏2567ms略超2500ms目标，读/写p95为304/15ms，并发读/写388/434ms，保留差距而不计全性能通过。参考VM结果待执行。证据见仓库根`experiments/dev-32/evidence/installed-scale-host-fixed-2026-12-07/scale-results.json`。


#### 2026-12-07 独立Windows与性能后续接收

独立Windows11 Enterprise Evaluation26300、4vCPU/8GiB标准非管理员环境已实际执行。精确候选39d1d685（包身份见仓库根`experiments/dev-32/evidence/outline-reviewed-package-2026-12-07.json`）正常默认用户目录安装、随包Node、原生CLI初始化与隔离证明、重开、保数据卸载/重装均pass；原始第一票ID保留。真实host升级/回退/清理8项亦pass。数据目录参数遗漏是验收驱动错误，原始失败保留，修正驱动并断言实际失败原因后通过，未放松产品保护。

相同10项目/10万票/2万分类/120040事件、5授权身份/2窗口，结构索引与可见摘要补载后，项目导航首屏1571ms（复测1412ms），复测第二窗口1354ms、总读p9556ms、写26ms、并发读125ms/写147ms。但首次中文检索2188ms、原生冷启动含浏览器12262ms仍有差距，单独记录，不由总p95掩盖。证据`experiments/dev-32/evidence/outline-profile-2-clean-scale-2026-12-07.json`；诊断与后续修复见根`docs/implementation-records/2026-12-07-reference-performance.md`。

本次通过范围不含物理双击、真实下载安全提示、原生选择器、外部辅助技术、公开发布及完整安装到协作复盘组合闭环。逐AT新增pass/fail/not_run子场景在根验收台账中保留；整票不自动完成。


#### 最终映射读取与指南交付复核

同程序4f6008a4实际参考VM：项目首屏1435ms、第二窗口1327ms、首次中文检索487ms（后续11–12ms），总读p9538ms/写25ms，并发读100ms/写122ms；完整原生冷启动10863ms仍留差距。每连接最多1GiB只读映射，不改变WAL/FULL、迁移或任何完整性校验。385 API/143 Web/33 Desktop与恢复旧凭据字节清理均pass；映射独立审查无新问题。证据sqlite-mapped-*。

指南修正候选仅修正指南和源码副本，3079文件与ZIP CRC、382源码快照已校验；全部程序/安装器/依赖/资产与已验VM程序字节相同。本机新位置真实安装、安装文件逐一校验及6浏览器检查pass；该最终ZIP重新VM复核尚在等待当前Windows UAC，原VM已正常关机，不写为该ZIP已在干净VM重新安装。交付方式也待用户选择，无提交/推送/公开发布。当前根候选复核文档与逐AT机器台账保留完整身份及范围。

### 2026-12-08 最终接收

本票已关闭。用户豁免和逐票接收依据见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。历史未跑/失败记录保持原值。

## DEV-15 完整逻辑导出、预检和隔离恢复

原件：[docs/tickets/dev-15.md](docs/tickets/dev-15.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-11、DEV-14、DEV-25、DEV-26、DEV-27、DEV-30、DEV-31
需求：FR-062、FR-063、FR-084、FR-103、FR-114
验收：AT-032、AT-048、AT-067、AT-078

### 实际实施进度（2026-12-05）

导出与逻辑恢复已完成独立审查修复和本地阶段验证。

未关闭：共享 AT078 的分发升级部分待 DEV16/发布验收；真实 provider、干净机和人工保存对话框仍独立未验证。

证据位置（相对于项目仓库根目录）：`experiments/dev-15/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

提供不含秘密且能还原完整关联的本地逻辑备份，覆盖新增会话与决定数据。

逻辑导出不替代 SQLite 与附件一致性备份；未知交付状态必须对账。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-11](docs/tickets/dev-11.md), [DEV-14](docs/tickets/dev-14.md), [DEV-25](docs/tickets/dev-25.md), [DEV-26](docs/tickets/dev-26.md), [DEV-27](docs/tickets/dev-27.md), [DEV-30](docs/tickets/dev-30.md), [DEV-31](docs/tickets/dev-31.md)。

输出：带 schema/hash 的导出包、项目 Markdown、附件清单、空 workspace 事务恢复与预检报告。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 项目/父子卡/收口/文档/经验/工具清单/session 绑定/决定交付及背景附件全部可核对。
- [x] 篡改 hash、环、丢失附件、跨项目引用、非空目标拒绝；失败不污染既有数据。
- [x] 恢复停用活跃执行并递增 epoch，历史身份不获新权限；不带秘密、不自动重放 pending handback 或启动 AI。

逐项承担 AT-032、AT-048、AT-067、AT-078；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

本地逻辑恢复阶段证据已接收（2026-12-05）：285 API /45 web /10 desktop完整检查与9组实际窗口场景通过。共享AT078的升级部分仍为not_run，保留整票in_progress；不把本地验证当作真实provider、干净机或发布通过。

## DEV-16 SQLite 一致性备份、恢复与升级回滚

原件：[docs/tickets/dev-16.md](docs/tickets/dev-16.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-15、DEV-21
需求：FR-063、FR-090、FR-105、FR-114
验收：AT-033、AT-054、AT-069、AT-078

### 实际实施进度（2026-12-05）

本机备份、隔离恢复、升级保护及审查修复已有38项专项、9项窗口和5项进程验证通过。

未关闭：安装包替换/卸载、干净机及生产级灾备验收仍未实测；3项次要问题保留。

证据位置（相对于项目仓库根目录）：`experiments/dev-16/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

覆盖本地数据库、附件和安装升级的数据生命周期。

不得要求用户安装 PostgreSQL、Docker 或开发工具；恢复不会自动继续外部 AI。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-15](docs/tickets/dev-15.md), [DEV-21](docs/tickets/dev-21.md)。

输出：一致性备份命令、隔离恢复演练、升级前备份/迁移校验/失败回退和操作说明。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 含 WAL 的写入期间备份保持一致，在隔离目录恢复后引用、附件和数量匹配。
- [x] 模拟损坏、空间不足、不兼容 schema 和缺失凭据，明确失败并保留原数据。
- [ ] 应用重启和安装升级保留用户数据；迁移失败安全回退；卸载默认保留数据并提供明确另行清理选择。

逐项承担 AT-033、AT-054、AT-069、AT-078；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 可靠性修复接收（2026-12-06）

历史schema1/26真实加密归档的隔离迁移、原件字节不变及篡改拒绝已通过28项相关测试，并经一次独立审查接收。无dist源码完整回归345 API/133 web/18 desktop通过，见仓库根`docs/implementation-records/2026-12-06-review-reliability-fixes.md`。本票仍in_progress：升级恢复点管理/私有点取回已另阶段接收；真实安装/升级/卸载/干净机与生产灾备由用户手动复核（not_run），不能计pass。


### 升级恢复点本地接收（2026-12-07）

原生入口支持显式归档保留及原密钥取回独立停用副本，不自动删备份或覆盖当前工作区。一次独立审查及一轮实质修复接收，14个新故障负例RED→GREEN；完整370 API/133 web/31 desktop与类型/构建/文档、10Python审计通过。精确证据见仓库根`experiments/dev-16/evidence/upgrade-point-management.json`。实际窗口交互、安装/升级/卸载/干净机及生产灾备仍由用户手动复核，not_run不变；保留3项本轮次要问题，本票仍in_progress。

## DEV-17 本地安全、并发与端到端验收

原件：[docs/tickets/dev-17.md](docs/tickets/dev-17.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-13、DEV-14、DEV-16、DEV-24、DEV-25、DEV-26、DEV-27、DEV-28、DEV-29、DEV-30、DEV-31、DEV-19、DEV-20
需求：FR-001、FR-030、FR-034、FR-041、FR-060、FR-063、FR-082、FR-087、FR-115、FR-116
验收：AT-001、AT-008、AT-013、AT-016、AT-017、AT-021、AT-022、AT-023、AT-028、AT-030、AT-032、AT-033、AT-034、AT-035、AT-046、AT-051、AT-079、AT-080

### 历史实施进度（2026-12-06）

已开始本地安全整合：历史同步幂等实际缺口4项失败已复现并修复，15项命令专项及341 API/125 web/18 desktop完整回归通过；包含权限撤销、并发等待者、原结果重放、真实文件数据库关闭重开及等待不持锁。本地阶段经独立审查及一次修复接收，15项专项通过；真实provider与安装验收已移交用户手动复核（not_run），不代表真实provider或整票验收完成。

未关闭：本阶段独立复核、跨模块整体验收、真实Codex/两目录及安装环境证据仍未关闭。依赖模块的本地阶段成果可供此有界验证使用，不把其未关闭整票验收豁免。

证据位置（相对于项目仓库根目录）：`experiments/dev-17/README.md`、`experiments/dev-17/evidence/local-integration.json`。完整口径见[实施进度](docs/15-implementation-progress.md)。本地子场景通过不自动勾选下方整票验收。

### 目的和边界

在完整本地系统上验证授权、事务与同 owner 继续工作，不以文档校验替代软件验收。

真实 provider 证据须注明版本和获授权测试目录；fixture 通过不能宣称外部已有桌面聊天可接管。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-13](docs/tickets/dev-13.md), [DEV-14](docs/tickets/dev-14.md), [DEV-16](docs/tickets/dev-16.md), [DEV-24](docs/tickets/dev-24.md), [DEV-25](docs/tickets/dev-25.md), [DEV-26](docs/tickets/dev-26.md), [DEV-27](docs/tickets/dev-27.md), [DEV-28](docs/tickets/dev-28.md), [DEV-29](docs/tickets/dev-29.md), [DEV-30](docs/tickets/dev-30.md), [DEV-31](docs/tickets/dev-31.md), [DEV-19](docs/tickets/dev-19.md), [DEV-20](docs/tickets/dev-20.md)。

输出：需求到回归证据表、安全与故障注入结果、两目录协作及真实 managed thread 端到端报告。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 执行 origin/Host/loopback/CSRF、撤销 token、路径越界、脚本正文、秘密日志和跨项目访问负例。
- [ ] 执行并发 start/依赖环/旧 epoch/旧 context/原子 complete、SQLite 重启与恢复演练。
- [ ] 完整走通提问→保存→同 thread 交回→可信事件→重启对账；无重复发送、归属不变、父卡不自动 Done。

逐项承担 AT-001、AT-008、AT-013、AT-016、AT-017、AT-021、AT-022、AT-023、AT-028、AT-030、AT-032、AT-033、AT-034、AT-035、AT-046、AT-051、AT-079、AT-080；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 契约核对交接（2026-12-06）

GAP20-HISTORY-KEY：history/sync的机器契约现明确要求Idempotency-Key，但DEV20核对时路由未强制执行命令收据。现已补实现并通过本地50项整合，见仓库根`experiments/dev-17/README.md`；本地阶段经独立审查及一次修复接收，15项专项通过；真实provider与安装验收已移交用户手动复核（not_run）。由DEV-24实现、DEV-17验收，须先复现无/非法key、同key不同body、原结果重放及撤权负例，保持线程关联和无重复事件；详见[DEV-20差异记录](docs/17-dev20-local-contract-audit.md)。整项软件AT未计pass，不因文档审计通过关闭。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。


#### 2026-12-07 Agent接手独立开发与真实验收

已补真实provider发送/续接/审批/问答/steer/单写者/丢回执对账，以及真实候选隔离安装生命周期；完整门槛及独立干净机/参考硬件/辅助技术仍未收口。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。


#### 2026-12-07 独立Windows与性能后续接收

独立Windows11 Enterprise Evaluation26300、4vCPU/8GiB标准非管理员环境已实际执行。精确候选39d1d685（包身份见仓库根`experiments/dev-32/evidence/outline-reviewed-package-2026-12-07.json`）正常默认用户目录安装、随包Node、原生CLI初始化与隔离证明、重开、保数据卸载/重装均pass；原始第一票ID保留。真实host升级/回退/清理8项亦pass。数据目录参数遗漏是验收驱动错误，原始失败保留，修正驱动并断言实际失败原因后通过，未放松产品保护。

相同10项目/10万票/2万分类/120040事件、5授权身份/2窗口，结构索引与可见摘要补载后，项目导航首屏1571ms（复测1412ms），复测第二窗口1354ms、总读p9556ms、写26ms、并发读125ms/写147ms。但首次中文检索2188ms、原生冷启动含浏览器12262ms仍有差距，单独记录，不由总p95掩盖。证据`experiments/dev-32/evidence/outline-profile-2-clean-scale-2026-12-07.json`；诊断与后续修复见根`docs/implementation-records/2026-12-07-reference-performance.md`。

本次通过范围不含物理双击、真实下载安全提示、原生选择器、外部辅助技术、公开发布及完整安装到协作复盘组合闭环。逐AT新增pass/fail/not_run子场景在根验收台账中保留；整票不自动完成。


#### 最终映射读取与指南交付复核

同程序4f6008a4实际参考VM：项目首屏1435ms、第二窗口1327ms、首次中文检索487ms（后续11–12ms），总读p9538ms/写25ms，并发读100ms/写122ms；完整原生冷启动10863ms仍留差距。每连接最多1GiB只读映射，不改变WAL/FULL、迁移或任何完整性校验。385 API/143 Web/33 Desktop与恢复旧凭据字节清理均pass；映射独立审查无新问题。证据sqlite-mapped-*。

指南修正候选仅修正指南和源码副本，3079文件与ZIP CRC、382源码快照已校验；全部程序/安装器/依赖/资产与已验VM程序字节相同。本机新位置真实安装、安装文件逐一校验及6浏览器检查pass；该最终ZIP重新VM复核尚在等待当前Windows UAC，原VM已正常关机，不写为该ZIP已在干净VM重新安装。交付方式也待用户选择，无提交/推送/公开发布。当前根候选复核文档与逐AT机器台账保留完整身份及范围。

### 2026-12-08 最终接收

本票已关闭。用户豁免和逐票接收依据见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。历史未跑/失败记录保持原值。

## DEV-18 安装用户试跑、文档与本地发布交接

原件：[docs/tickets/dev-18.md](docs/tickets/dev-18.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-17、DEV-32
需求：FR-044、FR-053、FR-062、FR-063、FR-085、FR-087、FR-088、FR-089、FR-090、FR-091、FR-105、FR-116
验收：AT-025、AT-027、AT-032、AT-033、AT-049、AT-051、AT-052、AT-053、AT-054、AT-055、AT-069、AT-080

### 历史实施进度（2026-12-05）

安装用户试跑与发布交接尚未执行完成。

未关闭：依赖整体验收、安装包和用户试跑。

证据位置（相对于项目仓库根目录）：`AI-Collaboration-Board-Docs/docs/tickets/dev-18.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

以干净普通用户环境中的真实安装和第一条协作闭环判断是否可发布。

只发布实际验证的 OS/架构包；主路径失败不以命令行开发启动代替通过。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-17](docs/tickets/dev-17.md), [DEV-32](docs/tickets/dev-32.md)。

输出：中英安装/升级/恢复/卸载文档、试跑记录、MIT 与第三方声明、可验证下载与源码入口、已知限制。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 普通用户下载并双击安装，无 Node/Postgres/Docker/注册/支付前置，完成创建项目和第一票及手动复盘。
- [ ] 按文档验证启动、重启、升级、恢复、卸载保留数据；语言切换和键盘/390px 核心流程可用。
- [ ] 核对真实仓库/安装包链接和许可；占位链接不得标已发布；逐项记录 AT 的 pass/fail/not_run 与未验证平台。

逐项承担 AT-025、AT-027、AT-032、AT-033、AT-049、AT-051、AT-052、AT-053、AT-054、AT-055、AT-069、AT-080；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

#### 2026-12-07 交付说明与独立安装子项

已开始中英用户指南与本地交接：仓库根`docs/windows-user-guide.zh-CN.md`、`docs/windows-user-guide.en.md`，随候选包交付。涵盖安装与第一票、AI授权边界、未知决定核对、升级、加密备份、独立恢复、卸载保数据及已知限制。独立Windows标准用户安装与第一票、重开、卸载保数据、重装同票已实际执行，证据`experiments/dev-32/evidence/baseline-before-search-performance-clean-windows-2026-12-07.json`。此证据不包含公开下载/物理双击、原生选择器、外部读屏或最终用户试跑；性能另有失败基线与修复复测，不因安装pass提升为发布通过。前置票及上述完整强制场景仍开放。

### 2026-12-08 最终接收

本票已关闭。用户豁免和逐票接收依据见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。历史未跑/失败记录保持原值。

## DEV-19 复盘、经验与权威原件契约核对

原件：[docs/tickets/dev-19.md](docs/tickets/dev-19.md)


状态：done。类型：documentation。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：无
需求：FR-070、FR-071、FR-072、FR-073、FR-074、FR-075、FR-076、FR-077、FR-096、FR-101、FR-102
验收：AT-036、AT-037、AT-038、AT-039、AT-040、AT-041、AT-042、AT-043、AT-060、AT-065、AT-066

### 实际实施进度（2026-12-06）

现有0.14契约的文档复核已接收；逐项差异、当前FR/AT代码责任和实施缺口均有明确去向。一次独立审查发现5项实质审计漏检，均经RED→GREEN修复，保留2项次要问题。本票done仅指文档责任，不勾选软件验收矩阵。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-06-contract-baseline-audit.md`、`AI-Collaboration-Board-Docs/contracts/contract-audit-verification.json`。完整口径见[实施进度](docs/15-implementation-progress.md)。历史同步GAP20-HISTORY-KEY由DEV-24/17落实；真实provider、安装和用户试跑仍未由本票验证。

### 目的和边界

核对本轮已写入的 ADR-0006/0007 范围、严格契约及 DEV-30 输入，接收可定位的差异关闭证据。此票是独立的文档复核任务，不要求重新设计或阻挡其他已明确范围的实验和基础开发。

文档复核：planned 表示仍需接收当前基线的差异关闭证据；保留 ID 不继承旧四栏/知识强制规则。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：无。

输出：来源范围、手动复盘、零产出、候选审批/落实、索引和错误/幂等/权限的审阅差异表。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 确认复盘附任务或看板，根层索引引用唯一记录，永不增加状态列；同范围最多一个开放复盘。
- [x] 核对外部明确发起可经 API 回写，无网页二次创建；零产出允许最小回执。
- [x] 对照严格 schema/接口及恢复字段消除缺口，每项实施和回归交给 DEV-07/30/15，不能仅将本票文档完成视为软件通过。

逐项承担 AT-036、AT-037、AT-038、AT-039、AT-040、AT-041、AT-042、AT-043、AT-060、AT-065、AT-066；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

从仓库根执行 `npm run docs:build`、`npm run docs:check`；另执行上述语义差异走查。构建仅检查文档结构与引用，不能标记软件 AT 为 pass。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

## DEV-20 本地产品与领域接口基线核对

原件：[docs/tickets/dev-20.md](docs/tickets/dev-20.md)


状态：done。类型：documentation。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：无
需求：FR-080、FR-081、FR-082、FR-083、FR-084、FR-085、FR-086、FR-087、FR-090、FR-091、FR-098、FR-099、FR-100、FR-103、FR-116
验收：AT-044、AT-045、AT-046、AT-047、AT-048、AT-049、AT-050、AT-051、AT-054、AT-055、AT-062、AT-063、AT-064、AT-067、AT-080

### 实际实施进度（2026-12-06）

现有0.14契约的文档复核已接收；逐项差异、当前FR/AT代码责任和实施缺口均有明确去向。一次独立审查发现5项实质审计漏检，均经RED→GREEN修复，保留2项次要问题。本票done仅指文档责任，不勾选软件验收矩阵。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-06-contract-baseline-audit.md`、`AI-Collaboration-Board-Docs/contracts/contract-audit-verification.json`。完整口径见[实施进度](docs/15-implementation-progress.md)。历史同步GAP20-HISTORY-KEY由DEV-24/17落实；真实provider、安装和用户试跑仍未由本票验证。

### 目的和边界

对本轮已重写的本地 v0.14 契约执行独立一致性/负例走查并接收证据；旧 50 操作 API 不能直接作为实施完成标准。已明确的安装、adapter 实验与本地基础不等待未来无界设计。

本票只完成现有基线的证据复核；SQLite 为本地默认，外壳技术由 DEV-21 有界实验决定。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：无。

输出：本地身份/SQLite/嵌套/会话/工具/恢复严格 schema、API/OpenAPI 一致性差异表，实施映射和禁止旧路由误用清单。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 每个当前 FR/AT 都有真实实施与验收责任票；旧自助注册、部署前置、四栏和释放式交回描述已替换。
- [x] 核对新增读写的请求响应、鉴权、版本/幂等/错误和事件关联，不允许只有自由 JSON 占位。
- [x] 运行文档构建与校验并记录覆盖；定义软件门槛交给 DEV-22..32，不把结构校验通过写成业务实现完成。

逐项承担 AT-044、AT-045、AT-046、AT-047、AT-048、AT-049、AT-050、AT-051、AT-054、AT-055、AT-062、AT-063、AT-064、AT-067、AT-080；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

从仓库根执行 `npm run docs:build`、`npm run docs:check`；另执行上述语义差异走查。构建仅检查文档结构与引用，不能标记软件 AT 为 pass。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

## DEV-21 双击安装与桌面外壳有界技术实验

原件：[docs/tickets/dev-21.md](docs/tickets/dev-21.md)


状态：done。类型：spike。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：无
需求：FR-090、FR-105、FR-116
验收：AT-054、AT-069、AT-080

### 历史实施进度（2026-12-05）

安装与桌面外壳有实际实验记录。

未关闭：干净 Windows 验证由用户选择跳过；不计为通过；生产分发验收仍未完成。

证据位置（相对于项目仓库根目录）：`experiments/dev-21/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

在投入功能开发前证明可分发本地应用的启动与升级路径，并选择桌面外壳。

只做 bootstrap 骨架，不完成产品功能；不能用 npx/npm 命令冒充首版安装主路径。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：无。

输出：至少两个候选的简短评估和一个最小安装包；固定目标 OS/架构、Node 打包、启动/退出/单实例/升级/清理 ADR 与后续发布检查表。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 建议实验预算两工作日；超出时记录未证实项和下一决策点，不以期限宣称完成；优先当前 Windows 普通用户环境，产出可双击安装启动的包并自动打开受保护工作台。
- [ ] 目标机无系统 Node、数据库、Docker 或管理员开发环境仍能启动；端口占用、重复启动、服务崩溃可恢复。
- [ ] 升级样例保留包外数据，卸载默认保留数据；若候选失败给复现证据、替代选择和明确阻断项。

逐项承担 AT-054、AT-069、AT-080；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

按上述实验场景记录实际安装/adapter 命令、工具版本、隔离目录、脱敏输出和复现步骤；若试验修改源码，执行根目录 `npm run typecheck`、`npm test`、`npm run build`。不得以 fixture 代替指定的真实运行证据。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-01 执行记录

实际生成Windows x64 bootstrap安装包，16项安装/HTTP及7项外壳生命周期场景通过。独立干净机由用户明确要求跳过，保留not_run，开发继续；现代生产壳、完整发布及图形化清理仍未验收。仓库报告：`experiments/dev-21/README.md`、`docs/2026-12-01-dev21-dev23-evidence.md`。不改done。

### 2026-12-08 最终接收

本票已关闭。用户豁免和逐票接收依据见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。历史未跑/失败记录保持原值。

## DEV-22 本地服务安全启动与 SQLite 基础迁移

原件：[docs/tickets/dev-22.md](docs/tickets/dev-22.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-21
需求：FR-080、FR-081、FR-082、FR-087、FR-115
验收：AT-044、AT-045、AT-046、AT-051、AT-079

### 实际实施进度（2026-12-05）

本地服务安全启动与 SQLite 基础迁移已实现。

当前接收：回环服务、目录/凭据安全及SQLite事务迁移逐项接收。其他票共享AT及发布仍独立开放。

证据位置（相对于项目仓库根目录）：`experiments/dev-22/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

把已有 PostgreSQL 健康检查骨架变为可由安装器管理的安全本地服务和持久基础。

不开放 LAN 或远程访问，不允许浏览器执行任意 shell；后续领域迁移使用同一迁移框架。本轮 0.14 契约为输入，遇明确字段缺口就地补齐并记录，不将 DEV-19/20 变为无界设计等待。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-21](docs/tickets/dev-21.md)。

输出：仅 loopback listener、随机端口/受保护 bootstrap owner 会话、Host/Origin/CSRF 校验、SQLite 版本化迁移和包外数据目录、受控项目文件访问。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 拒绝 LAN、非允许 Origin/Host、无效会话和跨源写入；bootstrap 秘密不出现在 URL/日志/项目共享文本。
- [x] SQLite 初始化幂等，事务/外键/WAL/锁等待策略确定；首次运行和迁移中断重试不损坏数据，无外部 Postgres 依赖。
- [x] 路径经授权目录与真实路径校验，符号链接/目录穿越不能读取范围外文件；provider 凭据保存在安全存储，浏览器不持有长期秘密。

逐项承担 AT-044、AT-045、AT-046、AT-051、AT-079；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；实施阶段不自动接收；本票当前接收以末尾逐项记录为准。

### 2026-12-01 执行记录

用户要求跳过干净机项后进入实现。SQLite三次版本迁移、本机配对/会话/logout、严格Host/Origin/CSRF、Windows私有DACL/DPAPI及原生句柄目录检查已有真实测试，编译服务跨进程重启保留会话/项目/幂等记录。安装整合、原生选择器及完整发布未验收。仓库报告：`experiments/dev-22/README.md`。不改done。


### 2026-12-07 逐项范围接收

本票强制场景与所承担AT职责已接收为done，输入/预期/观察/pass与准确证据见仓库根`docs/implementation-records/2026-12-07-foundation-scope-acceptance.md`。历史阶段未关闭说明保留为当时状态；不由本票完成推断其他票、用户试跑或公开发布完成。

## DEV-23 Codex App Server 兼容性与单写者实验

原件：[docs/tickets/dev-23.md](docs/tickets/dev-23.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：无
需求：FR-106、FR-108、FR-116
验收：AT-070、AT-072、AT-080

### 实际实施进度（2026-12-05）

Codex 协议兼容与单写者已有实验记录。

未关闭：真实 provider 对话、审批和续接的完整验收待关闭。

证据位置（相对于项目仓库根目录）：`experiments/dev-23/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

在开发聊天组件前证明支持的 App Server 协议和本应用管理 thread 的完整往返。

必须基于实际支持版本并保留官方协议依据；不可假设官方 iframe 或猜测 codex:// 指定聊天深链。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：无。

输出：建议预算两工作日的版本矩阵、适配器请求/事件 transcript、能力声明、managed/imported 区分、失败和单写者策略。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 在获授权空测试目录创建 managed thread，读历史、发起 turn、收到问题并继续同 thread；记录 thread/turn/request ID 和脱敏事件。
- [ ] 验证 idle turn/start、busy expectedTurnId steer、工具 approval 和输入 request 响应；旧 request、busy 不支持与并发客户端明确失败。
- [ ] 断线后恢复历史并对账未知发送；外部桌面已有 thread 导入/原应用打开单独验证，未证实能力关闭。

逐项承担 AT-070、AT-072、AT-080；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

按上述实验场景记录实际安装/adapter 命令、工具版本、隔离目录、脱敏输出和复现步骤；若试验修改源码，执行根目录 `npm run typecheck`、`npm test`、`npm run build`。不得以 fixture 代替指定的真实运行证据。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-01 执行记录

真实CLI 0.167.0/0.172.0已运行；managed同thread往返、输入request、工具审批实际执行、busy steer、历史恢复、未知发送边界及本地跨进程锁已取证。外部桌面导入/打开与绕过adapter的写者隔离未证实，能力关闭。仓库报告：`experiments/dev-23/README.md`。不改done。


#### 2026-12-07 Agent接手独立开发与真实验收

专用认证真实App Server初始化、受管绑定、单写者竞争及释放、原thread重启续接已通过；协议可选execpolicy建议和local环境标记的单次批准兼容已修复。整票其余场景仍开放。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。


#### 2026-12-07 独立Windows与性能后续接收

独立Windows11 Enterprise Evaluation26300、4vCPU/8GiB标准非管理员环境已实际执行。精确候选39d1d685（包身份见仓库根`experiments/dev-32/evidence/outline-reviewed-package-2026-12-07.json`）正常默认用户目录安装、随包Node、原生CLI初始化与隔离证明、重开、保数据卸载/重装均pass；原始第一票ID保留。真实host升级/回退/清理8项亦pass。数据目录参数遗漏是验收驱动错误，原始失败保留，修正驱动并断言实际失败原因后通过，未放松产品保护。

相同10项目/10万票/2万分类/120040事件、5授权身份/2窗口，结构索引与可见摘要补载后，项目导航首屏1571ms（复测1412ms），复测第二窗口1354ms、总读p9556ms、写26ms、并发读125ms/写147ms。但首次中文检索2188ms、原生冷启动含浏览器12262ms仍有差距，单独记录，不由总p95掩盖。证据`experiments/dev-32/evidence/outline-profile-2-clean-scale-2026-12-07.json`；诊断与后续修复见根`docs/implementation-records/2026-12-07-reference-performance.md`。

本次通过范围不含物理双击、真实下载安全提示、原生选择器、外部辅助技术、公开发布及完整安装到协作复盘组合闭环。逐AT新增pass/fail/not_run子场景在根验收台账中保留；整票不自动完成。


#### 最终映射读取与指南交付复核

同程序4f6008a4实际参考VM：项目首屏1435ms、第二窗口1327ms、首次中文检索487ms（后续11–12ms），总读p9538ms/写25ms，并发读100ms/写122ms；完整原生冷启动10863ms仍留差距。每连接最多1GiB只读映射，不改变WAL/FULL、迁移或任何完整性校验。385 API/143 Web/33 Desktop与恢复旧凭据字节清理均pass；映射独立审查无新问题。证据sqlite-mapped-*。

指南修正候选仅修正指南和源码副本，3079文件与ZIP CRC、382源码快照已校验；全部程序/安装器/依赖/资产与已验VM程序字节相同。本机新位置真实安装、安装文件逐一校验及6浏览器检查pass；该最终ZIP重新VM复核尚在等待当前Windows UAC，原VM已正常关机，不写为该ZIP已在干净VM重新安装。交付方式也待用户选择，无提交/推送/公开发布。当前根候选复核文档与逐AT机器台账保留完整身份及范围。

## DEV-24 内嵌 Codex 对话、审批与运行事件

原件：[docs/tickets/dev-24.md](docs/tickets/dev-24.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-23、DEV-06、DEV-12
需求：FR-106、FR-108
验收：AT-070、AT-072

### 实际实施进度（2026-12-05）

内嵌对话、审批及事件的本地实现已具备。

未关闭：真实登录后的对话/审批/事件联合验收未完成；登录本身不等于验证通过。

证据位置（相对于项目仓库根目录）：`experiments/dev-24/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

以本地 App Server adapter 提供任务内主对话入口和正确的 provider 审批通道。

不声称可接管任意桌面聊天；认证与能力失败清楚区分；turn 完成不修改任务完成状态。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-23](docs/tickets/dev-23.md), [DEV-06](docs/tickets/dev-06.md), [DEV-12](docs/tickets/dev-12.md)。

输出：能力化 session 绑定管理、历史分页/流式 item、输入/steer、审批/待回答 UI、可信 runtime 与最后观察时间。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 任务详情打开绑定 thread，桌面侧面板与窄屏独立视图可读写；刷新后绑定和历史可恢复。
- [ ] approval/用户输入按正确 request ID 回应，过期请求不可误发普通 prompt；busy 时明确选择追加本轮或等空闲。
- [ ] 第二写者拒绝或协调为只读；连接断开保留历史并标未知；仅链接的 session 保留打开/复制能力且禁用不支持发送。

逐项承担 AT-070、AT-072；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 契约核对交接（2026-12-06）

GAP20-HISTORY-KEY：history/sync的机器契约现明确要求Idempotency-Key，但DEV20核对时路由未强制执行命令收据。现已补实现并通过本地50项整合，见仓库根`experiments/dev-17/README.md`；本地阶段经独立审查及一次修复接收，15项专项通过；真实provider与安装验收已移交用户手动复核（not_run）。由DEV-24实现、DEV-17验收，须先复现无/非法key、同key不同body、原结果重放及撤权负例，保持线程关联和无重复事件；详见[DEV-20差异记录](docs/17-dev20-local-contract-audit.md)。整项软件AT未计pass，不因文档审计通过关闭。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-02 本地实施记录（进行中）

已接入固定0.172.0原生依赖、应用独立受保护CODEX_HOME、真实OS单写者、连接代次/原request路由、迁移21的受管绑定/消息/事件/请求/发送意图。owner原生目录选择不接受浏览器路径；绑定null创建本应用thread，非null只认本机registry。认证独立且显式，设备登录代码仅在受owner鉴权的内存/响应里，支持精确取消当前登录，不读取桌面认证。

发送前持久化意图，发帧前再次校验实际归属/epoch/当前snapshot/thread/目录/lease；数据库事务不跨provider等待。断线保留历史、最后可信观察和原输入，发送未知不盲重放。审批原件不完整、截断、只读目录或持续授权请求不可批准；拒绝及完整原问题回答不转普通prompt。模型一轮结束不修改票进度。

真实原生API已验证独立空thread创建、同key重放不多建thread、第二进程OS锁拒绝及实际应用重启unknown；真实界面已验证中文/组合输入、原生草稿重启、实际clipboard ID及390px独立对话。0.172.0的首消息前空thread重启可能不能resume；明确替代空对话只在服务端确认没有发送/未决输入或交互观察时开放，并保留不可变旧绑定。

代码仓库 `experiments/dev-24/evidence` 保留脱敏原生/API/界面证据；协议fixture单测与真实provider实测分列。**独立产品认证后的模型start/steer、实际审批/问题往返、人工目录选择仍未执行；本票未完成验收。** DEV23的旧实验往返不替代本产品路径证明。

#### 目录隔离核查与安全门禁

实际命令标记证明：未配置Windows运行隔离时，legacy readOnly和单独命名权限均可能读取授权目录外标记；unelevated模式拒绝split-read，elevated报告updateRequired。没有执行官方setup，也没有因此降低隔离要求。旧api-results/ui-results为发现此问题前的基线，不能作为现有安全路径通过证据。

当前原生broker使用独立随机命名deny-by-default权限，验证inside/control/outside/junction后才允许建立或恢复thread；逐次写入仍检查当前目录证明。证明绑定连接，断开即失效；认证或caller确认均不能替代。目录政策显式排除本应用私有数据和桌面凭据目录，规范路径别名同样排除。

一次独立审查发现2项P1及1项P2，已以RED→GREEN单次修复：审批的扩展权限/远程环境/网络上下文和不支持的决定关闭批准；宽泛目录不能访问受保护桌面存储；回答未知后即时显示原请求核对入口，不必刷新页面。全套DEV01–14/26实际UI及DEV14审查回归通过。新增实际原生安全门禁2项、当前实际安全UI5项通过；回答retry另作明确合成UI协议fixture，不冒充真实provider往返。

官方Windows隔离配置会改变OS安全状态，待owner明确批准后才执行 `experiments/dev-24/configure-windows.mjs --configure-windows-isolation`。隔离正向验证、独立产品登录、模型/审批/提问往返和人工目录选择仍not_run；继续开发独立依赖业务。本票状态保持进行中，未获发布豁免。

#### 已授权配置后的实际MXC验证

owner已明确允许官方Windows隔离配置。旧elevated配置请求实际拒绝，诊断要求`:root`读取权限；失败证据保留，未降低实际执行的目录要求。核对固定0.172.0后启用其明确支持的MXC模式，实际readiness ready，不使用不安全的legacy回退。原生12项读写/对照/越界/junction/受保护子目录及别名拒绝验证通过，另检查自有标记内容未被部分写入改变。

原生broker在创建thread前完成实际验证；认证/单写者/浏览器确认不能替代目录证明。MXC继承管道造成的实际退出超时已复现并修复：观察原生进程退出后再关闭所属管道，随后释放lease。当前安全路径原生API4项、实际界面6项通过，包括重启unknown、同key、实际clipboard及明确空对话替代；不是早期不安全路径证据。

`experiments/dev-24/evidence/mxc-results.json`、`scope-policy-results.json`和当前api/ui结果记录实际状态；发现问题前的证据另存，不删除失败。独立产品登录、真实模型start/steer/审批/提问往返仍未执行，不以DEV23旧实验替代。


#### 2026-12-07 Agent接手独立开发与真实验收

真实认证模型发送、事件观察、原thread续接、busy steer、错误turn拒绝、原生单次批准和原生问答已通过。目录选择采用受控验收路径回调，原生picker与完整真实UI组合仍独立待验。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。

## DEV-25 同 owner 决定保存、可靠交回与对账重试

原件：[docs/tickets/dev-25.md](docs/tickets/dev-25.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-24、DEV-09、DEV-07
需求：FR-107
验收：AT-071

### 实际实施进度（2026-12-05）

保存决定、可靠交回及对账的本地实现已具备。

未关闭：真实原 thread 接收、断线对账和可靠交回验收未完成。

证据位置（相对于项目仓库根目录）：`experiments/dev-25/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

让用户显式将已保存决定送回原 AI session，同时保持原 owner、execution 和任务进度。

本地 handback ID 不冒充 provider 幂等保证；busy、审批和 pending input 使用 DEV-24 的能力化正确路径。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-24](docs/tickets/dev-24.md), [DEV-09](docs/tickets/dev-09.md), [DEV-07](docs/tickets/dev-07.md)。

输出：任务决定记录、handback/outbox 状态机、绑定版本检查、关联 provider ID、重启对账/重试/复制恢复 UI。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [x] 仅保存不发送且未送达仍需关注；保存并交回先持久化，再向绑定原 thread 显式发送，不能调用释放/换负责人接口。
- [x] 提交前核对 owner/epoch、thread、目录、Instructions/Spec 和问题版本；并发变化拒绝并保留决定草稿。
- [x] 发送前/后模拟断线和进程崩溃；确定未发送可重试，结果未知先对账且不盲目重复；已接受不等于已理解或 Done。

逐项承担 AT-071；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；原计划开放状态由末尾本票正式接收记录更新，其他票不随之完成。


### 2026-12-03 本地阶段成果（未宣称全部强制验收通过）

本地不可变决定、原session绑定/outbox、explicit known-unsent重试、只读精确对账、独立窗口原生草稿与移动界面已实现。迁移23新增不可变decisions/activity，1–22冻结；失败回滚/重试保留旧校验和。计划 `docs/superpowers/plans/2026-12-03-decision-handback.md`，证据入口 `experiments/dev-25/README.md`。

API/SQLite故障测试及真实UI覆盖仅保存零provider/零业务变更、原文/版本、保存和帧前双重绑定核对、丢失确认unknown禁重复、同key已知未发重试、worker fencing、错误turn/额外内容拒绝、空历史仍unknown、重启/双窗口草稿与原请求、提交后输入、旧页轮询保持。10项实际应用/Edge场景和3项明确provider-fixture投递界面场景分别记录；一次独立审查后已修复8类重要问题，未把fixture当作live。

真实独立登录后native start/steer、approval/input、进程崩溃及live对账仍not_run，须另取实际provider证据。DEV21干净测试机用户跳过不改为通过；本票本地成果不代表发布/整体产品完成。


#### 2026-12-07 审批与回答异常恢复补充

AT-071 发送故障和重启子项已补受控连接回归。审批 approve_once 与问答 answer 在消费请求后写出失败，关闭应用与 SQLite 重开仍可查询原决定和原答案。同键、新键重提均不再次写出。对话新增双语只读分页记录，未知结果保留 unknown。逐项输入、预期、观察和限制见 `experiments/dev-25/reply-recovery-2026-12-07.md`。真实浏览器交互、读屏及真实 provider 验收仍待复核，整票继续开放。


#### 2026-12-07 本地剩余工作阶段

受控审批记录与原答案已在实际浏览器渲染验证，没有再次批准表单；真实 provider 保持 user_manual_review。 逐项依据及限制见仓库根 `docs/implementation-records/2026-12-07-remaining-work.md`，界面证据 `experiments/dev-32/evidence/candidate-smoke.json`。


#### 2026-12-07 Agent接手独立开发与真实验收

真实provider丢回执故障后同键/新键零重复发送，重开保留原决定，真实历史只读对账变accepted；真实审批与问答重复回复同键重放/新键重复共2次原生写出。保留其他完整AT责任。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。

### 2026-12-07 本票正式接收

三条强制场景及AT-071本票责任逐项pass，状态done。受控消费后失败/重开防重复、真实原thread丢回执只读对账、原生崩溃恢复及本轮真实页面10项均有独立证据；reply没有采纳回执时保留unknown，不开放再次审批。精确输入、观察、限制及证据见仓库根`docs/implementation-records/2026-12-07-dev25-acceptance.md`。其他原生选择器、外部读屏、发布与最终试跑仍由对应票接收。

## DEV-26 项目 Skills/MCP 清单与环境就绪核对

原件：[docs/tickets/dev-26.md](docs/tickets/dev-26.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-07、DEV-23
需求：FR-109
验收：AT-073

### 历史实施进度（2026-12-07）

项目工具清单与报告、逐项固定源/SHA256授权、原生静态Skill/无认证HTTP MCP同步、原始意图只读对账及真实原ID版本刷新已验证。

未关闭：OAuth登录流程和带凭据MCP安全代理尚未实现，真实OAuth成功、新源码候选安装及参考性能分别开放。已跑的原生/浏览器子场景与限制见仓库docs/implementation-records/2026-12-07-native-tool-sync-acceptance.md。

证据位置（相对于项目仓库根目录）：`experiments/dev-26/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

将项目期望工具与每个 session 实际可用性分开，避免列入清单就视为安装成功。

不假设所有 AI 共享安装路径和配置方式，不因打开项目自动下载或授权工具。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-07](docs/tickets/dev-07.md), [DEV-23](docs/tickets/dev-23.md)。

输出：版本化项目 manifest：来源/固定修订/用途/必需可选/适用 AI；逐 session 环境报告、差异与更新结果；认证独立入口。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 两个项目可固定不同版本；清单升级保留历史并使相关环境核对失效。
- [ ] 缺失、版本不符、待认证、不支持与就绪分别呈现，必需项未就绪不宣称可执行，可选失败不伪造全局阻塞。
- [ ] 同步在实际能力和授权范围内显式执行，失败保留缺口；MCP OAuth/token 不进入 manifest、context、导出或日志。

逐项承担 AT-073；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-01 阶段实证

已实现版本化工具清单、不可变历史、session 独立版本/hash/认证报告、适用必需项计算、明确同步授权与撤销，以及 owner 界面。真实浏览器 7 场景通过（含实际服务/浏览器重启、两客户端撤销冲突）；API 6 个业务测试通过且真实网络探针收到 0 次下载。证据见仓库 `experiments/dev-26/README.md` 与 `evidence/ui-results.json`。原生同步安装、适配器机器探测及 MCP OAuth 成功仍为 not_run：当前仅如实记录 unsupported，不宣称整体原生工具同步验收完成。DEV-08 接收当前版本的报告比较与显式来源作为执行前工具门槛。

### 2026-12-08 最终接收

本票已关闭。用户豁免和逐票接收依据见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。历史未跑/失败记录保持原值。

## DEV-27 参考资料与本地附件来源管理

原件：[docs/tickets/dev-27.md](docs/tickets/dev-27.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-04、DEV-06
需求：FR-110
验收：AT-074

### 实际实施进度（2026-12-05）

参考资料、附件和来源关联主体已实现。

未关闭：最终票据验收汇总待关闭。

证据位置（相对于项目仓库根目录）：`experiments/dev-27/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

为文档、模型、图片、书籍等资源提供可追溯参考入口，并与权威要求和复盘分开。

本票不新增通用云文件托管或所有格式解析器；附件可验证复制策略与许可证约束。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-04](docs/tickets/dev-04.md), [DEV-06](docs/tickets/dev-06.md)。

输出：项目 References 元数据、来源/版本/读取条件/类型、授权本地文件引用或复制附件、可用性与缺失状态。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 保存 URL 或本地来源不声称已解析/托管全文；受限书籍保留访问说明和出处。
- [ ] 路径越界、非法大小/类型、解码失败和缺失源有明确反馈；不得后台抓取任意内网 URL。
- [ ] 按需关联任务/Spec 并导出来源；项目之间权限隔离，引用材料不会自动成为 Instructions。

逐项承担 AT-074；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

### 2026-12-03 本地实施证据

References元数据、明确任务/Spec关联、授权本地来源元数据检查与受限图片副本已实现。来源不抓URL、不托管书籍全文、不提升为Instructions；导入Spec保留原始字节和不可变来源快照，显式发布。目录只接受原生grant与相对名，真实句柄验证可用/缺失/越界/撤销；迁移22及其回滚重试保留此前21个迁移校验和。

图片实际解码JPG/静态PNG/WebP（动画≤100帧），≤10MiB/2000万像素；APNG因不能逐帧验证而明确拒绝。原始字节/hash/不可变BLOB同事务，普通API不扩大为10MiB。未知上传用原文件哈希和原key核对，草稿不保存二进制。

实际浏览器10项及独立审查回归5项已通过，覆盖书籍条件/来源、独立Spec草稿、并发合并、坏图片、服务端接受后丢响应且仅一份副本、重启、游标、缺失/撤销、关联、390px和上下文提示。一次独立审查2P1/5P2/1P3已单次修复；失败复现保留。证据入口为仓库 `experiments/dev-27/README.md`、`evidence/ui-results.json`、`evidence/review-results.json`，最终完整检查见该README。

交互式目录选择本身未执行：computer-use技能禁止自动化当前PowerShell宿主；可信原生grant后的真实句柄/API及浏览器检查不冒充人工选择。该项及整个产品/发布门槛仍须单独验证。本地阶段成果可供后续资料、背景和导出功能使用，不宣称整体发布完成。

## DEV-28 中英界面与无障碍核心流程

原件：[docs/tickets/dev-28.md](docs/tickets/dev-28.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-12、DEV-24、DEV-26、DEV-27、DEV-30、DEV-31
需求：FR-111、FR-112
验收：AT-075、AT-076

### 实际实施进度（2026-12-06）

中英与无障碍本地阶段经独立审查及一轮实质修复接收，53项实际窗口与6项受控场景通过。

未关闭：整票AT075/076的真实安装及外部辅助技术等独立验收待收口；保留2项次要界面问题。

证据位置（相对于项目仓库根目录）：`experiments/dev-28/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

让核心本地流程在中文/英文及键盘辅助技术下可完成，同时保留原始内容。

SF Mono 优先本机系统，随包 DM Mono 与 CJK fallback；不下载或分发未经许可 Apple 字体。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-12](docs/tickets/dev-12.md), [DEV-24](docs/tickets/dev-24.md), [DEV-26](docs/tickets/dev-26.md), [DEV-27](docs/tickets/dev-27.md), [DEV-30](docs/tickets/dev-30.md), [DEV-31](docs/tickets/dev-31.md)。

输出：全界面 locale 字典与持久偏好、日期/错误文案、焦点和语义/对话框支持、长文本布局及减少动态。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 切换界面语言覆盖导航/表单/错误/状态/安装引导，不改任务 ID、用户文档、AI 输出或来源语言。
- [ ] 键盘完成建项目、进详情、保存决定、审批与返回，焦点可见并回到触发处；错误关联字段且重要反馈可感知。
- [ ] 在 390px/桌面、200% 缩放和长中文/英文标题下无关键操作遮挡；44px 核心触控目标，状态不只靠颜色。

逐项承担 AT-075、AT-076；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。


#### 2026-12-07 本地剩余工作阶段

AT-075 英文 Spec 默认来源、旧 locale 回执失败路径补回归；AT-076 折叠反馈和连续复选框校验已实际浏览器受控验证。真实读屏及安装环境仍待复核。 逐项依据及限制见仓库根 `docs/implementation-records/2026-12-07-remaining-work.md`，界面证据 `experiments/dev-32/evidence/candidate-smoke.json`。


#### 2026-12-07 Agent接手独立开发与真实验收

native及installer元数据、背景署名来源复制、首页封面可见性刷新补回归。实际读屏、OS交互与完整AT责任继续开放。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。

## DEV-29 跨层需关注筛选与手机直接处理

原件：[docs/tickets/dev-29.md](docs/tickets/dev-29.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-12、DEV-14、DEV-25
需求：FR-113
验收：AT-077

### 实际实施进度（2026-12-05）

跨层需关注筛选与手机直接处理主体已实现。

未关闭：真实待发送命令及来源直达的剩余验收待关闭。

证据位置（相对于项目仓库根目录）：`experiments/dev-29/README.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

让用户直接找到嵌套子卡的待处理问题，特别是已保存但尚未交付的决定。

过滤不改变持久排序或任务进度；不能用祖先概览代替子卡直接处理入口。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-12](docs/tickets/dev-12.md), [DEV-14](docs/tickets/dev-14.md), [DEV-25](docs/tickets/dev-25.md)。

输出：项目树范围 triage、去重计数、祖先承载提示和匹配列表、移动单状态切换及恢复导航。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 后代有问题时顶层显示祖先提示和具体匹配路径，点击直达子卡处理，返回保留筛选与滚动。
- [ ] 问题总数按任务 ID 去重，不把祖先或多个原因重复相加；列数仍表示当前直接卡。
- [ ] 仅保存决定、发送失败/未知仍保留相应需关注；390px 可直接打开对话/重试，不需要逐层查找。

逐项承担 AT-077；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

## DEV-30 关联任务与看板的复盘和经验落实

原件：[docs/tickets/dev-30.md](docs/tickets/dev-30.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-13
需求：FR-070、FR-071、FR-072、FR-073、FR-074、FR-075、FR-076、FR-077、FR-096、FR-101、FR-102
验收：AT-036、AT-037、AT-038、AT-039、AT-040、AT-041、AT-042、AT-043、AT-060、AT-065、AT-066

### 实际实施进度（2026-12-05）

关联复盘、经验审批和落实已通过本地阶段审查。

未关闭：外部原件事实、真实 provider 与最终票据汇总仍独立待核对。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-03-retrospective-candidates.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

实现 ADR-0006/0007 的有来源项目历史经验，而非第四栏或另一套当前规则。

根层是平台项目文档根层，索引链接回原工作详情；默认读本项目历史，跨项目须明确 grant。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-13](docs/tickets/dev-13.md)。

输出：工作范围复盘记录/回写 API、项目根层唯一索引、来源证据与假设、候选分类/owner 审批/原件落实/改进票关联。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 任务或看板内明确发起，外部明确指令可经 API 直接创建；重复请求不重复文档/任务，同范围至多一个开放复盘。
- [ ] 复盘不改变真实任务进度/占用、不自动启动 AI；零产出以最小回执关闭，不强制候选或长报告。
- [ ] owner 分类审批后仍标待落实，改进经确认生成普通票；原件更新并发布才可影响指令，废止内容退出当前 context。

逐项承担 AT-036、AT-037、AT-038、AT-039、AT-040、AT-041、AT-042、AT-043、AT-060、AT-065、AT-066；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。

## DEV-31 摄影背景、遮罩与稳定工作台视觉

原件：[docs/tickets/dev-31.md](docs/tickets/dev-31.md)


状态：done。类型：code。基线：0.14。关闭依据：用户明确豁免剩余验收；不表示未跑测试通过。

### 用户决定关闭（2026-12-07）

用户明确决定将本票直接标为done，不再执行剩余验收；后续迭代遇到实际问题再处理。未跑测试不记为通过。

本票不再保留待执行验收或主动修复任务。以下未勾选场景、未关闭描述及测试结果为历史记录，剩余验收要求已由用户豁免；不改写原始证据。

依赖：DEV-12、DEV-22
需求：FR-112
验收：AT-076

### 实际实施进度（2026-12-05）

摄影背景、遮罩和持久化已通过本地阶段审查。

未关闭：两个已记录的小问题、完整辅助技术及最终票据汇总待关闭。

证据位置（相对于项目仓库根目录）：`docs/implementation-records/2026-12-04-persistent-backgrounds.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

将已确认的柔和摄影工作台视觉落地为持久项目设置，保持内容可读。

使用既有 DESIGN 令牌和 mono 字体栈；精选本地 Unsplash 资产不冒充实时搜索 API。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-12](docs/tickets/dev-12.md), [DEV-22](docs/tickets/dev-22.md)。

输出：本地 Unsplash 图片及署名、JPG/PNG/WebP 上传验证和附件存储、草稿预览/Apply/Cancel、0–65% shade 与 22% 默认值。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] Apply 持久化项目背景与遮罩并同步项目卡封面；Cancel/Escape 保留旧选择，刷新/重启和不同项目隔离正确。
- [ ] 超 10MB、损坏图片、非支持类型明确拒绝；本地上传不发往云端，来源署名可见。
- [ ] 山/海/雨窗与用户图上卡片保持近不透明且有可见焦点；无 blur 支持仍可读，减少动态关闭位移。

逐项承担 AT-076；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。


#### 2026-12-07 Agent接手独立开发与真实验收

历史两项次要问题已复现并修复：返回可见刷新封面且保留焦点，署名/预览可复制原来源。真实浏览器2项通过，完整辅助技术及最终AT汇总未关闭。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。

## DEV-32 可分发安装包、许可证与升级发布验证

原件：[docs/tickets/dev-32.md](docs/tickets/dev-32.md)


状态：done。类型：code。基线：0.14。完成门槛：本票成果及强制验收有证据，不代表产品或发布整体完成。

依赖：DEV-21、DEV-17
需求：FR-088、FR-089、FR-090、FR-105、FR-116
验收：AT-052、AT-053、AT-054、AT-069、AT-080

### 历史实施进度（2026-12-05）

当前业务版本的可分发安装包尚未完成发布验证。

未关闭：生产安装、升级、许可证、卸载与发布验证未完成。

证据位置（相对于项目仓库根目录）：`AI-Collaboration-Board-Docs/docs/tickets/dev-32.md`。完整口径见[实施进度](docs/15-implementation-progress.md)。实施证据不自动勾选下方整票验收。

### 目的和边界

把有界实验选定的外壳和正式功能打成用户可下载双击的可追溯安装包。

签名/平台安全提示状态如实记录，未构建平台不放占位下载；最终用户试跑由 DEV-18 接收。

### 输入、输出与开始条件

输入：[当前 PRD](docs/01-prd.md)、[验收矩阵](docs/08-acceptance.md)、[API 契约](docs/05-api-contract.md)和前置票已接收成果。涉及复盘/权威指令时同时遵守 [ADR-0006](docs/adr/0006-scoped-retrospective-documents.md) 与 [ADR-0007](docs/adr/0007-platform-project-instruction-authority.md)。
前置票：[DEV-21](docs/tickets/dev-21.md), [DEV-17](docs/tickets/dev-17.md)。

输出：目标 OS/架构安装器、随包 Node/runtime/资源、版本与校验值、升级包/回滚、真实下载/源码链接和第三方许可清单。

ready 表示依赖成果已接收、可开始；in_progress 表示已经实施或进入有界验证，尚未关闭整票验收；planned 表示本票完整实施/独立复核尚未开始。文档门槛只接受文档证据，软件验收须由实施票独立执行。现有健康检查、静态页面、模拟按钮和文档校验均不证明本票业务已实现。

### 强制验收与验证场景

- [ ] 干净非开发机下载后双击完成安装/启动和第一张真实任务，无系统 Node、Postgres、Docker、注册或支付依赖。
- [ ] 验证端口冲突、单实例、崩溃恢复、升级保数据、迁移失败回退及卸载默认保留数据；包外附件路径正确。
- [ ] 产物对应源码 commit 和依赖锁定；MIT 署名/第三方字体图片声明齐备；仅对实际测试平台列支持。

逐项承担 AT-052、AT-053、AT-054、AT-069、AT-080；按验收矩阵保留输入、预期、观察、pass/fail/not_run 和证据位置，不因与其他票共有 AT 而省略本票责任。

### 验证入口与完成证据

在仓库根执行 `npm run typecheck`、`npm test`、`npm run build`；增加本票对应真实业务/故障场景后记录测试文件和运行命令。已有健康检查测试通过不覆盖本票；UI、安装和 provider 场景另按上文执行并记录截图或脱敏日志。

交付可定位 commit/文档修订、changed paths、接口和迁移说明、每项命令与结果、验收证据、未验证项及下游取得成果的方法。涉及本地数据需有迁移失败/回退结果；涉及 provider 需记版本和请求关联且去除秘密。不能把未跑或失败写为通过。

失败时保留用户输入和复现材料；依赖失败则停止受影响写入并记录阻断原因。不覆盖其他任务成果，不为通过验收降低原需求。只有证据接收后才更新完成状态；本计划当前未宣称任何软件票完成。


#### 2026-12-07 本地剩余工作阶段

已开发独立 Windows x64 候选构建、随包官方 Node/LICENSE、55项生产依赖清单及文件校验、按用户安装/版本切换/互斥管理/默认保留数据卸载。临时假 payload 通过校验失败保留旧版、并发管理拒绝及卸载保数据/重装回归。AT-052/080 仅接受本地清单和追溯材料子项；AT-053 官网未发布；AT-054/069 真实安装及清理选择、随包运行时 EPERM、迁移恢复的目标环境验收仍未通过。 逐项依据及限制见仓库根 `docs/implementation-records/2026-12-07-remaining-work.md`，界面证据 `experiments/dev-32/evidence/candidate-smoke.json`。


#### 2026-12-07 Agent接手独立开发与真实验收

真实候选隔离安装、随包Node实际页面、运行时拒绝升级、暂存失败保旧版、升级保项目、校验后程序回退、卸载保数据/配置、重装及显式清理专用数据通过。已补运行期锁和installer能力信息。独立干净机、可见双击入口、默认OS位置、生产签名/公开官网/发布仍未关闭。 证据范围及故障边界见仓库根 `docs/implementation-records/2026-12-07-independent-follow-through.md`。真实安装与provider已由Agent接手，历史user_manual_review分工已更新，未验收项仍为not_run。

#### 逐AT接收索引

本票全部AT的完整接收状态、已有证据及具体剩余范围，见仓库根`docs/implementation-records/2026-12-07-acceptance-ledger.json`对应ticket记录。本次局部pass只接受明确执行场景；不提升为未执行的完整AT或整票完成。最终构建/浏览器/安装证据已单独关联具体候选，VM结果待实际执行。


#### 2026-12-07 独立Windows与性能后续接收

独立Windows11 Enterprise Evaluation26300、4vCPU/8GiB标准非管理员环境已实际执行。精确候选39d1d685（包身份见仓库根`experiments/dev-32/evidence/outline-reviewed-package-2026-12-07.json`）正常默认用户目录安装、随包Node、原生CLI初始化与隔离证明、重开、保数据卸载/重装均pass；原始第一票ID保留。真实host升级/回退/清理8项亦pass。数据目录参数遗漏是验收驱动错误，原始失败保留，修正驱动并断言实际失败原因后通过，未放松产品保护。

相同10项目/10万票/2万分类/120040事件、5授权身份/2窗口，结构索引与可见摘要补载后，项目导航首屏1571ms（复测1412ms），复测第二窗口1354ms、总读p9556ms、写26ms、并发读125ms/写147ms。但首次中文检索2188ms、原生冷启动含浏览器12262ms仍有差距，单独记录，不由总p95掩盖。证据`experiments/dev-32/evidence/outline-profile-2-clean-scale-2026-12-07.json`；诊断与后续修复见根`docs/implementation-records/2026-12-07-reference-performance.md`。

本次通过范围不含物理双击、真实下载安全提示、原生选择器、外部辅助技术、公开发布及完整安装到协作复盘组合闭环。逐AT新增pass/fail/not_run子场景在根验收台账中保留；整票不自动完成。


#### 最终映射读取与指南交付复核

同程序4f6008a4实际参考VM：项目首屏1435ms、第二窗口1327ms、首次中文检索487ms（后续11–12ms），总读p9538ms/写25ms，并发读100ms/写122ms；完整原生冷启动10863ms仍留差距。每连接最多1GiB只读映射，不改变WAL/FULL、迁移或任何完整性校验。385 API/143 Web/33 Desktop与恢复旧凭据字节清理均pass；映射独立审查无新问题。证据sqlite-mapped-*。

指南修正候选仅修正指南和源码副本，3079文件与ZIP CRC、382源码快照已校验；全部程序/安装器/依赖/资产与已验VM程序字节相同。本机新位置真实安装、安装文件逐一校验及6浏览器检查pass；该最终ZIP重新VM复核尚在等待当前Windows UAC，原VM已正常关机，不写为该ZIP已在干净VM重新安装。交付方式也待用户选择，无提交/推送/公开发布。当前根候选复核文档与逐AT机器台账保留完整身份及范围。

### 2026-12-08 最终接收

本票已关闭。用户豁免和逐票接收依据见仓库根docs/implementation-records/2026-12-08-ticket-closeout.md。历史未跑/失败记录保持原值。

## 0.14机器契约

原件：[contracts/README.md](contracts/README.md)


`openapi.json`与docs/05-api-contract.md是同一174项GET/POST/PATCH/DELETE本地首版接口基线；`implementation-tickets.json`定义实施依赖及FR/AT映射。它们定义当前规格与实施责任，不代表全部软件、provider或安装场景已经验收。

所有成功JSON响应使用命名严格schema，新增请求不接受自由对象；附件GET为受授权图片二进制。保留执行ETag、幂等、epoch、context与完成校验。Codex App Server适配是显式用户操作，发送/运行/验收独立；能力不可用时禁用，不假成功。

Context及逻辑导出schema_version=2；examples/sample-context.json保留data.content确切UTF-8递归排序紧凑JSON哈希和instruction确切body哈希，data.ticket.etag为任务写入标签。导出不含任何secret，恢复session一律unbound/inactive。旧schema1需要显式迁移，不静默接受。

结构验证只检查文档/引用/路由/哈希等，不代替JSON Schema运行时测试、SQLite迁移、安装器、真实provider、单写者与灾备演练。接口变化须同步文字、schema、fixture和验收后再生成资料包。

## 0.14 资料包质量与开发边界

原件：[QUALITY-REPORT.md](QUALITY-REPORT.md)


日期：2026-12-01，Europe/London。范围是正式开发前的规格、契约与任务整合，不是软件验收。

### 本轮审查与修订

旧主规格仍含公开注册／托管、四栏 Retro、禁止任何显式会话继续、独立知识权威及“以后由 DEV-19/20 补契约”等内容，与后续讨论不符。旧票与 50 项 API 无法直接覆盖本地安装、内嵌 Codex、原 session 继续、工具环境、参考资料、双语和摄影背景。

0.14 同步产品、领域、接口、AI 协议、UX、验收、示例、模板与开发票；新增 ADR-0008，历史 ADR 保留并标记被替代范围。当前要求为本地双击安装包、内嵌 Codex 对话、Projects 首页与递归三栏、来源范围复盘、权威 Instructions、Specs / References / 项目工具清单；手动交回保持任务归属，决定送达与运行／业务完成分开。

开发票保留 DEV-01 至 DEV-20 并修订原草案含义，新增 DEV-21 至 DEV-32。FR / AT ID 保留以追踪当前草案修订；新增 FR-104 至 FR-116 与 AT-068 至 AT-080。没有把旧范围测试结果转算为新范围通过。

### 当前检查范围

构建从 Markdown 原件生成 FULL-SPEC.md 与字节数／SHA-256 清单。结构检查覆盖：

- Markdown 链接及代码围栏；需求、验收与票编号唯一。
- FR / AT 追踪及反向实施覆盖，票正文标题／依赖／FR／AT 与机器清单一致，依赖图无环。
- API 正文与机器路由一致、operationId 唯一、路径参数与 JSON 引用完整。
- context 与 instruction 示例哈希、清单覆盖、字节数与内容哈希。
- `build_docs.py --check` 单独核对生成物与原件一致。

工具不等于完整 OpenAPI 语义验证器，不证明每个 JSON 示例都已通过第三方 schema validator，也不证明应用满足契约。界面截图、历史基础 HTTP/配置测试和模拟按钮不构成本版业务验收证据。

### 2026-12-01 整合检查结果

`npm run docs:build` 与 `npm run docs:check` 通过：66 份 Markdown、84 项需求、80 项验收、32 张开发票、91 项 API 操作；errors 为空，生成物 stale 为空。全部 FR / AT 均有非文档票承担，票正文／JSON／路线图中的标题、依赖和验收引用一致，依赖无环。成功 JSON 响应均声明 schema，命名对象 schema 不接受任意额外字段。

语义抽查核对了原 session 继续不释放归属、unknown 发送先对账、恢复不自动重发、父卡显式收口与原子停止拆分，以及无系统 Node／数据库／Docker 的安装验收责任。未安装第三方 JSON Schema validator，不将结构检查称作完整 OpenAPI 语义认证。

### 开工门槛

当前仅 DEV-21（安装／外壳验证）与 DEV-23（Codex 协议验证）为 ready；其余按依赖和成果接收推进，不按编号顺序盲目实施。ready 不代表已完成。DEV-19/20 保留有界文档证据复核，不能把本轮已做的规格同步重复描述成未来未定义大设计。

SQLite 是本地单用户工程默认方案，实际迁移尚未实现；已有 PostgreSQL 健康基础不冒充本地业务存储。安装包外壳、目标 OS/架构与签名／升级、Codex 具体兼容版本及单写者证明必须留下技术验证成果。指定外部桌面聊天的可打开／可控制能力未经验证时保持关闭，不编造深链或官方 iframe。

### 仍须实际验证

安装/更新/卸载、SQLite 事务并发与恢复、回环鉴权和目录权限、凭据安全、真实 Codex 历史/输入/审批/事件、断线后的发送对账、跨 session 版本一致、父子收口、双语与可访问性、背景图片读入及恢复都必须由对应实施票提供证据。

MIT、第三方素材声明与真实公开仓库仍需按最终分发内容核对。没有创建云资源、发送模型请求、发布安装包或将任何软件验收标为通过。

### 重现命令

在资料包目录运行：

```text
python tools/build_docs.py
python tools/validate_docs.py
python tools/build_docs.py --check
```

在仓库根目录等价运行 `npm run docs:build` 与 `npm run docs:check`。最终整合结果记录于根工作区的开发就绪复核；这里不复制易过期的生成物哈希。

## 资料包版本记录

原件：[VERSION-HISTORY.md](VERSION-HISTORY.md)


### 0.14 2026-12-01

将后续讨论同步为当前开发基线：本地下载安装、双击启动、内嵌 Codex 对话，以及用户做完决定后交回原 session 继续。替代公开注册、免费托管和双部署作为 MVP 前置；核心仍不自主调度 AI。已有 TypeScript / PostgreSQL 健康检查不冒充业务实现，SQLite 为本地单用户工程默认方案，安装外壳与 Codex 兼容性由有界技术验证票落实。

统一 Projects 首页、递归三栏、父卡显式收口、来源范围复盘与根文档索引、权威 Instructions、Specs、References 和项目 Skills / MCP 清单。补入中英文、照片背景／遮罩、等宽排版和可访问性；明确保存决定、传输接受、运行观察、任务验收是不同事实。

保留原 FR / AT 编号追踪修订；旧草案 FR-080 至 FR-087、FR-090 及对应 AT-044 至 AT-051、AT-054 的托管／部署语义改为本地使用、授权与发布范围，旧版本验收证据不能沿用。新增 FR-104 至 FR-116、AT-068 至 AT-080，补会话继续、工具与资源、安装恢复、语言和 UI 等责任。同步开发票、依赖、领域、API/OpenAPI、协议、样例和恢复约束，并补 ADR-0008。

文档工具增加重复 ID、需求／验收反向实施覆盖、票正文与 JSON 标题／依赖／FR／AT 对应检查。重建 FULL-SPEC 和清单。结构检查不证明业务、安装器、Codex 适配器或发布验收已通过；实际结果和未完成门槛以本版质量报告为准。

### 0.13 2026-11-30

第15章修订至0.3：按用户确认补充人和AI共用看板、AI执行中维护记录、降低转述成本；分开任务进度、会话运行情况和等待原因，Codex作为首个运行状态接入工具。接口存在性已查证，用户选择本轮跳过端到端验证并进入首轮mockups准备。新增MVP-FR-26至28及验证责任；稳定FR/AT与严格接口映射后续契约化，不声称接入已成功或本轮已制作mockups。

按本轮用户澄清重新定位为用户指导下的多session共享上下文与witchup；AI经授权维护Spec/任务并明确认领，用户不重复建卡或先网页指派。新增卡内建卡、递归子看板及To do/In progress/Done/Retro四栏，手动retrospective进入MVP。第15章为当前产品体验原件，区分用户已确认方向和聚合/收口/Retro等建议默认值。同步产品/交互/协议边界、FR-092至FR-103与AT-056至AT-067、DEV-19/20责任和接入模板；旧FR/AT ID保留。API/OpenAPI及严格领域/恢复契约尚待补齐，没有新增运行能力、部署或界面实现。

### 0.12 2026-11-30

用户确认以AI实践/公开作品为主要定位，选择MIT、公开GitHub、官方免费托管与自行部署，盈利非当前主要目标；首版基础协作并加入轻量知识审批，专用复盘后续。新增开源MVP ADR、FR-088至FR-091和AT-052至AT-055，更新DEV-19/20设计边界。版权署名、真实仓库地址和实际发布/安装验证仍待落实，本轮仅修订规格。

### 0.11 2026-11-29

用户确认正式托管网站、直接自助注册、每人私有个人空间、第一阶段无团队/复杂角色、初期免费为主并预留未来套餐。替代全站单owner/无注册的产品前提，新增第14章、托管ADR、空间/owner术语、FR-080至FR-087及AT-044至AT-051；DEV-20先完成注册/隔离/运营契约，DEV-01依赖其完成并修订。旧50项API明确保留0.9参考身份，不声称已支持多用户；本轮未实际部署、选定价格或实现支付。

### 0.10 2026-11-29

根据本轮用户确认增加低成本上下文、原件分工、知识分类审批及手动复盘设计；明确指令优先于AI经验、零产出、知识减法、action落实与效果分离。新增术语表、两项ADR、FR-070至FR-077及AT-036至AT-043；DEV-19负责待定契约与后续实施拆分。原50项API仅覆盖0.9基线，不声称新增功能已实现或已完整契约化。同步协议、启动模板、验收与范围声明，新增可重复构建与生成物一致性检查。

### 0.9 2026-11-29

根据用户已确认的个人私有、多项目层级、人工安排AI、API更新任务和跨工作目录协作需求整理开发规格。包含产品、交互、领域/API、协议、架构、运维、验收、分期票和模板。所有软件功能仍未开发，运行性能和兼容性待新项目验收。最终资料校验与独立审阅结果见QUALITY-REPORT.md。
