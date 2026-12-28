# AI Engineering OS (AEOS)

[English](README.md) | [한국어](README.ko.md) | [日本語](README.ja.md) | **简体中文**

[![ci](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml)

AI Engineering OS（AEOS，暂定名）是一个自托管的系统，用于在多台机器上使用商用 AI coding CLI 进行软件开发。它的长期目标是一个自我演进的 AI engineering OS（Self-Evolving AI Engineering OS）：个人和组织的知识、经验、判断能力和软件开发能力随使用而增长，并且每一次自我改进都处于权限、验证和审计的约束之下。项目处于早期开发阶段，共八个阶段（P0–P7），目前在 P1，现有的部分是这一目标的基础。用 Go 编写的 Control Plane 管理身份、tenant、带签名的配置 revision、event 和审计日志；每台机器上的 native Worker 通过 mTLS 连接 Control Plane，并应用 Control Plane 发布的内容。机器注册、Worker 连接、配置同步和最初的 console 页面已在 `main` 上。AI provider adapter、multi-agent orchestration、agent 监控、Windows 支持、知识系统和自我改进尚未实现：大部分已有规格，长期方向中的一部分还没有规格（见愿景一节）。

本文档是英文版 [README.md](README.md) 的译文。以英文版为准，内容不一致时以英文版为正确。图中的 label 和 code block 保留英文。本仓库的设计文档、ADR 和状态记录以韩语撰写。

## 项目概览

AEOS 并不只是一个 multi-agent orchestrator、分布式机器管理工具或开发自动化平台；这些只是它的组成部分。出发点是 [PRD](docs/PRD.md) 中描述的两个问题：Skill、prompt、规则和 MCP 设置需要在机器之间手工同步；每个 AI 工具的会话和积累的经验彼此分散。PRD 的目标是在一个 console 中运营跨机器、跨 provider 的 AI 辅助开发，并积累项目和个人的知识，先面向个人使用，再扩展到组织。在此之上的长期方向见愿景一节。

本仓库构建两个 binary。程序自称 `aeos-controlplane` 和 `aeos-worker`；`make build` 生成的文件是 `bin/controlplane` 和 `bin/worker`。

- `aeos-controlplane`：REST API、event stream、Worker gateway、配置存储和内嵌的 web console。
- `aeos-worker`：注册机器，保持与 Control Plane 的 stream，并遵循所有者的配置。目前不执行任何 AI task。

产品需求是所有者确定的 30 条策略（[项目章程](docs/PROJECT_CONSTITUTION.md)），每一条都在 [`docs/TRACEABILITY.csv`](docs/TRACEABILITY.csv) 中对应到规格和验收用例。非目标包括：local LLM 与模型训练、复制现有 AI 服务的 UI、中转登录或计费、无人值守地使用订阅账号。

## 愿景

所有者提出的目标是一个包含以下七个领域的 Self-Evolving AI Engineering OS。领域名称出自所有者；设计以[项目宪章](docs/PROJECT_CONSTITUTION.md)中的政策名称承载它们。表格把两件事分开：设计文档已有规格的内容及其状态，以及只出现在所有者提出的方向中、尚无任何规格的内容。除 P0–P1 的基础之外，这里的内容都没有产品 code。

| 领域 | 设计中已有规格的内容 | 设计依据 | 已有规格部分的状态 | 等待规格的内容 |
|---|---|---|---|---|
| Distributed Multi-Agent Orchestration | 通过一个 Control Plane 规划、分配和控制多台机器、多个 provider 上的 agent | POL-009, POL-010, [ORCHESTRATION](docs/specifications/ORCHESTRATION.md) | 基础进行中 (P1)，provider runtime 计划 (P2)，orchestration 计划 (P3) | 未发现 |
| Autonomous Software Engineering | 从需求经设计、实现、验证、pull request、部署直到学习，并按风险取得批准 | POL-021, [SDLC](docs/specifications/SDLC.md) | 计划 (P5) | 未发现 |
| Adaptive Intelligence | 按任务、预算、质量、时间和可用性决定并从结果中学习的 routing，按风险和预算决定的自主程度，分层的评估 | POL-006, POL-011, POL-016, [EVALUATION](docs/specifications/EVALUATION.md) | 计划 (P3)。经过评估的 route 升级在 P6 | 作为一个领域的定义，以及把判断能力的成长写成要求的语句 |
| Self-Evolving Knowledge System | 带出处采集、经过验证、带 version 的知识；来源变化时标记为 stale 或重新生成 | POL-014, [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 计划 (P4) | 知识的重构，已有知识与新经验的结合 |
| Personal Intelligence | 一个人的工作记忆、学习和偏好，默认位于个人 tenant | POL-001, POL-013, [TENANT](docs/specifications/TENANT.md), [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 计划 (P4) | 个性化 |
| Collective Intelligence | 政策中提到的团队记忆，个人记忆与企业记忆之间经批准的共享，以及对 Skill、策略和团队组合的评估与改进 | POL-013, POL-015, POL-026 | 计划。团队记忆在 P4，集体演进在 P6。共享在路线图和 task 目录中都没有分配 Phase | 知识规格中的团队范围，组织记忆 |
| Governed Continuous Self-Improvement | 改进是经过评估和批准、可以回退的 version 候选。平台自身的仓库在隔离环境中开发，并经过外部 CI、批准、签名和 rollback | POL-027, POL-015, [EVOLUTION](docs/specifications/EVOLUTION.md) | 计划。本仓库的自身开发从 P4 开始，canary 和 production 的升级在 P5，Skill、prompt 和 routing 的演进在 P6 | 开发政策的改进（设计把政策变更交给 ADR 和所有者的批准） |

所提出的方向超出规格的地方，其差异记录在[指示记录](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)中，在之后的 Phase 复核。最后一列是该清单的简写。它不是已排期的工作，也不给 P1 增加任何要求。

## 背景与动机

- 在一台机器上修改的设置，应当无需手工复制就到达用户的其他机器，并且不带上机密信息和机器特有的路径。
- 不同厂商的 AI CLI 在认证、自动化手段和上报内容上各不相同。运营者需要在一处看清每台机器、每个 provider 能做什么，并且对未经验证的能力予以阻止，而不是报告成功。
- 交给 AI agent 的工作需要与常规工程相同的管控：身份、权限、审批、审计、评审和可复现的验证。

## 设计理念

- **策略优先。** 30 条策略是最高层的需求。修改策略需要 ADR 和所有者的批准。
- **只用商用 AI，只走官方途径。** local 模型（Ollama、Hermes）不在范围内。订阅登录只在用户机器上的厂商官方 client 中进行。AEOS 不收集、不中转、不共享凭据，不绕过 quota，也不会悄悄切换到付费 API。`claude -p` 默认关闭；厂商的自动化许可范围不明确时，仅限交互式使用，或使用单独批准的 API 路径。模型名称和推理选项按 runtime 逐一确认，不做假设。
- **未验证即阻止。** 对某个 provider、OS、CPU architecture 和 CLI version 尚未确认的 capability，一律视为不可用。
- **Control Plane 决定，Worker 执行。** 所有控制请求都经过 Control Plane 的认证、授权、策略和审计。console 本身不具有命令权限。
- **Go-first 的 modular monolith。** 从一个 Control Plane binary 和一个 Worker binary 开始，之后沿现有 interface 拆分服务（[ADR-001](docs/adr/ADR-001.md)）。
- **证据重于主张。** 结果与产生它的命令一起记录。平台只按证据所能支持的最强验证状态来描述，mock test 不算作 provider 集成。
- **分阶段交付。** 每个 Phase 以写明标准的 gate 结束。
- **受约束的自我改进。** 自我改进不是无限制的自我修改。对 agent 角色、Skill、prompt、记忆索引、routing 权重或计划策略的更改是带 version 的候选，必须经过 sandbox、基于 holdout 的评估、批准和 canary 之后才生效，并且可以回退。政策 gate、quota、审计和 release 的有效性不由系统自行修改，安全和核心更改由独立的人批准，任何 agent 都不对自己的更改做最终批准（[EVOLUTION](docs/specifications/EVOLUTION.md)，POL-027）。这是计划：通过自身 Orchestrator 对本仓库进行的受约束开发从 P4 开始，canary 和 production 的升级在 P5，Skill、prompt 和 routing 的演进在 P6。

## 主要功能

本 README 使用的状态标记：

| 标记 | 含义 |
|---|---|
| 已实现 (Implemented) | code 和自动化测试已在 `main` 上。 |
| 进行中 (In Progress) | 部分在 `main` 上或在未合并的 pull request 中，未完成的工作阻塞 Phase gate。 |
| 计划 (Planned) | 文档中有规格，没有产品 code。 |
| 实验性 (Experimental) | 目前可以运行，仅供开发使用，不承诺兼容性。 |
| 未验证 (Not Yet Verified) | 有 code 或 build，但尚未在所述环境中实际运行确认。 |

| 领域 | 现有内容 | 状态 |
|---|---|---|
| 身份与 tenant | 一次性设置 code、passphrase 登录、cookie 会话、使用 PostgreSQL row-level security 的 tenant、owner/admin/member 角色 | 已实现 |
| Worker 注册 | 一次性注册 code、在 Worker 上生成的 key pair、内部 CA 签发的短期 client 证书、续期与吊销 | 已实现 |
| Worker 连接 | 连向专用 gateway listener 的出站 mTLS gRPC stream、heartbeat 与 lease、重连后的 replay、可选的 WSS fallback（默认关闭） | 已实现 |
| 配置存储 | Git bundle 上传，路径、大小和机密信息检查，compare-and-swap 发布，按 scope 签名的 revision，以新 revision 形式进行的 rollback | 已实现 |
| 配置同步 | Worker 获取并验证 revision，原子地应用，发布本地修改，进行 3-way merge，并把冲突保留在该机器上 | 进行中：数据安全性修复（task P1-003J）正在评审 |
| Event 与审计 | 按 tenant 的 event 存储和支持 replay 的 SSE；hash chain 审计日志及其校验与导出 | 已实现 |
| Backup 与恢复 | 封存的 backup 集、对照另行保管的 digest 进行校验、恢复演练 | 已实现 |
| Web console | 初始设置、登录、概览、Worker、配置同步页面，静态 export 后内嵌到 Control Plane binary 中；界面文字仅有韩语 | 已实现（[UI 规格](docs/specifications/UI.md)列出 19 个页面，其余为计划） |
| Tracing | 服务端 OpenTelemetry span 写入结构化的 local log | 已实现；metric 和 exporter 为计划 |
| Local 部署 | Control Plane 与 PostgreSQL 的 Docker Compose 定义，按允许列表检查 | 实验性 |
| Worker 密钥的 OS keychain 存储 | 通过 `--key-storage` 选择；迄今的运行使用的是文件存储 | 未验证 |
| 识别 Skill、prompt、规则、MCP server、plugin 和 hook 类型的 registry | 仅有规格 | 计划 (P2) |
| AI provider 与 runtime adapter | 契约已有规格 | 计划 (P2) |
| 会话、run 与 agent 监控 | 仅有规格 | 计划 (P2–P3) |
| Multi-agent orchestration | 仅有规格 | 计划 (P3) |
| Windows native Worker | 仅能 cross compile，没有 Windows 实现 | 计划 (P2) |
| 知识与记忆、自主 SDLC、演进、企业功能 | 仅有规格 | 计划 (P4–P7) |

## 技术差异

本节的内容均未实现。这里把知识系统的设计与文档存储、RAG 或由 LLM 编写的 wiki 作比较，并分成两部分：目前规格或政策已经写明的内容，以及所有者提出的方向所增加、但尚无任何规格的内容。

### 设计中已有规格的内容

每一行都是旁边所列文档写明的内容。只有[路线图](docs/ROADMAP.md)或 [task 目录](docs/TASK_CATALOG.md)分配了 Phase 时才写出 Phase。

| 能力 | 规格所在 | 状态 |
|---|---|---|
| 不仅积累文档，还积累经验和工作结果：工作 checkpoint、执行过的 episode、事实、流程和偏好，来源是笔记以及已批准的 code diff、ADR、test 和 review | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 计划 (P4) |
| 保存工作记忆、用户学习以及个人和团队的记忆，并跟踪出处、验证和删除 | POL-013 | 计划 (P4) |
| 评估准确性、可信度和时效性：发布前验证引用和证据，confidence 是分数而不是事实判定，来源变化时把派生知识标记为 stale 或重新生成 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md)，POL-014 | 计划 (P4) |
| 发现重复和冲突：在采集阶段对 source 去重，相互矛盾的条目保持关联并共存，直到 reviewer 解决 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 计划 (P4) |
| 用带类型的 entity 和 edge 关联知识。每条 edge 都带 tenant 范围、出处引用、confidence 和有效性 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 计划 (P4) |
| 个人记忆与企业记忆之间只能通过带分类、出处、license 和 review 的显式 export 与 import 共享。没有经批准的共享记录，graph 的 edge 不得跨越范围 | [TENANT](docs/specifications/TENANT.md)，POL-026 | 计划。路线图和 task 目录中都没有分配 Phase |
| 分层评估，其中包括 agent、model 和 Skill 各 version 随时间的结果以及知识的正确性。候选与基线在相同的固定 dataset 和 holdout 上比较 | [EVALUATION](docs/specifications/EVALUATION.md) | 计划 (P3)。候选 version 在 P6 |
| 把 agent 角色、Skill、prompt、记忆索引、routing 权重和计划策略作为带有证据和评估引用的不可变 version 候选加以改进。政策 gate 不由系统自行修改 | [EVOLUTION](docs/specifications/EVOLUTION.md)，POL-015 | 计划 (P6) |
| 由明确的目标、event 和日程触发主动运行，有预算、去重和停止开关，默认关闭 | [EVOLUTION](docs/specifications/EVOLUTION.md)，POL-017，[ROADMAP](docs/ROADMAP.md) | 计划 (P6) |

### 等待规格的方向

下面各行出自[指示记录](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)中所有者的第三段文字。目前没有任何规格写明这些内容，因此它们没有状态，也没有排期的 Phase。最后一列是对何时复核该条目的建议，取自该记录；它不是承诺，也不是路线图的一部分。

| 方向 | 目前设计中已有的内容 | 建议复核的 Phase |
|---|---|---|
| 作为知识系统范围的团队记忆和组织记忆 | POL-013 提到团队记忆，[TENANT](docs/specifications/TENANT.md) 中有组织和团队的层级。[KNOWLEDGE](docs/specifications/KNOWLEDGE.md) 按 tenant 划定范围，没有团队或组织范围 | P4, P7 |
| 从成功和失败中学习并加以复用 | ontology 中的 issue、fix 和原因关系（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)），从结果中学习的 routing（POL-006）。对于本项目自身的开发，路线图和[自身开发 runbook](docs/SELF_DEVELOPMENT_RUNBOOK.md)有所描述 | P4, P6 |
| 已有知识与新经验的结合 | 取代（supersede）、带 version 的发布、用户更正优先、对 stale 派生知识的重新生成（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)，POL-014） | P4, P6 |
| 发现新的关系并重构知识 | 采集阶段抽取候选事实和 entity；ontology 中带类型的 edge 带有出处引用，`CAUSED_BY` 需要证据；人工修改保留 version（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)） | P4 |
| 个性化，以及利用已积累知识的主动支持 | 偏好记忆和用户学习（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)，POL-013）。主动运行的 scheduler 已有规格，但没有规格把它与已保存的知识关联起来（[EVOLUTION](docs/specifications/EVOLUTION.md)） | P4, P6 |
| 把验证作为与组织共享个人知识的条件 | export 与 import 中包含 review（[TENANT](docs/specifications/TENANT.md)）。验证没有被写成条件，组织也没有被写成目标范围 | P4, P7 |
| 开发政策的改进 | 不在演进范围内。政策 gate 不由系统自行修改，政策通过 ADR 和所有者的批准变更（[EVOLUTION](docs/specifications/EVOLUTION.md)，[AGENTS.md](AGENTS.md)）。是否包括提出建议尚无定论 | P6 |
| 把对改进的评估结果保留为经验的闭环 | 部分基础：entity 类型 Evaluation 和 Skill、edge `LEARNED_FROM` 和 `VERIFIED_BY`（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)），每个演进 version 所带的评估引用（[EVOLUTION](docs/specifications/EVOLUTION.md)），自身开发 runbook 的开发记录。没有文档写明这个闭环 | P6 |

