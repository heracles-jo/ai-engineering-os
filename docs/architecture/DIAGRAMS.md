# Architecture and flow diagrams

This document holds the diagrams that the [README](../../README.md) links to instead of carrying. A diagram here follows the implemented code or an approved design document and says which. Dashed elements are planned and have no product code. The decisions behind the diagrams are in the [architecture document](ARCHITECTURE.md), the [specifications](../specifications/) and the [ADRs](../adr/); where a diagram and those documents differ, those documents are right.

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
| 11 | Personal and collective intelligence | [Section 11](#11-personal-and-collective-intelligence-planned) | Planned (P4 to P7) |

## 3. Distributed execution across macOS, Linux and Windows

Every Worker dials out to the Control Plane's gateway; the Control Plane opens no connection to a Worker. The labels are the verification states of the Worker binary from the [platform table](COMMAND_CENTER_GAP.md) (section 4, baseline 2026-12-24), which is the single source for them. A target that the table does not back is not a supported platform ([ADR-040](../adr/ADR-040.md)).

```mermaid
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

Nothing in this diagram is implemented. It is the target flow of the knowledge system for phases P4 to P6, drawn from the [knowledge](../specifications/KNOWLEDGE.md), [evaluation](../specifications/EVALUATION.md) and [evolution](../specifications/EVOLUTION.md) specifications. Hexagons are governance gates. Elements marked "not yet specified" are the owner's stated direction (instruction 40, third text, in the [instruction record](../../context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)) and have no specification text yet.

```mermaid
flowchart TD
  src["Accumulate<br/>sources: notes, approved code diffs, ADRs, tests, reviews<br/>memory: working checkpoints, executed episodes,<br/>facts, procedures, preferences"]
  g1{{"Gate: consent, scope, licence, classification"}}
  ingest["Ingest: normalize, deduplicate,<br/>extract candidate facts and entities"]
  g2{{"Gate: citations and evidence verified<br/>an AI cannot verify its own unsupported facts"}}
  draft["Unsupported: stays a draft"]
  publish["Publish a version, typed as fact, hypothesis,<br/>preference, assertion, decision or outdated"]
  conflict["Contradictions are linked and coexist<br/>until a reviewer resolves them"]
  relate["Relate: ontology entities and typed edges<br/>with sources, confidence and validity,<br/>projected to graph, vector index and wiki"]
  restructure["Restructure and combine with new experience<br/>(not yet specified)"]
  evolve["Evolve: candidate version of a skill, prompt,<br/>agent role, routing weight or plan strategy"]
  g3{{"Gate: sandbox, evaluation on the same holdout,<br/>approval, canary<br/>the audit trail is preserved"}}
  active["Active version"]
  rejected["Rejected or rolled back"]
  g4{{"Gate: authorization filter before and after search<br/>no all-tenant fallback"}}
  apply["Apply: retrieval for a task with source links,<br/>ranked by relevance, quality and recency"]
  proactive["Proactive runs from explicit goals, events and schedules<br/>budgets, one stop switch, off by default"]
  personal["Personalized support<br/>(not yet specified)"]
  outcome["Evaluate the outcome: evaluation records,<br/>results over time per agent, model and skill version"]
  src -.-> g1 -.-> ingest -.-> g2
  g2 -. "fails" .-> draft
  g2 -. "passes" .-> publish
  publish -.-> conflict
  publish -.-> relate
  relate -.-> restructure
  relate -.-> g4
  active -.-> g4
  g4 -.-> apply
  apply -.-> proactive
  apply -.-> personal
  apply -.-> outcome
  proactive -.-> outcome
  outcome -.-> evolve -.-> g3
  g3 -. "passes" .-> active
  g3 -. "fails" .-> rejected
  outcome -. "kept as experience (not yet specified)" .-> src
  classDef future stroke-dasharray: 5 5
  class src,ingest,draft,publish,conflict,relate,restructure,evolve,active,rejected,apply,proactive,personal,outcome,g1,g2,g3,g4 future
```

- Order. The specification deduplicates at ingestion, before verification. Contradicting items are not removed: they are linked and coexist until a reviewer resolves them.
- What may evolve. An agent role, a skill, a prompt, memory indexing, routing weights and plan strategies. Policy gates, quotas, audit and release validity are not self-edited, external model weights are not modified, and an independent human approves security and core changes.
- Permission and privacy. Every source carries consent, scope, licence and classification. Retrieval filters by authorization before and after the search. A user's correction supersedes, and deleting a source invalidates the facts derived from it.
- Not yet specified. Restructuring existing knowledge and combining it with new experience; personalized support; and one closed loop in which the outcome of an improvement is stored again as experience. The specifications end the delivery chain in "observe, knowledge" ([SDLC](../specifications/SDLC.md)), and the loop is described only for the project's own development ([SELF_DEVELOPMENT_RUNBOOK.md](../SELF_DEVELOPMENT_RUNBOOK.md)).

## 11. Personal and collective intelligence (planned)

The tenant boundary exists today (tenants, memberships, row-level security). No memory or knowledge is stored, so nothing else in this diagram is implemented. It follows the [tenant](../specifications/TENANT.md) and [knowledge](../specifications/KNOWLEDGE.md) specifications and the policies POL-013, POL-015 and POL-026 of the [constitution](../PROJECT_CONSTITUTION.md).

```mermaid
flowchart LR
  subgraph ptenant["Personal tenant (default)"]
    pmem["Personal memory and knowledge:<br/>notes, preferences, learning, work results"]
  end
  gate{{"Gate: explicit export and import<br/>classification, provenance, licence, review<br/>approved sharing record"}}
  subgraph etenant["Enterprise tenant"]
    subgraph org["Organization"]
      omem["Organization knowledge<br/>(scope not yet specified)"]
      subgraph team["Team"]
        tmem["Team memory<br/>(named by POL-013, scope not yet specified)"]
        proj["Workspace and project knowledge:<br/>retrieval filtered by tenant, project and authorization"]
      end
    end
  end
  evo["Collective evolution (P6):<br/>skill, strategy and team-composition candidates<br/>evaluated, then promoted or rolled back"]
  pmem <-.-> gate
  gate <-.-> tmem
  tmem -. "promotion (not yet specified)" .-> omem
  tmem -.-> evo
  omem -.-> evo
  classDef future stroke-dasharray: 5 5
  class pmem,omem,tmem,proj,evo,gate future
```

- Specified. A personal tenant by default and the hierarchy tenant, organization, team, workspace, project. Sharing between personal and enterprise memory is an explicit export and import with classification, provenance, licence and review. Graph edges do not cross a scope without an approved sharing record, enterprise data does not flow to personal memory by default, and retrieval never falls back to all tenants.
- Not yet specified. Team and organization memory as scopes of their own (POL-013 names personal and team memory; organization memory is not named), verification as the precondition of sharing, and promotion from a team to the organization. These are the owner's stated direction and are recorded as differences in the instruction record.
