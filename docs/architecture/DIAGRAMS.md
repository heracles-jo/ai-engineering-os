# Architecture and flow diagrams

This document holds the diagrams that the [README](../../README.md) links to instead of carrying. A diagram here follows the implemented code or an approved design document and says which. In a flowchart, a dashed element is planned and has no product code, with one exception: in section 3 a dashed node or edge stands for a target on which execution of the Worker is not verified, and the node's label gives the verification state. In a sequence diagram, a dashed arrow is a return message and says nothing about status. A heavier dotted line, used in sections 10 and 11, marks a node or edge that stands for a direction no specification states yet, and the edges into such a node. A solid element is not thereby implemented: the "Reflects" column of the index and the paragraph that opens each section give the status. The decisions behind the diagrams are in the [architecture document](ARCHITECTURE.md), the [specifications](../specifications/) and the [ADRs](../adr/); where a diagram and those documents differ, those documents are right.

## Index

| # | Subject | Where | Reflects |
|---|---|---|---|
| 1 | Overall system architecture | [README, System Architecture](../../README.md#system-architecture) | Implemented, with planned parts dashed |
| 1 | Target architecture | [ARCHITECTURE.md](ARCHITECTURE.md) | Target design |
| 2 | Control Plane and Worker | [README, Distributed Control Plane and Worker Architecture](../../README.md#distributed-control-plane-and-worker-architecture) | Implemented |
| 3 | Distributed execution across macOS, Linux and Windows | [Section 3](#3-distributed-execution-across-macos-linux-and-windows) | Implemented and planned, marked |
| 4 | AI provider and runtime adapter | [Section 4](#4-ai-provider-and-runtime-adapter-planned) | Planned (P2) |
| 5 | Agent orchestration and task lifecycle | [Section 5](#5-agent-orchestration-and-task-lifecycle-planned) | Planned (P3) |
| 6 | Configuration and Skills synchronization | [README, Configuration and Skills Synchronization](../../README.md#configuration-and-skills-synchronization) | Implemented, in progress |
| 7 | Authentication and authorization | [Section 7](#7-authentication-and-authorization) | Implemented |
| 8 | CI, independent review, merge and quality gates | [README, Development Workflow](../../README.md#development-workflow) | In use |
| 9 | Roadmap P0 to P7 | [README, Development Roadmap](../../README.md#development-roadmap) | Plan |
| 10 | Knowledge and experience flow | [Section 10](#10-knowledge-and-experience-flow-planned) | Planned (P4 to P6) |
| 11 | Personal and collective intelligence | [Section 11](#11-personal-and-collective-intelligence-planned) | Planned: memory P4; the sharing has no phase assigned in the roadmap or task catalogue |

## 3. Distributed execution across macOS, Linux and Windows

Every Worker dials out to the Control Plane's gateway; the Control Plane opens no connection to a Worker. The labels are the verification states of the Worker binary from the [platform table](COMMAND_CENTER_GAP.md) (section 4, baseline 2026-12-24), which is the single source for them. A target that the table does not back is not a supported platform ([ADR-040](../adr/ADR-040.md)).

```mermaid
---
config:
  elk:
    lineHops: false
---
flowchart TB
  subgraph host["Control Plane host"]
    control["aeos-controlplane<br/>native binary or Compose container"]
    db[("PostgreSQL")]
  end
  subgraph mac["macOS arm64"]
    wmac["aeos-worker<br/>PHYSICAL_DEVICE_VERIFIED"]
  end
  subgraph linux["Linux amd64"]
    wlin["aeos-worker<br/>CI_VERIFIED"]
  end
  subgraph win["Windows amd64 and arm64, native"]
    wwin["aeos-worker<br/>BUILD_VERIFIED, no Windows implementation<br/>planned for P2"]
  end
  subgraph other["Other targets"]
    wother["macOS amd64, Linux arm64: BUILD_VERIFIED<br/>Windows WSL2: NOT_VERIFIED"]
  end
  control --> db
  wmac -->|"outbound mTLS"| control
  wlin -->|"outbound mTLS"| control
  wwin -.->|"planned"| control
  wother -.->|"not run"| control
  classDef future stroke-dasharray: 5 5
  class wwin,wother future
```

What differs per operating system is to be gathered behind an OS Adapter with fifteen functions (process trees, terminals, file permissions, key storage, background service and others). The [Worker specification](../specifications/WORKER.md) lists, for each function, what exists today and what does not.

## 4. AI provider and runtime adapter (planned)

Nothing in this diagram is implemented. It follows the [runtime specification](../specifications/RUNTIME.md), [ADR-039](../adr/ADR-039.md) and [ADR-040](../adr/ADR-040.md). The Worker's internal division into five parts is the planned structure; today the Worker holds the stream and synchronizes configuration.

```mermaid
---
config:
  elk:
    lineHops: false
---
flowchart LR
  cp["Control Plane<br/>authorization, policy, audit, registry"]
  subgraph worker["aeos-worker (planned internal structure)"]
    pa["AI Provider Adapter<br/>Probe, Validate, Start, Cancel, Status"]
    osa["OS Adapter<br/>process, paths, environment, terminal"]
    ws["Workspace Manager"]
    tel["Telemetry"]
    hm["Health Monitor"]
  end
  subgraph clis["Official CLIs installed on the machine"]
    claude["Claude Code"]
    codex["Codex CLI"]
    agy["Antigravity CLI"]
  end
  os["macOS, Linux, Windows"]
  cp -.->|"authorized run request"| pa
  pa -.->|"capability snapshot, events, status"| cp
  pa -.-> osa
  osa -.-> os
  osa -.->|"starts the process as the user"| claude
  osa -.->|"starts the process as the user"| codex
  osa -.->|"starts the process as the user"| agy
  classDef future stroke-dasharray: 5 5
  class pa,osa,ws,tel,hm,claude,codex,agy future
```

- A provider adapter does not branch on the operating system or name a shell; it calls the OS Adapter.
- Each capability of a provider, for an OS, a CPU architecture and a CLI version, has one support state: `SUPPORTED`, `APPROVAL_REQUIRED`, `DISABLED_BY_POLICY`, `UNSUPPORTED` or `UNVERIFIED`. `Validate` allows `SUPPORTED`, and `APPROVAL_REQUIRED` with a recorded approval, and refuses the rest with a reason.
- The user signs in inside the vendor's CLI. The adapter reads the sign-in state and never the credential.
- Whether a surface of a CLI is officially supported is checked against the vendor's documentation by the P2 tasks before it is used.

## 5. Agent orchestration and task lifecycle (planned)

Nothing in this section is implemented. It follows the [orchestration specification](../specifications/ORCHESTRATION.md). The message-level flow between operator, Control Plane, workflow and Worker is the sequence diagram in the [architecture document](ARCHITECTURE.md).

```mermaid
flowchart TD
  task["Task: goal, inputs, acceptance tests, budget"]
  plan["Planner drafts a DAG"]
  validate{"Deterministic validator:<br/>cycles, size, readiness, risk, caps"}
  refused["Plan not accepted"]
  filter["Filter candidates by policy:<br/>tenant, capability, auth, OS, budget, concurrency"]
  none["BLOCKED: no eligible candidate"]
  score["Score the remaining candidates"]
  decision["Decision record:<br/>candidates, reasons, chosen runtime, model, effort, Worker"]
  reserve["Budget reservation and lease"]
  run["Execution on the Worker"]
  evaluate{"Independent evaluation"}
  retry["Retry or replan within limits"]
  done["Checkpoint and commit"]
  task --> plan --> validate
  validate -- fail --> refused
  validate -- pass --> filter
  filter -- "none left" --> none
  filter -- "candidates" --> score --> decision --> reserve --> run --> evaluate
  evaluate -- fail --> retry --> filter
  evaluate -- pass --> done
```

Task states on the main path, as the specification lists them:

```mermaid
stateDiagram-v2
  [*] --> DRAFT
  DRAFT --> PLANNED
  PLANNED --> AWAITING_APPROVAL: when approval is required
  PLANNED --> QUEUED
  AWAITING_APPROVAL --> QUEUED
  QUEUED --> LEASED
  LEASED --> RUNNING
  RUNNING --> VERIFYING
  VERIFYING --> SUCCEEDED
  SUCCEEDED --> [*]
```

The specification also names the branch states `BLOCKED_AUTH`, `BLOCKED_BUDGET`, `BLOCKED_UNSUPPORTED`, `RETRY_WAIT`, `UNKNOWN_EFFECT`, `FAILED` and `CANCELED`. The specification lists them without a transition table, so they are not drawn here. Terminal states are immutable; a repair is a new task. The seventeen states of a provider session are a separate list in the [runtime specification](../specifications/RUNTIME.md).

## 7. Authentication and authorization

This flow is implemented for the console and the REST API ([ADR-010](../adr/ADR-010.md), [ADR-012](../adr/ADR-012.md), [ADR-006](../adr/ADR-006.md), [ADR-024](../adr/ADR-024.md)).

```mermaid
sequenceDiagram
  participant B as Browser
  participant API as Control Plane API
  participant ID as Identity
  participant AZ as Role table
  participant DB as PostgreSQL with row security
  B->>API: Sign in with login name and passphrase
  API->>ID: Check the passphrase against the argon2id verifier
  API-->>B: Session cookie, HttpOnly
  B->>API: Request with the session cookie
  API->>ID: Resolve the session to user and tenant
  alt No valid session
    API-->>B: 401
  else Session valid
    API->>AZ: May this role perform this action
    alt Role not sufficient
      API-->>B: 403
    else Allowed
      API->>DB: Run inside the tenant scope
      DB-->>API: Rows of this tenant only
      API-->>B: Response
    end
  end
```

- The first identity is created by redeeming a one-time setup code that the operator issues on the host.
- Tenant and actor are taken from the session, never from a request field. A resource of another tenant answers 404.
- A state-changing request from another origin is refused.
- Audited changes are appended to the tenant's hash-chained audit log, which the Control Plane's `audit verify` command checks.
- A Worker is authenticated differently: by an mTLS client certificate that the gateway checks against its record of issued certificates. That flow is in the README.

Planned and not shown: OIDC and enterprise SSO, a policy engine, approvals bound to scope, risk and expiry ([security specification](../specifications/SECURITY.md)).

## 10. Knowledge and experience flow (planned)

Nothing in this diagram is implemented. It is the target flow of the knowledge system for phases P4 to P6, drawn from the [knowledge](../specifications/KNOWLEDGE.md), [evaluation](../specifications/EVALUATION.md), [evolution](../specifications/EVOLUTION.md) and [orchestration](../specifications/ORCHESTRATION.md) specifications; that proactive runs are off by default is from the [roadmap](../ROADMAP.md). Hexagons are governance gates that a specification states. Elements marked "not yet specified" are directions of the owner's third text (in the [instruction record](../../context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)) that no specification states yet. Every other element follows one of the documents above.

```mermaid
---
config:
  elk:
    lineHops: false
---
flowchart TD
  src["Accumulate<br/>sources: notes, approved code diffs, ADRs, tests, reviews<br/>memory: working checkpoints, executed episodes,<br/>facts, procedures, preferences"]
  meta["Source record: id, content hash, scope, consent,<br/>licence, origin, retention, classification"]
  ingest["Ingest: normalize, deduplicate,<br/>extract candidate facts and entities"]
  g2{{"Gate: citations and evidence verified<br/>an AI cannot verify its own unsupported facts"}}
  draft["Unsupported: stays a draft"]
  publish["Publish a version, typed as fact, hypothesis,<br/>preference, assertion, decision or outdated"]
  conflict["Contradictions are linked and coexist<br/>until a reviewer resolves them"]
  relate["Relate: ontology entities and typed edges<br/>every edge with source references, confidence and validity<br/>projected to graph, vector index and wiki"]
  restructure["Restructure and combine with new experience<br/>(not yet specified)"]
  g4{{"Gate: authorization filter before and after search<br/>no all-tenant fallback"}}
  apply["Apply: retrieval for a task with source links,<br/>ranked by relevance, quality and recency"]
  personal["Personalized support<br/>(not yet specified)"]
  proactive["Proactive runs from explicit goals, events and schedules<br/>budgets, one stop switch, off by default"]
  outcome["Evaluate: evaluation records,<br/>results over time per agent, model and skill version"]
  evolve["Evolve: candidate version of a skill, prompt,<br/>agent role, routing weight or plan strategy"]
  g3{{"Gate: sandbox, evaluation on the same holdout,<br/>approval, canary<br/>the audit trail is preserved"}}
  active["Active version"]
  rejected["Rejected or rolled back"]
  src -.-> meta -.-> ingest -.-> g2
  g2 -. "fails" .-> draft
  g2 -. "passes" .-> publish
  publish -.-> conflict
  publish -.-> relate
  relate -.-> restructure
  relate -.-> g4 -.-> apply
  apply -.-> personal
  apply -. "uses accumulated knowledge (not yet specified)" .-> proactive
  apply -. "task results and retrieval quality" .-> outcome
  outcome -. "evidence and evaluation references" .-> evolve
  evolve -.-> g3
  g3 -. "passes" .-> active
  g3 -. "fails" .-> rejected
  active -. "from the next task" .-> g4
  outcome -. "kept as experience (not yet specified)" .-> src
  classDef future stroke-dasharray: 5 5
  classDef unspecified stroke-dasharray: 2 6,stroke-width:3px
  class src,meta,ingest,draft,publish,conflict,relate,evolve,active,rejected,apply,proactive,outcome,g2,g3,g4 future
  class restructure,personal unspecified
  linkStyle 7,10,11,18 stroke-dasharray: 2 6,stroke-width:3px
```

- Order. The specification deduplicates at ingestion, before verification. Contradicting items are not removed: they are linked and coexist until a reviewer resolves them.
- What may evolve. An agent role, a skill, a prompt, memory indexing, routing weights and plan strategies. Each version carries its evidence and evaluation references. Policy gates, quotas, audit and release validity are not self-edited, external model weights are not modified, and an independent human approves security and core changes. Memory and skill versions stay fixed during a task; a new version applies from the next task.
- Permission and privacy. Every source record carries consent, scope, licence and classification; the specification records these fields and does not make them a blocking gate, so they are drawn as a record and not as a hexagon. Retrieval filters by authorization before and after the search. A user's correction supersedes, and deleting a source invalidates the facts derived from it.
- Not yet specified (third text, lines 32, 33, 36 and 37). Restructuring existing knowledge and combining it with new experience; personalized support; proactive support that uses accumulated knowledge (the proactive scheduler itself is specified, its use of stored knowledge is not); and a closed loop in which the evaluated result of an improvement is kept as experience.
- Partial foundations of that loop. The entity types Evaluation and Skill and the edges LEARNED_FROM and VERIFIED_BY ([knowledge](../specifications/KNOWLEDGE.md)); the evidence and evaluation references on each evolution version ([evolution](../specifications/EVOLUTION.md)); the delivery chain that ends in "observe, knowledge" ([SDLC](../specifications/SDLC.md)); and, for the project's own development, the records that [SELF_DEVELOPMENT_RUNBOOK.md](../SELF_DEVELOPMENT_RUNBOOK.md) says accumulate as memory in P4 and are evaluated in P6. No document states the loop itself.

## 11. Personal and collective intelligence (planned)

The tenant boundary exists today (tenants, memberships, row-level security). No memory or knowledge is stored, so nothing else in this diagram is implemented. It follows the [tenant](../specifications/TENANT.md) and [knowledge](../specifications/KNOWLEDGE.md) specifications and the policies POL-013 and POL-026 of the [constitution](../PROJECT_CONSTITUTION.md). The hexagon is a governance gate that the tenant specification states. Elements marked "not yet specified" are directions of the owner's third text (in the [instruction record](../../context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)) that no specification states yet. Every other element follows the documents above.

```mermaid
---
config:
  elk:
    lineHops: false
---
flowchart LR
  subgraph ptenant["Personal tenant (default)"]
    pmem["Personal memory and knowledge:<br/>working memory, user learning, preferences"]
  end
  gate{{"Gate: explicit export and import<br/>classification, provenance, licence, review<br/>approved sharing record"}}
  subgraph etenant["Enterprise tenant"]
    emem["Enterprise memory and knowledge:<br/>retrieval filtered by tenant, project and authorization<br/>no all-tenant fallback"]
    subgraph org["Organization"]
      omem["Organization memory<br/>(not yet specified)"]
      subgraph team["Team"]
        tmem["Team memory<br/>(named by POL-013, team scope not yet specified)"]
      end
    end
  end
  pmem <-.-> gate
  gate <-.-> emem
  gate -. "verified personal knowledge to organization knowledge (not yet specified)" .-> omem
  classDef future stroke-dasharray: 5 5
  classDef unspecified stroke-dasharray: 2 6,stroke-width:3px
  class pmem,emem,tmem,gate future
  class omem unspecified
  linkStyle 2 stroke-dasharray: 2 6,stroke-width:3px
```

- Specified. A personal tenant by default and the hierarchy tenant, organization, team, workspace, project. Sharing between personal and enterprise memory is an explicit export and import with classification, provenance, licence and review; the specification does not say which enterprise scope receives it. Graph edges do not cross a scope without an approved sharing record, enterprise data does not flow to personal memory by default, and retrieval never falls back to all tenants.
- Not yet specified (third text, lines 28 and 35). Team memory and organization memory as scopes of the knowledge specification: POL-013 names team memory, and no document names organization memory. Sharing verified personal knowledge with organization knowledge by permission: the specification has review in the export and import, and names neither verification as a condition nor the organization as the target.
- Not drawn. Collective evolution (POL-015, planned for P6) evaluates candidate skills, strategies and team compositions and promotes them or rolls them back. No specification states which memory it draws on, so the diagram does not connect it to any.