流程和范围按同样的区分画在 [DIAGRAMS.md 第 10 节](docs/architecture/DIAGRAMS.md#10-knowledge-and-experience-flow-planned)和[第 11 节](docs/architecture/DIAGRAMS.md#11-personal-and-collective-intelligence-planned)中。AI 可以提出知识，但不能自行验证自己没有依据的说法，不受信任的内容绝不会运行工具（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)）。

## 系统架构

实线框是 `main` 上已有的部分。虚线框是计划中的部分，没有产品 code。

```mermaid
---
config:
  elk:
    lineHops: false
---
flowchart TB
  browser["Browser"]
  subgraph cpbin["aeos-controlplane (one Go binary)"]
    api["REST API and SSE event stream"]
    console["Embedded web console"]
    gateway["Worker gateway<br/>dedicated TLS 1.3 listener"]
    store["Configuration store<br/>signed Git revisions"]
  end
  pg[("PostgreSQL<br/>tenants, sessions, events, audit")]
  subgraph machines["User machines"]
    workerA["aeos-worker on machine A"]
    workerB["aeos-worker on machine B"]
    syncdir["Sync directory<br/>personal and shared scopes"]
  end
  subgraph planned["Planned, not implemented"]
    adapters["OS Adapter and AI provider adapters (P2)"]
    sessions["Sessions, runs and monitoring (P2 to P3)"]
    orch["Orchestration with Temporal and NATS (P3)"]
    knowledge["Memory and knowledge:<br/>sources, graph, vector index, wiki (P4)"]
    evolution["Evaluation, evolution and proactive runs<br/>(P3 to P6)"]
  end
  browser -->|"HTTPS, session cookie"| api
  browser --> console
  api --> pg
  api --> store
  workerA -->|"outbound mTLS"| gateway
  workerB -->|"outbound mTLS"| gateway
  gateway --> pg
  gateway --> store
  workerA --> syncdir
  workerA -.-> adapters
  api -.-> sessions
  api -.-> orch
  orch -.-> workerA
  api -.-> knowledge
  api -.-> evolution
  classDef future stroke-dasharray: 5 5
  class adapters,sessions,orch,knowledge,evolution future
```

P1 的系统由一个 Control Plane binary、一个 Worker binary、PostgreSQL 和 Git 组成。目标设计在 P3 加入 workflow engine 和 event bus，在 P4 加入派生的知识存储，它们都位于已经划分 module 的 interface 之后。目标架构及其执行流程见 [ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md)，其他图（包括计划中的知识与经验流程，以及个人、团队和组织的范围）见 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md)。评估（P3）以及演进和主动运行的 scheduler（P6）是 Control Plane 计划中的部分。

