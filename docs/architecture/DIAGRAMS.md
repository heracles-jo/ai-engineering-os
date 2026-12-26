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