## 分布式 Control Plane 与 Worker 架构

连接始终由 Worker 向外发起。Control Plane 不向 Worker 发起连接，Worker 不需要 inbound port。Worker 以用户自己的账号运行。

```mermaid
sequenceDiagram
  participant M as Member in the console
  participant CP as Control Plane
  participant GW as Worker gateway
  participant W as aeos-worker
  M->>CP: Request an enrollment code
  CP-->>M: One-time code and gateway fingerprint
  Note over W: Key pair generated locally
  W->>GW: Enroll with the code and a CSR
  GW-->>W: Client certificate valid for 7 days
  W->>GW: Connect over mTLS and send Hello
  loop Every 15 seconds
    W->>GW: Heartbeat
    GW->>GW: Check the certificate record again
  end
  M->>CP: Revoke the Worker
  GW--xW: Stream closed at the next heartbeat
```

- private key 不会离开 Worker。它保存在 OS keychain 中；做不到时保存在仅所有者可读的文件中，此时 Worker 会把保护级别上报为“弱”。
- gateway 只接受有签发记录的证书。证书通过 stream 续期；更换 gateway 自身证书的步骤见 [WORKER_RENEWAL.md](docs/runbooks/WORKER_RENEWAL.md)。
- 传输为 TLS 1.3 之上的 gRPC。同一 listener 上经过认证的 WebSocket（WSS）fallback 已经实现，但默认关闭：只有以 `--gateway-wss` 启动 Control Plane 时才接受，而 Compose 定义没有传入这个 option。控制 update 会被保存，并在重连后 replay。
- 详情：[Worker 规格](docs/specifications/WORKER.md)、[ADR-011](docs/adr/ADR-011.md)、[ADR-013](docs/adr/ADR-013.md)、[ADR-031](docs/adr/ADR-031.md)、[ADR-033](docs/adr/ADR-033.md)。

## Multi-Agent Orchestration

状态：**计划 (P3)**。没有 orchestration 的 code。Worker protocol 中只有草案 message `Assignment`、`Cancel`、`Result`，gateway 不分配任何作业。

[orchestration 规格](docs/specifications/ORCHESTRATION.md)描述了预期的设计：task 被规划为 DAG，并由确定性的 validator 检查；候选项（runtime、model、effort、Worker）在打分之前先按策略过滤；每次选择都保存为 decision record；预算以 transaction 方式预留；执行在带 epoch 的 lease 下进行，并以独立评估结束。计划采用 Temporal 和 NATS JetStream 作为 workflow engine 和 event bus。task 的生命周期见 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#5-agent-orchestration-and-task-lifecycle-planned)。

## AI Provider 与 Runtime Adapter

状态：**计划 (P2)**。没有 adapter 的 code，产品也从未调用过 AI provider。

[runtime 规格](docs/specifications/RUNTIME.md)中的契约有五个必需的 operation（`Probe`、`Validate`、`Start`、`Cancel`、`Status`）。每个 capability 针对 provider、OS、CPU architecture 和 CLI version 的组合，具有五种支持状态之一：`SUPPORTED`、`APPROVAL_REQUIRED`、`DISABLED_BY_POLICY`、`UNSUPPORTED`、`UNVERIFIED`。只有第一种，以及有审批记录的第二种可以运行。用量和费用的数值标注为 `ACTUAL`、`ESTIMATED`、`UNKNOWN` 或 `UNSUPPORTED`。

计划中的 provider 是 Claude Code、Codex CLI，以及作为第三个的 Google Antigravity CLI（[ADR-005](docs/adr/ADR-005.md)）。provider adapter 只通过 OS Adapter 接触操作系统（[ADR-040](docs/adr/ADR-040.md)）。凭据留在机器上厂商的 client 中，Control Plane 只保存状态和引用。[CLI capability matrix](docs/CLI_CAPABILITY_MATRIX.md) 是 2026-12-19 仅根据厂商文档和本地 `--help` 输出、在未登录的情况下整理的时点记录，将在 P2 重新 probe。

## 配置与 Skills 同步

状态：文件同步**进行中**；识别类型的 registry 为**计划 (P2)**。

```mermaid
flowchart TD
  edit["File saved under sync-dir/personal on machine A"]
  detect["Worker A detects the change and builds a Git commit"]
  publish["PublishConfig over mTLS"]
  checks{"Control Plane checks:<br/>paths, size, secrets, manifest"}
  reject["Rejected with the violated rule"]
  cas{"Compare-and-swap<br/>against the head of the scope"}
  merge["Worker A merges three ways,<br/>or keeps a conflict on machine A"]
  revision["New signed revision"]
  learn["Worker B learns the new head"]
  verify{"Worker B verifies signature,<br/>sequence, pack and file hashes"}
  keep["Previous revision stays in place"]
  apply["Atomic apply on machine B"]
  report["Applied revision reported<br/>and shown in the console"]
  edit --> detect --> publish --> checks
  checks -- fail --> reject
  checks -- pass --> cas
  cas -- "head moved" --> merge
  merge --> publish
  cas -- "head unchanged" --> revision
  revision --> learn --> verify
  verify -- fail --> keep
  verify -- pass --> apply --> report
```

预期的规则是：只有当文件仍然是上一个 revision 放置的内容时，Worker 才会替换或删除它。在当前 commit 上，这条规则并非在所有情况下都成立。[P1 gate 报告](context/gates/P1_GATE.md)记录了 task P1-003J 正在修复的三种行为：中途停顿超过 2 秒后继续写入的内容，可能在文件写完之前就被发布；在发布发送期间被还原的文件，可能被已发布的内容覆盖；在 Worker 放置 revision 的那一瞬间所做的保存，可能在该机器上丢失。

- 目前同步的是通过 `--sync-dir` 交给 Worker 的 directory：`personal` 是所有者的 scope，自动发布；`shared` 是组织的 scope，只接收（由 owner 和 admin 通过 API 发布）。AI CLI 真实的配置 directory 不会被触碰。
- revision 是带 manifest 的 Git commit，由 Control Plane 用 Ed25519 签名。以下情况的上传会被拒绝：路径命中已知的凭据文件名、密钥文件的前缀和扩展名、会话 directory 和文件的列表；文件是可执行文件；内容中含有可识别形式的机器 home directory 路径；gitleaks 的默认规则发现了机密信息。这些检查只能拦住它们认得的内容：规则之外格式的 token、较短的密码、其他形式的机器路径都会通过，而已发布的 revision 无法删除（[ADR-014](docs/adr/ADR-014.md)）。请不要把机密信息放进同步的 directory。
- rollback 把较早 revision 的内容作为新的 revision 发布，不改写历史。
- 能识别哪个文件是 Skill、prompt、规则、MCP server、plugin 或 hook，并将其转换为各 provider 自有格式的 registry，计划在 P2 实现（task P2-015）。对于 hook 和其他可执行文件，计划只包括列出和显示；分发在另行批准之前保持禁用。
- 详情：[同步规格](docs/specifications/SYNC.md)、[ADR-014](docs/adr/ADR-014.md)–[ADR-017](docs/adr/ADR-017.md)、[ADR-034](docs/adr/ADR-034.md)。

## 身份、安全与治理

已实现：

- 使用 argon2id passphrase verifier 的本地登录，以及 `HttpOnly`、`SameSite` 的会话 cookie。来自其他 origin 的状态变更请求会被拒绝。没有 bearer token（[ADR-010](docs/adr/ADR-010.md)）。
- tenant 和 actor 只取自会话。PostgreSQL row-level security 和分离的 database role 保证 tenant 边界（[ADR-006](docs/adr/ADR-006.md)）；角色判定是 Go code 中一张固定的表，默认拒绝（[ADR-012](docs/adr/ADR-012.md)）。
- Worker 的身份是内部 CA 签发的 mTLS client 证书，所有签发的证书都有记录，并可吊销（[ADR-011](docs/adr/ADR-011.md)）。
- 按 tenant 的 hash chain 审计日志，以及 Control Plane 的 `audit verify` 和 `audit export` 命令（[ADR-024](docs/adr/ADR-024.md)）。
- 供应链检查（`make supply-chain`：SBOM、漏洞和许可证报告），以及固定到完整 commit id 的 CI action（[ADR-032](docs/adr/ADR-032.md)）。

计划：OIDC 与企业 SSO、策略 engine（OPA）、基于风险的审批、sandbox 与 egress 允许列表（[安全规格](docs/specifications/SECURITY.md)）。[威胁模型](docs/security/THREAT_MODEL.md)记录了哪些控制措施已实现、哪些仅有规格。认证与授权的流程见 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#7-authentication-and-authorization)。

项目自身的 governance 也是设计的一部分：策略在 [`policies/POLICY_REGISTRY.yaml`](policies/POLICY_REGISTRY.yaml)，决策记录为 [ADR](docs/adr/)，Phase gate 在 [`context/gates/`](context/gates/)，backlog registry 在 [`context/BACKLOG.yaml`](context/BACKLOG.yaml)。

## 可观测性与 Agent 监控

已实现：按 tenant 的 append-only event 存储，以及 console 跟随读取的 SSE stream（[ADR-019](docs/adr/ADR-019.md)）；结构化的 JSON log；由服务端生成的 OpenTelemetry span，唯一的输出目标是 local log。console 显示 Worker 及其连接和证书状态，以及每个 Worker 已应用的配置 revision。

计划 (P2–P3)：metric；标识符从 tenant 贯通到 trace 的 provider、会话和 run telemetry；带有上述数值类别的用量和费用；会话状态与停滞检测；provider、会话和 multi-agent 的管控页面（[可观测性规格](docs/specifications/OBSERVABILITY.md)、[差距分析](docs/architecture/COMMAND_CENTER_GAP.md)）。OTLP exporter、collector 和 dashboard 需要所有者另行批准。任何情况下都不收集凭据、API key 和 OAuth token。

## 支持的平台

目标平台在得到验证之前不是受支持的平台。验证状态的定义见 [ADR-040](docs/adr/ADR-040.md)，附有证据和限制的权威表格是[差距分析](docs/architecture/COMMAND_CENTER_GAP.md)的第 4 节。下面是该表格基准时点（2026-12-24）上 Go binary 的摘要。

| 平台 | Worker | Control Plane |
|---|---|---|
| macOS arm64 | `PHYSICAL_DEVICE_VERIFIED` | `PHYSICAL_DEVICE_VERIFIED` |
| Linux amd64 | `CI_VERIFIED` | `CI_VERIFIED` |
| Linux arm64 | `BUILD_VERIFIED` | `VM_VERIFIED`（Apple Silicon 上 Linux VM 中的 Compose） |
| macOS amd64 | `BUILD_VERIFIED` | `BUILD_VERIFIED` |
| Windows amd64 和 arm64，native | `BUILD_VERIFIED`，没有 Windows 实现 | `BUILD_VERIFIED`，没有 Windows 实现 |
| Windows WSL2 | `NOT_VERIFIED` | `NOT_VERIFIED` |

`BUILD_VERIFIED` 表示代码能针对该目标 compile 并通过 `go vet`，没有运行过任何东西。macOS arm64 上的运行没有覆盖 OS keychain 存储，也没有覆盖机器之间的 LAN 直连。console 只在 macOS arm64 和 Linux amd64 的 headless Chromium 中实际操作过。Podman、Synology NAS 和 mobile browser 为 `NOT_VERIFIED`。Windows native 支持计划在 P2 实现。

跨 macOS、Linux 和 Windows 的分布式布局见 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#3-distributed-execution-across-macos-linux-and-windows)。

## 技术栈

正在使用的技术。工具的 version 固定在 [`mise.toml`](mise.toml)，Go module 固定在 [`go.mod`](go.mod)，web 依赖固定在 [`web/package.json`](web/package.json)，PostgreSQL image 固定在 [`deploy/compose/compose.yaml`](deploy/compose/compose.yaml)。Git 只规定了最低 version，host 上的 Docker 和 Compose 没有固定（[ADR-004](docs/adr/ADR-004.md)、[ADR-009](docs/adr/ADR-009.md)）。

| 层 | 技术 |
|---|---|
| Control Plane 与 Worker | Go 1.27、chi、pgx、goose、cobra、gRPC 与 Protocol Buffers、WebSocket、OpenTelemetry SDK |
| Database | PostgreSQL 18 |
| 配置存储 | Git（2.38 及以上）、gitleaks |
| Web console | Next.js 16、React 19、TypeScript、Tailwind CSS、TanStack Query |
| 契约 | OpenAPI、Protocol Buffers（buf）、用于 event 的 JSON Schema、vacuum |
| 测试 | Go test、Vitest、Playwright |
| 工具与 CI | mise、pnpm、Docker Compose、syft、osv-scanner、运行在 GitHub-hosted runner 上的 GitHub Actions |

计划中、仓库里尚不存在的技术：Temporal、NATS JetStream、OPA（P3）；Qdrant 和 Neo4j（P4）。

## 仓库结构

```text
cmd/            entry points: controlplane, worker
internal/       Go packages: identity, tenant, authz, enrollment, gateway, worker,
                configrepo, configspec, events, audit, backup, telemetry, webui, ...
api/            contracts: OpenAPI, protobuf, event schema, generated Go code
db/migrations/  PostgreSQL migrations (goose)
web/            console (Next.js), unit and end-to-end tests
deploy/compose/ local Docker Compose definition
configs/        example defaults
scripts/        verification and development scripts
docs/           constitution, PRD, architecture, ADRs, specifications, runbooks
policies/       the thirty policies (registry)
prompts/        master, phase and role prompts for the developing agents
evals/          acceptance cases of the policies
context/        project status, tasks, handoff, gate reports, backlog, evidence
```

## 快速开始

以下步骤启动一个本地开发部署。它在 macOS arm64 的 Docker Desktop 和 CI 的 Linux amd64 上运行过。它不是生产部署，也不能代替在两台机器上的验证。

在运行任何命令之前，请先阅读 [COMPOSE.md](docs/runbooks/COMPOSE.md)：它是操作步骤的原件，下面只是摘要。前提条件出自该 runbook，另有出处的条目在该条目中注明：

- 非管理员账号。
- 与机器 architecture 相同的本地 Docker Engine 28 及以上，以及 Compose 2.26 及以上。在 Engine 28 之前，发布在 `127.0.0.1` 上的 port 可能被同一 network segment 上的其他机器访问。不使用远程 Docker。
- Python 3.9 及以上、OpenSSL、mise。Git 不在该 runbook 的列表中：Worker 运行的 `git` 取自 `PATH`，双机流程（[P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md)）要求那里的 Git 为 2.38 及以上。
- 开发用户的 home directory 和 Docker 的磁盘使用加密存储。

```sh
mise install                  # toolchain pinned in mise.toml
mise exec -- make dev-up      # build, prepare private files, start PostgreSQL and the Control Plane
mise exec -- make dev-code    # print the one-time setup code for /setup
```

1. 打开 `dev-up` 输出的 HTTPS 地址，按 [COMPOSE.md](docs/runbooks/COMPOSE.md) 的说明信任生成的证书，然后在 `/setup` 输入设置 code。
2. 在 Worker 页面签发注册 code。在 host 上注册并运行 Worker：

   ```sh
   bin/worker enroll --server <host:gateway-port> --server-fingerprint <fingerprint>
   bin/worker run --sync-dir <directory>
   ```

   `--server` 接收的是 Worker gateway 的地址（默认 port 为 8443），不是 web port；fingerprint 使用 Worker 页面上显示的那一个。注册 code 从标准输入或 `AEOS_ENROLLMENT_CODE` 读取，而不是通过 flag 传入。`--sync-dir` 请使用专用的 directory。
3. 用 `mise exec -- make dev-down` 停止部署。database volume 和开发 directory 会保留。

port、directory、证书续期和恢复见 [COMPOSE.md](docs/runbooks/COMPOSE.md) 和 [RECOVERY.md](docs/runbooks/RECOVERY.md)；两台机器的操作步骤见 [P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md)。

阅读设计请从[章程](docs/PROJECT_CONSTITUTION.md)、[PRD](docs/PRD.md)、[架构](docs/architecture/ARCHITECTURE.md)和[官方资料验证记录](docs/SOURCE_VALIDATION.md)开始。

## 开发工作流

通过 mise 运行，以使用固定的 toolchain：

| 命令 | 作用 |
|---|---|
| `mise exec -- make check` | console 的 lint、test 和 build；Go 的 format、vet、test 和 build；记录检查；Compose 允许列表检查；契约检查 |
| `mise exec -- make test-integration` | 针对一次性 PostgreSQL container 的集成测试（需要 Docker） |
| `mise exec -- make test-e2e` | 针对真实 binary 的 browser 测试（需要 Docker 和 Playwright 的 Chromium） |
| `mise exec -- make test-compose` | 启动并检查一个临时的 Compose 部署 |
| `mise exec -- make contract-breaking` | Worker protocol 和已实现的 REST operation 相对于基准 ref 的兼容性 |
| `mise exec -- make docs-check` | 策略、追踪表、验收用例和 CI workflow 规则的一致性，以及 pull request 审计工具的测试。它只检查记录，不运行产品测试 |
| `mise exec -- make supply-chain` | SBOM、漏洞和许可证报告 |

开发由 AI coding agent 按照 [AGENTS.md](AGENTS.md) 进行，策略变更和 high-risk 变更由所有者批准。厂商的 CLI 由用户本人通过官方 client 登录；agent 在这个已登录的环境中工作，不接触凭据。agent 从 [`prompts/MASTER_PROMPT.md`](prompts/MASTER_PROMPT.md) 和 [`prompts/phases/`](prompts/phases/) 中当前 Phase 的 prompt 开始。每个 task 都有 id、自己的 worktree 和 branch（`agent/<task-id>-<attempt>`）以及一个 pull request。当前 Phase 的 task 列在 [`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml) 中，状态日志 [`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md) 在 merge 之后更新。

```mermaid
flowchart TD
  task["Task with its own worktree and branch"]
  impl["Implementation and self-check"]
  pr["Pull request"]
  pre{"CI failure before<br/>the reviews start?"}
  prefix["Fix it before the reviews start"]
  round["Review round, where possible at the same commit"]
  ci["CI on the reviewed commit"]
  r1["First reviewer:<br/>the provider that did not implement the range"]
  r2["Second reviewer:<br/>a fresh-context reviewer"]
  collect["Both review reports received,<br/>CI result known"]
  findings{"High or medium findings,<br/>or a CI failure?"}
  fix["Fix in one batch,<br/>started only after both reports"]
  rereview["Corrected commit: fresh CI, and each reviewer<br/>re-reads the changed range and closes its findings"]
  conds["Merge conditions checked:<br/>acceptance criteria met<br/>unit, integration and regression tests pass<br/>CI passes on the latest commit<br/>both reviews passed<br/>security and architecture policies observed<br/>base is the current main, no conflict<br/>history kept, rollback possible<br/>branch protection and required approvals met"]
  ok{"All met?"}
  report["No merge, reported"]
  risk{"High-risk change?<br/>migrations, auth, secrets,<br/>new dependencies, gate files"}
  owner["Explicit owner approval"]
  merge["Squash merge into main"]
  post["CI on main, status documents updated"]
  task --> impl --> pr
  pr --> pre
  pre -- yes --> prefix --> pr
  pre -- no --> round
  round --> ci
  round --> r1
  round --> r2
  ci --> collect
  r1 --> collect
  r2 --> collect
  collect --> findings
  findings -- yes --> fix --> rereview --> findings
  findings -- no --> conds
  conds --> ok
  ok -- no --> report
  ok -- yes --> risk
  risk -- yes --> owner --> merge
  risk -- no --> merge
  merge --> post
```

编写变更的 agent 不评审也不批准该变更。两位 reviewer 相互独立地阅读变更，并尽可能在同一个 commit 上进行。第一位是没有实现被评审范围的那个 provider 的 model：由 Claude Code 实现时是 Codex CLI，由 Codex 实现时是全新上下文的 Claude Code reviewer。第二位是没有收到作者的上下文和结论的全新上下文 reviewer。一轮的修复只在两份报告都到齐之后才开始，没有例外：这一轮中发现的 CI 失败也在同一批中修复。在评审开始之前出现的 CI 失败可以立即修复。修正后的 commit 重新运行 CI，每位 reviewer 重新阅读变更的范围，发现的问题由提出它的 reviewer 关闭。

只有当 [AGENTS.md](AGENTS.md) 中的条件全部成立时，pull request 才会在不询问所有者的情况下 merge：验收标准已满足；单元、集成和回归测试通过；最新 commit 的 CI 通过；两项评审通过；遵守安全与架构策略；base 是当前的 `main` 且没有 conflict；变更有历史记录并且可以 rollback；满足目标 branch 的保护规则和必需的批准。有一项不成立就不 merge，并予以报告。high-risk 变更即使条件全部成立，也要等待所有者的明确批准。

详情见 [ADR-018](docs/adr/ADR-018.md)、[ADR-027](docs/adr/ADR-027.md) 和 [ADR-035](docs/adr/ADR-035.md)；CI 的说明见 [ADR-032](docs/adr/ADR-032.md) 和 [CI_RUNNERS.md](docs/runbooks/CI_RUNNERS.md)。到 P3 为止，开发以 Claude Code 为中心。计划从 P4 起由 AEOS 自己的 orchestrator 和至少两个 provider 进行开发，这取决于 [Development Transition Gate](docs/DEVELOPMENT_TRANSITION.md)，该 gate 的十项条件尚未执行。

## 当前实现状态

截至 2026-12-26：

| Phase | 状态 |
|---|---|
| P0 Architecture & Foundation | 已完成。所有者于 2026-12-19 批准了 gate（[报告](context/gates/P0_GATE.md)）。 |
| P1 Core & Synchronization | 进行中。gate 尚未通过，P2 尚未开始。 |
| P2–P7 | 计划。 |

- 2026-12-24 的 [P1 gate 报告](context/gates/P1_GATE.md)评估 19 项 exit criteria 中有 16 项已满足。这是编写方的评估，gate 将重新判定。
- gate 之前尚未完成的工作：task P1-003J 的同步数据安全性修复（[pull request #50](https://github.com/heracles-jo/ai-engineering-os/pull/50)，评审中），在合并后的 code 上重新测量两台机器的同步和资源占用，以及对照当前 `main` 对重新评估的 gate 报告进行的两项独立评审（[ADR-038](docs/adr/ADR-038.md)）。
- 30 条策略的验收用例（[`evals/CASES.json`](evals/CASES.json)）：`PASSED` 1 个，`PARTIAL` 11 个，`NOT_RUN` 18 个。`NOT_RUN` 中有 17 个要到 P2 或更晚的阶段才首次适用。
- 在 [backlog](context/BACKLOG.yaml) 的 BL-296 解决并验证之前，配置同步仅用于开发和验证，不得用于生产环境、敏感设置或真实用户的数据（2026-12-28 的[所有者决定](context/audits/2026-12-28_OWNER_DECISION_32.md)）：被 Worker 暂缓的文件如果短暂消失后又回来，可能会在未经询问的情况下发布到其他机器，并留在 revision 历史中。
- 没有连接任何 AI provider，也没有任何内容部署到生产环境。

当前记录：[`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md)（日志）、[`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml)（task）、[`context/HANDOFF.md`](context/HANDOFF.md)（交接）、[`context/BACKLOG.yaml`](context/BACKLOG.yaml)（已知限制和延后的工作）。

## 开发路线图

```mermaid
flowchart LR
  P0["P0<br/>Foundation"] --> P1["P1<br/>Core and<br/>Synchronization"]
  P1 --> P2["P2<br/>Multi-AI<br/>Runtime"]
  P2 --> P3["P3<br/>Adaptive<br/>Orchestration"]
  P3 --> TG{"Development<br/>Transition<br/>Gate"}
  TG --> P4["P4<br/>Memory and<br/>Knowledge"]
  P4 --> P5["P5<br/>Autonomous<br/>SDLC"]
  P5 --> P6["P6<br/>Collective<br/>Evolution"]
  P6 --> P7["P7<br/>Enterprise<br/>Platform"]
  classDef done fill:#e6f4ea,stroke:#1e8e3e,color:#000
  classDef current fill:#fff4ce,stroke:#b08900,color:#000
  classDef future stroke-dasharray: 5 5
  class P0 done
  class P1 current
  class P2,P3,TG,P4,P5,P6,P7 future
```

| Phase | 范围 | 状态 |
|---|---|---|
| P0 Architecture & Foundation | 策略、契约、version 固定、Go 与 web 的骨架、CI、tenant schema | 已完成 |
| P1 Core & Synchronization | Worker 注册、mTLS、heartbeat、带冲突处理和 rollback 的基于 Git 的配置同步、console、审计、backup | 进行中 |
| P2 Multi-AI Runtime | provider registry、官方 CLI 和 SDK 的 adapter、capability probe、会话和单次 run、OS Adapter 和 Windows native Worker、最小化的 telemetry | 计划 |
| P3 Adaptive Orchestration | workflow engine 和 event bus、DAG、按 model、effort 和 Worker 的 routing、budget ledger、worktree、评估、checkpoint | 计划 |
| P4 Memory & Knowledge | 带出处的 source 采集、检索、知识 projection | 计划 |
| P5 Autonomous SDLC & Self-Development | pull request 与 branch 保护的集成、CI 部署、独立的安全 gate | 计划 |
| P6 Collective Evolution & Proactive | 候选 version 的评估、目标 scheduling、成本优化 | 计划 |
| P7 Enterprise Platform | SSO、组织、隔离、高可用、平台认证 | 计划 |

按愿景领域来看：P1 和 P2 建立分布式基础（Control Plane、Worker、provider runtime）。P3 加入 multi-agent orchestration 以及自适应的 routing 和评估。P4 加入带个人和团队记忆的知识系统，通过自身 Orchestrator 对本仓库进行的受约束开发也从这里开始。P5 加入自主软件开发，以及平台自身变更的 canary 和 production 升级。P6 加入集体演进和主动运行，主动运行默认关闭。P7 加入组织。P2 到 P7 尚未开始。列为等待规格的方向不在这份计划之内。

范围、gate 和规划用的估算见 [ROADMAP.md](docs/ROADMAP.md)，task 见 [TASK_CATALOG.md](docs/TASK_CATALOG.md)。只有在上一个 gate 的所有条件都满足时才进入下一个 Phase（[ADR-038](docs/adr/ADR-038.md)）。P7 之后的 release 需要所有者批准。

## Reference

本项目的官方 Reference 是五个 open source 项目。每个项目都只在固定的 commit 上阅读，没有安装、build 或运行。分析以及对每个想法的判定见 [REFERENCE_ANALYSIS.md](docs/architecture/REFERENCE_ANALYSIS.md) 和[差距分析](docs/architecture/COMMAND_CENTER_GAP.md)的第 5、6 节；使用 Reference 的规则见 [ADR-039](docs/adr/ADR-039.md)。

**直接的技术采用：无。** 任何 Reference 的 code、protocol 定义、schema、界面文字或 asset 都不在本仓库中，它们也不是依赖项。五个项目都属于设计参考，它们的想法已与 AEOS 自己的决策做了对照。从 P2 起，有相关 Reference 的 task 遵循 ADR-039 的流程：已记录的分析如果在同一个 commit 上覆盖了同一功能，就复用该分析；只有在 version、功能或已记录的证据有需要的地方才阅读 Reference 的 source；设计独立完成。P2 尚未开始，因此还没有按该流程完成的实现。

| Reference | 参考的领域 | 记录所显示的内容 |
|---|---|---|
| [Overseer](https://github.com/ErzenXz/overseer) | 机器和 provider 的 inventory、capability 与登录状态的上报、Worker 的更新与 rollback | 设计参考。与 AEOS 决策方向一致的想法包括：未知的状态如实上报为未知，读不到的指标不显示为 0。通过未文档化的通道操控 CLI、把账号标识发送到 hub 的做法不予采用。 |
| [Trizano](https://github.com/1molchuan/Trizano) | adapter 的形态（必需与可选的 capability）、probe 的深度、包括 Windows 在内的各 OS 的 process tree 处理、机器之间的交接 | 设计参考，仅限想法：该项目采用 AGPL-3.0，不从中复制任何内容。通过读取 CLI 自身的文件来查找会话的做法不予采用。 |
| [Paseo](https://github.com/getpaseo/paseo) | adapter 契约、不透明的 resume handle、不完整的 model 目录的标示、平缓停止与强制停止 | 设计参考。读取 CLI 的 credential 存储、不经 control plane 操控机器的做法不予采用。 |
| [Agent Dashboard](https://github.com/dustinblack/agent-dashboard) | Telemetry：按 provider 的 telemetry capability、上报的费用与估算的费用相区分 | 设计参考。接收 CLI 发出的 telemetry 取决于所有者的另行批准。根据 terminal 文本推断状态的做法不予采用。 |
| [Claude-Code-Agent-Monitor](https://github.com/hoangsonww/Claude-Code-Agent-Monitor) | Agent 与会话监控：等待原因、停滞判定、用量统计、监控页面 | 已记录分析。其中大多数想法尚无对应的 AEOS 决策，或只是部分对应。读取 CLI 的 transcript、会话文件、状态 database 和 process 列表的做法不予采用。 |

## 贡献

本项目由所有者与 AI coding agent 共同开发，尚未定义外部贡献的流程。

变更遵循 [AGENTS.md](AGENTS.md) 和上述 workflow：每个 pull request 对应一个范围明确的 task，结果与产生它的命令一起记录，不把当前 Phase 之外的功能标为完成。文档在做出变更的 pull request 中与 code 一起保持最新，翻译版 README 跟随英文版 README。

## 许可证

本仓库的许可证尚未确定。仓库中没有 `LICENSE` 文件，本 README 也不授予任何许可。
