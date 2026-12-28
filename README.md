# AI Engineering OS (AEOS)

**English** | [한국어](README.ko.md) | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

[![ci](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml)

AI Engineering OS (AEOS, a working name) is a self-hosted system for AI-assisted software development with commercial AI coding CLIs across several machines. Its long-term goal is a self-evolving AI engineering OS: a system in which the knowledge, experience, judgement and engineering capability of a person and an organization grow with use, and in which every self-improvement stays under permissions, verification and audit. The project is in early development, in Phase P1 of eight (P0–P7), and what exists today is the foundation of that goal. A Go Control Plane holds identity, tenancy, signed configuration revisions, events and the audit log; a native Worker on each machine connects outbound over mTLS and applies what the Control Plane publishes. Machine enrollment, the Worker connection, configuration synchronization and the first console screens are on `main`. AI provider adapters, multi-agent orchestration, agent monitoring, Windows support, the knowledge system and self-improvement are not implemented: most are specified, and part of the long-term direction is not yet specified (see the Vision section).

English is the base language of this README. Design documents, ADRs and status records in this repository are written in Korean.

## Project Overview

AEOS is not meant to be only a multi-agent orchestrator, a manager of distributed machines or a development-automation platform; those are parts of it. The starting point is two problems described in the [PRD](docs/PRD.md): Skills, prompts, rules and MCP settings are synchronized by hand between machines, and the sessions and experience gathered with each AI tool stay separate. The PRD's goal is to operate AI-assisted development from one console, across machines and providers, and to accumulate project and personal knowledge, starting as a single-user installation and extending to organizations. The long-term direction beyond that is in the Vision section.

The repository builds two binaries. The programs call themselves `aeos-controlplane` and `aeos-worker`; the files that `make build` writes are `bin/controlplane` and `bin/worker`.

- `aeos-controlplane`: REST API, event stream, Worker gateway, configuration store and the embedded web console.
- `aeos-worker`: enrolls a machine, keeps a stream to the Control Plane and follows the owner's configuration. It runs no AI task yet.

Product requirements are thirty owner-decided policies in the [project constitution](docs/PROJECT_CONSTITUTION.md), each traced to a specification and an acceptance case in [`docs/TRACEABILITY.csv`](docs/TRACEABILITY.csv). Non-goals include local LLMs and model training, copying the UI of existing AI services, relaying logins or billing, and unattended use of subscription accounts.

## Vision

The owner's stated goal is a self-evolving AI engineering OS with the seven areas below. The area names are the owner's; the design carries them under the policy names of the [project constitution](docs/PROJECT_CONSTITUTION.md). The table keeps two things apart: what the design documents specify, with the status of that part, and what only the owner's stated direction adds and no specification states yet. Apart from the P0–P1 foundation, nothing here has product code.

| Area | Specified in the design | Design source | Status of the specified part | Awaiting specification |
|---|---|---|---|---|
| Distributed Multi-Agent Orchestration | Agents on several machines and providers are planned, routed and controlled through one Control Plane | POL-009, POL-010, [ORCHESTRATION](docs/specifications/ORCHESTRATION.md) | Foundation In Progress (P1); provider runtimes Planned (P2); orchestration Planned (P3) | None found |
| Autonomous Software Engineering | From requirement through design, implementation, verification, pull request and deployment to learning, with approval by risk | POL-021, [SDLC](docs/specifications/SDLC.md) | Planned (P5) | None found |
| Adaptive Intelligence | Routing that is decided by task, budget, quality, time and availability and learns from results; autonomy by risk and budget; evaluation in layers | POL-006, POL-011, POL-016, [EVALUATION](docs/specifications/EVALUATION.md) | Planned (P3); evaluated promotion of routes P6 | A definition as one area, and growth of judgement stated as a requirement |
| Self-Evolving Knowledge System | Knowledge collected with provenance, verified, versioned, and marked stale or regenerated when its source changes | POL-014, [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | Planned (P4) | Restructuring of knowledge, and combining existing knowledge with new experience |
| Personal Intelligence | A person's working memory, learning and preferences, in a personal tenant by default | POL-001, POL-013, [TENANT](docs/specifications/TENANT.md), [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | Planned (P4) | Personalization |
| Collective Intelligence | Team memory as the policy names it; sharing between personal and enterprise memory by approval; evaluated improvement of skills, strategies and team composition | POL-013, POL-015, POL-026 | Planned: team memory P4, collective evolution P6; the sharing has no phase assigned in the roadmap or task catalogue | A team scope in the knowledge specification; organization memory |
| Governed Continuous Self-Improvement | Improvements are versioned candidates that are evaluated, approved and reversible; the platform's own repository is developed in isolation behind external CI, approval, signing and rollback | POL-027, POL-015, [EVOLUTION](docs/specifications/EVOLUTION.md) | Planned: self-development of this repository from P4, canary and production promotion P5, evolution of skills, prompts and routing P6 | Improvement of development policy (the design keeps a policy change to an ADR and the owner's approval) |

Where the stated direction goes beyond the specifications, the difference is recorded in the [instruction record](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md) for review in a later phase; the last column is that list in short. It is not scheduled work, and it adds no requirement to P1.

## Motivation

- A setting changed on one machine should reach the user's other machines without manual copying, with secrets and machine-specific paths left out.
- AI CLIs from different vendors differ in authentication, automation surface and reporting. An operator needs one place that states what each machine and provider can do, and that blocks what has not been verified instead of reporting success.
- Work delegated to AI agents needs the controls of ordinary engineering: identity, permissions, approval, audit, review and reproducible verification.

## Design Philosophy

- **Policy first.** The thirty policies are the top-level requirements. A change to one needs an ADR and the owner's approval.
- **Commercial AI through official surfaces only.** Local models (Ollama, Hermes) are out of scope. Subscription sign-in happens inside the vendor's official client on the user's machine. AEOS does not collect, relay or share credentials, does not work around quotas and does not switch to a paid API silently. `claude -p` is off by default; where a vendor's automation terms are unclear, use is limited to interactive work or a separately approved API path. Model names and reasoning options are checked per runtime, not assumed.
- **Unverified means blocked.** A capability that has not been confirmed for a provider, OS, CPU architecture and CLI version is treated as unavailable.
- **The Control Plane decides, the Worker executes.** Every control request passes authentication, authorization, policy and audit in the Control Plane. The console holds no command authority of its own.
- **Go-first modular monolith.** One Control Plane binary and one Worker binary; services are split later along existing interfaces ([ADR-001](docs/adr/ADR-001.md)).
- **Evidence over claims.** Results are recorded with the command that produced them. A platform is described by the strongest verification its evidence supports, and a mock test does not count as a provider integration.
- **Phased delivery.** Each phase ends at a gate with stated criteria.
- **Self-improvement under governance.** Self-improvement is not unrestricted self-modification. A change to an agent role, skill, prompt, memory indexing, routing weight or plan strategy is a versioned candidate that passes a sandbox, evaluation on a holdout, approval and a canary before it is active, and it can be rolled back. Policy gates, quotas, audit and release validity are not self-edited, an independent human approves security and core changes, and no agent gives final approval to its own change ([EVOLUTION](docs/specifications/EVOLUTION.md), POL-027). Planned: governed development of this repository through its own orchestrator starts in P4, canary and production promotion follow in P5, and evolution of skills, prompts and routing in P6.

## Key Features

Status labels used in this README:

| Label | Meaning |
|---|---|
| Implemented | Code and automated tests are on `main`. |
| In Progress | Partly on `main` or in open pull requests; open work blocks the phase gate. |
| Planned | Specified in a document; no product code. |
| Experimental | Runs today for development use only, without a compatibility commitment. |
| Not Yet Verified | Code or a build exists; it has not been exercised in the stated environment. |

| Area | What exists | Status |
|---|---|---|
| Identity and tenancy | One-time setup code, passphrase sign-in, cookie sessions, tenants with PostgreSQL row-level security, owner/admin/member roles | Implemented |
| Worker enrollment | One-time enrollment code, key pair generated on the Worker, short-lived client certificate from an internal CA, renewal and revocation | Implemented |
| Worker connection | Outbound mTLS gRPC stream to a dedicated gateway listener, heartbeat and lease, replay after reconnect, optional WSS fallback (off by default) | Implemented |
| Configuration store | Git bundle upload, path, size and secret checks, compare-and-swap publication, signed revisions per scope, rollback as a new revision | Implemented |
| Configuration synchronization | The Worker fetches, verifies and atomically applies revisions, publishes local changes, merges three ways and keeps conflicts on the machine | In Progress: data-safety fixes (task P1-003J) are in review |
| Events and audit | Per-tenant event store served over SSE with replay; hash-chained audit log with verification and export | Implemented |
| Backup and recovery | Sealed backup sets, verification against a separately kept digest, restore drill | Implemented |
| Web console | Setup, sign-in, overview, Workers and configuration sync screens, exported statically and embedded in the Control Plane binary; UI text in Korean only | Implemented (the [UI specification](docs/specifications/UI.md) lists nineteen screens; the others are Planned) |
| Tracing | Server-side OpenTelemetry spans written to structured local logs | Implemented; metrics and exporters are Planned |
| Local deployment | Docker Compose for the Control Plane and PostgreSQL, checked against an allowlist | Experimental |
| OS keychain storage of the Worker key | Selected by `--key-storage`; runs so far used the file store | Not Yet Verified |
| Typed registry for Skills, prompts, rules, MCP servers, plugins and hooks | Specification only | Planned (P2) |
| AI provider and runtime adapters | Contract specified | Planned (P2) |
| Sessions, runs and agent monitoring | Specification only | Planned (P2–P3) |
| Multi-agent orchestration | Specification only | Planned (P3) |
| Windows native Worker | Cross-compiles; no Windows implementation | Planned (P2) |
| Knowledge and memory, autonomous SDLC, evolution, enterprise features | Specifications only | Planned (P4–P7) |

## Technical Differentiation

Nothing in this section is implemented. It compares the design of the knowledge system with a document store, retrieval-augmented generation or an LLM-written wiki, in two parts that are kept apart: what a specification or policy states today, and what the owner's stated direction adds that no specification states yet.

### Specified in the design

Each row is stated by the document named beside it. A phase is given only where the [roadmap](docs/ROADMAP.md) or the [task catalogue](docs/TASK_CATALOG.md) assigns one.

| Capability | Specified in | Status |
|---|---|---|
| Accumulates experience and work results, not only documents: working checkpoints, executed episodes, facts, procedures and preferences, drawn from notes and from approved code diffs, ADRs, tests and reviews | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | Planned (P4) |
| Keeps working memory, user learning, and personal and team memory, with provenance, verification and tracked deletion | POL-013 | Planned (P4) |
| Evaluates accuracy, trust and freshness: citations and evidence are verified before publication, confidence is a score and not a truth claim, and derived knowledge is marked stale or regenerated when its source changes | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md), POL-014 | Planned (P4) |
| Detects duplicates and conflicts: sources are deduplicated at ingestion, and contradicting items stay linked until a reviewer resolves them | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | Planned (P4) |
| Relates knowledge through typed entities and typed edges. Every edge carries its tenant scope, source references, confidence and validity | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | Planned (P4) |
| Shares between personal and enterprise memory only by explicit export and import with classification, provenance, licence and review. No graph edge crosses a scope without an approved sharing record | [TENANT](docs/specifications/TENANT.md), POL-026 | Planned; phase not assigned in the roadmap or task catalogue |
| Evaluates in layers, including agent, model and skill versions over time and the correctness of knowledge. A candidate is compared with its baseline on the same pinned datasets and a holdout | [EVALUATION](docs/specifications/EVALUATION.md) | Planned (P3); candidate versions P6 |
| Improves agent roles, skills, prompts, memory indexing, routing weights and plan strategies as immutable candidate versions that carry their evidence and evaluation references. Policy gates are not self-edited | [EVOLUTION](docs/specifications/EVOLUTION.md), POL-015 | Planned (P6) |
| Runs proactively from explicit goals, events and schedules, with budgets, deduplication and a stop switch; off by default | [EVOLUTION](docs/specifications/EVOLUTION.md), POL-017, [ROADMAP](docs/ROADMAP.md) | Planned (P6) |

### Direction awaiting specification

The rows below come from the owner's third text in the [instruction record](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md). No specification states them yet, so they carry no status and no scheduled phase. The last column is a suggestion for when to review the item, taken from that record; it is not a commitment and not part of the roadmap.

| Direction | What the design has today | Suggested phase for review |
|---|---|---|
| Memory per team and per organization as scopes of the knowledge system | POL-013 names team memory, and [TENANT](docs/specifications/TENANT.md) has the organization and team hierarchy. [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) scopes by tenant and names no team or organization scope | P4, P7 |
| Learning from success and failure, and reusing it | Issue, fix and cause relations in the ontology ([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)); routing that learns from results (POL-006). For this project's own development, the roadmap and the [self-development runbook](docs/SELF_DEVELOPMENT_RUNBOOK.md) describe it | P4, P6 |
| Combining existing knowledge with new experience | Supersession, versioned publication, a user's correction that supersedes, and regeneration of stale derived knowledge ([KNOWLEDGE](docs/specifications/KNOWLEDGE.md), POL-014) | P4, P6 |
| Discovering new relations and restructuring knowledge | Ingestion extracts candidate facts and entities; the ontology's typed edges carry source references, with evidence required for `CAUSED_BY`; manual edits are versioned ([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)) | P4 |
| Personalization, and proactive support that uses accumulated knowledge | Preference memory and user learning ([KNOWLEDGE](docs/specifications/KNOWLEDGE.md), POL-013). The proactive scheduler is specified, but no specification connects it to stored knowledge ([EVOLUTION](docs/specifications/EVOLUTION.md)) | P4, P6 |
| Verification as a condition of sharing personal knowledge with an organization | Review is part of export and import ([TENANT](docs/specifications/TENANT.md)). Verification is not named as a condition, and the organization is not named as the target scope | P4, P7 |
| Improvement of development policy | Outside the evolution scope: policy gates are not self-edited, and a policy changes by ADR and the owner's approval ([EVOLUTION](docs/specifications/EVOLUTION.md), [AGENTS.md](AGENTS.md)). Whether proposals are meant is open | P6 |
| A closed loop in which the evaluated result of an improvement is kept as experience | Partial foundations: the entity types Evaluation and Skill and the edges `LEARNED_FROM` and `VERIFIED_BY` ([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)), the evaluation references on each evolution version ([EVOLUTION](docs/specifications/EVOLUTION.md)), and the development records of the self-development runbook. No document states the loop | P6 |

The flow and the scopes are drawn with the same separation in [DIAGRAMS.md, section 10](docs/architecture/DIAGRAMS.md#10-knowledge-and-experience-flow-planned) and [section 11](docs/architecture/DIAGRAMS.md#11-personal-and-collective-intelligence-planned). An AI may propose knowledge but cannot verify its own unsupported facts, and untrusted content never runs tools ([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)).

## System Architecture

Solid boxes are on `main`. Dashed boxes are planned and have no product code.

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

In P1 the system is one Control Plane binary, one Worker binary, PostgreSQL and Git. The target design adds a workflow engine and an event bus in P3 and derived knowledge stores in P4, behind interfaces that already separate the modules. The target architecture and its execution flow are in [ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md); further diagrams, including the planned flow of knowledge and experience and the personal, team and organization scopes, are in [DIAGRAMS.md](docs/architecture/DIAGRAMS.md). Evaluation (P3), evolution and the proactive scheduler (P6) are planned parts of the Control Plane.

## Distributed Control Plane and Worker Architecture

The Worker always dials out. The Control Plane opens no connection to a Worker, and a Worker needs no inbound port. A Worker runs under the user's own account.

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

- The private key never leaves the Worker. It is kept in the OS keychain or, failing that, in an owner-only file that the Worker reports as weak protection.
- The gateway accepts only certificates it has a record of issuing. Certificates are renewed over the stream; the procedure for the gateway's own certificate is in [WORKER_RENEWAL.md](docs/runbooks/WORKER_RENEWAL.md).
- The transport is gRPC over TLS 1.3. An authenticated WebSocket (WSS) fallback on the same listener is implemented and off by default: the Control Plane accepts it only when started with `--gateway-wss`, which the Compose definition does not pass. Control updates are stored and replayed after a reconnect.
- Details: [Worker specification](docs/specifications/WORKER.md), [ADR-011](docs/adr/ADR-011.md), [ADR-013](docs/adr/ADR-013.md), [ADR-031](docs/adr/ADR-031.md), [ADR-033](docs/adr/ADR-033.md).

## Multi-Agent Orchestration

Status: **Planned (P3)**. No orchestration code exists. The Worker protocol contains draft `Assignment`, `Cancel` and `Result` messages, and the gateway issues no assignment.

The [orchestration specification](docs/specifications/ORCHESTRATION.md) describes the intended design: a task is planned as a DAG that a deterministic validator checks; candidates (runtime, model, effort, Worker) are filtered by policy before they are scored; each choice is stored as a decision record; budget is reserved transactionally; execution runs under leases with epochs and ends with an independent evaluation. Temporal and NATS JetStream are the planned workflow engine and event bus. The task lifecycle is drawn in [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#5-agent-orchestration-and-task-lifecycle-planned).

## AI Provider and Runtime Adapter

Status: **Planned (P2)**. No adapter code exists and the product has made no call to an AI provider.

The contract in the [runtime specification](docs/specifications/RUNTIME.md) has five required operations (`Probe`, `Validate`, `Start`, `Cancel`, `Status`). Every capability carries one of five support states for a given provider, OS, CPU architecture and CLI version: `SUPPORTED`, `APPROVAL_REQUIRED`, `DISABLED_BY_POLICY`, `UNSUPPORTED` or `UNVERIFIED`. Only the first, or the second with a recorded approval, may run. Usage and cost values are marked `ACTUAL`, `ESTIMATED`, `UNKNOWN` or `UNSUPPORTED`.

The planned providers are Claude Code, Codex CLI and, as the third, Google Antigravity CLI ([ADR-005](docs/adr/ADR-005.md)). Provider adapters will reach the operating system only through an OS Adapter ([ADR-040](docs/adr/ADR-040.md)). Credentials stay in the vendor's client on the machine; the Control Plane holds a status and a reference. The [CLI capability matrix](docs/CLI_CAPABILITY_MATRIX.md) is a record from 2026-12-19 made from vendor documentation and local `--help` output, without sign-in, and is to be re-probed in P2.

## Configuration and Skills Synchronization

Status: **In Progress** for file synchronization; **Planned (P2)** for the typed registry.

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

The intended rule is that the Worker replaces or removes a file only while it still holds what the previous revision put there. That rule does not hold in every case at this commit. The [P1 gate report](context/gates/P1_GATE.md) records three behaviours that task P1-003J is repairing: content written with a pause of more than two seconds can be published before the file is finished; a file reverted while its publication is being sent can be overwritten with the published content; and a save made at the instant the Worker puts a revision in place can be lost on that machine.

- What is synchronized today is a directory given to the Worker with `--sync-dir`: `personal` (the owner's scope, published automatically) and `shared` (the organization's scope, received only; owners and admins publish it through the API). The real configuration directories of AI CLIs are not touched.
- Revisions are Git commits with a manifest, signed with Ed25519 by the Control Plane. An upload is refused when a path matches a list of known credential file names, key file prefixes and extensions, or session directories and files; when a file is executable; when content contains the home-directory path of one machine in a recognised form; or when the default rules of gitleaks find a secret. These checks catch only what they recognise: a token in a format without a rule, a short password or a machine path in another form passes, and a published revision cannot be deleted ([ADR-014](docs/adr/ADR-014.md)). Keep secrets out of the synchronized directory.
- Rollback publishes the content of an earlier revision as a new revision. History is not rewritten.
- A registry that knows which file is a Skill, prompt, rule, MCP server, plugin or hook, and renders it into each provider's own format, is planned for P2 (task P2-015). For hooks and other executables the plan covers listing and display only; distributing them stays disabled pending a separate approval.
- Details: [synchronization specification](docs/specifications/SYNC.md), [ADR-014](docs/adr/ADR-014.md) to [ADR-017](docs/adr/ADR-017.md), [ADR-034](docs/adr/ADR-034.md).

## Identity, Security and Governance

Implemented:

- Local sign-in with an argon2id passphrase verifier and `HttpOnly`, `SameSite` session cookies. State-changing requests from another origin are refused. There are no bearer tokens ([ADR-010](docs/adr/ADR-010.md)).
- Tenant and actor come from the session only. PostgreSQL row-level security and separate database roles enforce the tenant boundary ([ADR-006](docs/adr/ADR-006.md)); role decisions are a fixed, default-deny table in Go ([ADR-012](docs/adr/ADR-012.md)).
- Worker identity is an mTLS client certificate from an internal CA, with a record of every issued certificate and revocation ([ADR-011](docs/adr/ADR-011.md)).
- A hash-chained audit log per tenant, with the Control Plane's `audit verify` and `audit export` commands ([ADR-024](docs/adr/ADR-024.md)).
- Supply-chain checks (`make supply-chain`: SBOM, vulnerability and licence reports) and CI actions pinned to full commit ids ([ADR-032](docs/adr/ADR-032.md)).

Planned: OIDC and enterprise SSO, a policy engine (OPA), risk-based approvals, sandboxing and egress allowlists ([security specification](docs/specifications/SECURITY.md)). The [threat model](docs/security/THREAT_MODEL.md) records which controls are implemented and which are only specified. The authentication and permission flow is drawn in [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#7-authentication-and-authorization).

Governance of the project itself is part of the design: policies in [`policies/POLICY_REGISTRY.yaml`](policies/POLICY_REGISTRY.yaml), decisions as [ADRs](docs/adr/), phase gates in [`context/gates/`](context/gates/), and a backlog registry in [`context/BACKLOG.yaml`](context/BACKLOG.yaml).

## Observability and Agent Monitoring

Implemented: an append-only event store per tenant with an SSE stream that the console follows ([ADR-019](docs/adr/ADR-019.md)); structured JSON logs; server-owned OpenTelemetry spans whose only sink is the local log. The console shows Workers, their connection and certificate state, and the configuration revision each has applied.

Planned (P2–P3): metrics; provider, session and run telemetry with identifiers correlated from tenant to trace; usage and cost with the value kinds above; session states and stall detection; provider, session and multi-agent control screens ([observability specification](docs/specifications/OBSERVABILITY.md), [gap analysis](docs/architecture/COMMAND_CENTER_GAP.md)). An OTLP exporter, a collector and dashboards require separate owner approval. Credentials, API keys and OAuth tokens are never collected.

## Supported Platforms

A target platform is not a supported platform until it is verified. The verification states are defined in [ADR-040](docs/adr/ADR-040.md), and the authoritative table, with evidence and limits, is section 4 of the [gap analysis](docs/architecture/COMMAND_CENTER_GAP.md). The summary below covers the Go binaries as of that table's baseline (2026-12-24).

| Platform | Worker | Control Plane |
|---|---|---|
| macOS arm64 | `PHYSICAL_DEVICE_VERIFIED` | `PHYSICAL_DEVICE_VERIFIED` |
| Linux amd64 | `CI_VERIFIED` | `CI_VERIFIED` |
| Linux arm64 | `BUILD_VERIFIED` | `VM_VERIFIED` (Compose in a Linux VM on Apple Silicon) |
| macOS amd64 | `BUILD_VERIFIED` | `BUILD_VERIFIED` |
| Windows amd64 and arm64, native | `BUILD_VERIFIED`, no Windows implementation | `BUILD_VERIFIED`, no Windows implementation |
| Windows WSL2 | `NOT_VERIFIED` | `NOT_VERIFIED` |

`BUILD_VERIFIED` means the code compiles and passes `go vet` for that target; nothing was run. The macOS arm64 runs did not cover OS keychain storage or a direct LAN connection between the machines. The console has been exercised in headless Chromium on macOS arm64 and Linux amd64 only. Podman, Synology NAS and mobile browsers are `NOT_VERIFIED`. Windows native support is planned for P2.

A distributed layout across macOS, Linux and Windows is drawn in [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#3-distributed-execution-across-macos-linux-and-windows).

## Technology Stack

In use. Tool versions are pinned in [`mise.toml`](mise.toml), Go modules in [`go.mod`](go.mod), web dependencies in [`web/package.json`](web/package.json) and the PostgreSQL image in [`deploy/compose/compose.yaml`](deploy/compose/compose.yaml). Git has a minimum version, and Docker and Compose on the host are not pinned ([ADR-004](docs/adr/ADR-004.md), [ADR-009](docs/adr/ADR-009.md)).

| Layer | Technology |
|---|---|
| Control Plane and Worker | Go 1.27, chi, pgx, goose, cobra, gRPC and Protocol Buffers, WebSocket, OpenTelemetry SDK |
| Database | PostgreSQL 18 |
| Configuration store | Git (2.38 or later), gitleaks |
| Web console | Next.js 16, React 19, TypeScript, Tailwind CSS, TanStack Query |
| Contracts | OpenAPI, Protocol Buffers (buf), JSON Schema for events, vacuum |
| Tests | Go tests, Vitest, Playwright |
| Tooling and CI | mise, pnpm, Docker Compose, syft, osv-scanner, GitHub Actions on GitHub-hosted runners |

Planned and not in the repository: Temporal, NATS JetStream, OPA (P3); Qdrant and Neo4j (P4).

## Repository Structure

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

## Getting Started

The steps below start a local development deployment. It has been run on macOS arm64 with Docker Desktop and on Linux amd64 in CI. It is not a production deployment, and it does not replace a test on two machines.

Read [COMPOSE.md](docs/runbooks/COMPOSE.md) before running anything: it is the procedure, and what follows is a summary. Prerequisites, from that runbook except where a bullet names another source:

- A non-administrator account.
- A local Docker Engine of the machine's own architecture, version 28 or later, with Compose 2.26 or later. Before Engine 28 a port published on `127.0.0.1` can be reached from other machines on the same network segment. Remote Docker is not used.
- Python 3.9 or later, OpenSSL and mise. Git is not in the runbook's list: the Worker runs the `git` it finds in `PATH`, and the two-machine procedure ([P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md)) asks for Git 2.38 or later there.
- Encrypted storage for the development user's home directory and for Docker's disk.

```sh
mise install                  # toolchain pinned in mise.toml
mise exec -- make dev-up      # build, prepare private files, start PostgreSQL and the Control Plane
mise exec -- make dev-code    # print the one-time setup code for /setup
```

1. Open the HTTPS address that `dev-up` prints, trust the generated certificate as [COMPOSE.md](docs/runbooks/COMPOSE.md) describes, and redeem the setup code at `/setup`.
2. On the Workers screen, issue an enrollment code. On the host, enroll and run a Worker:

   ```sh
   bin/worker enroll --server <host:gateway-port> --server-fingerprint <fingerprint>
   bin/worker run --sync-dir <directory>
   ```

   `--server` takes the address of the Worker gateway (port 8443 by default), not the web port, and the fingerprint is the one the Workers screen shows. The enrollment code is read from standard input or `AEOS_ENROLLMENT_CODE`, not from a flag. Use a directory of its own for `--sync-dir`.
3. Stop the deployment with `mise exec -- make dev-down`. The database volume and the development directory are kept.

Ports, directories, certificate renewal and recovery are covered in [COMPOSE.md](docs/runbooks/COMPOSE.md) and [RECOVERY.md](docs/runbooks/RECOVERY.md); the two-machine procedure is in [P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md).

To read the design, start with the [constitution](docs/PROJECT_CONSTITUTION.md), the [PRD](docs/PRD.md), the [architecture](docs/architecture/ARCHITECTURE.md) and the [source validation record](docs/SOURCE_VALIDATION.md).

## Development Workflow

Run through mise so that the pinned toolchain is used:

| Command | What it does |
|---|---|
| `mise exec -- make check` | Console lint, tests and build; Go format, vet, tests and builds; record checks; Compose allowlist check; contract checks |
| `mise exec -- make test-integration` | Integration tests against a throwaway PostgreSQL container (needs Docker) |
| `mise exec -- make test-e2e` | Browser tests against the real binaries (needs Docker and Playwright's Chromium) |
| `mise exec -- make test-compose` | Starts and inspects a temporary Compose deployment |
| `mise exec -- make contract-breaking` | Compatibility of the Worker protocol and the implemented REST operations against a base ref |
| `mise exec -- make docs-check` | Consistency of policies, traceability, acceptance cases and CI workflow rules, and the tests of the pull request audit tool. It checks records and runs no product tests |
| `mise exec -- make supply-chain` | SBOM, vulnerability and licence reports |

Development is carried out by AI coding agents under [AGENTS.md](AGENTS.md), with the owner approving policy changes and high-risk changes. The user signs in to each vendor's CLI through the official client; an agent works in that signed-in environment and does not handle credentials. It starts from [`prompts/MASTER_PROMPT.md`](prompts/MASTER_PROMPT.md) and the prompt of the current phase in [`prompts/phases/`](prompts/phases/). Each task has an id, its own worktree and branch (`agent/<task-id>-<attempt>`) and a pull request. Tasks of the current phase are queued in [`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml), and the status log [`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md) is updated after a merge.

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

The agent that wrote a change does not review or approve it. Two reviewers read the change independently of each other, where possible at the same commit. The first is a model of the provider that did not implement the reviewed range: Codex CLI when Claude Code implemented it, a fresh-context Claude Code reviewer when Codex implemented it. The second is a fresh-context reviewer that has received neither the author's context nor its conclusions. The fixes of a round start only after both reports have arrived, without exception: a CI failure found during a round is fixed in the same batch. A CI failure that appears before the reviews have started can be fixed straight away. The corrected commit gets a fresh CI run, each reviewer re-reads the changed range, and the reviewer that raised a finding closes it.

A pull request is merged without asking the owner only when all the conditions in [AGENTS.md](AGENTS.md) hold: the acceptance criteria are met; unit, integration and regression tests pass; CI passes on the latest commit; both reviews pass; security and architecture policies are observed; the base is the current `main` and there is no conflict; the change has a history and can be rolled back; and the protection rules and required approvals of the target branch are satisfied. If one does not hold, the pull request is not merged and that is reported. High-risk changes wait for the owner's explicit approval even when all of them hold.

Details are in [ADR-018](docs/adr/ADR-018.md), [ADR-027](docs/adr/ADR-027.md) and [ADR-035](docs/adr/ADR-035.md); CI is described in [ADR-032](docs/adr/ADR-032.md) and [CI_RUNNERS.md](docs/runbooks/CI_RUNNERS.md). Through P3 development is centred on Claude Code. Development by AEOS's own orchestrator with at least two providers is planned from P4 and depends on the [Development Transition Gate](docs/DEVELOPMENT_TRANSITION.md), whose ten conditions have not been run.

## Current Implementation Status

As of 2026-12-26:

| Phase | State |
|---|---|
| P0 Architecture & Foundation | Complete. Gate approved by the owner on 2026-12-19 ([report](context/gates/P0_GATE.md)). |
| P1 Core & Synchronization | In progress. The gate is not passed and P2 has not started. |
| P2–P7 | Planned. |

- The [P1 gate report](context/gates/P1_GATE.md) of 2026-12-24 assesses sixteen of nineteen exit criteria as met. It is the authors' assessment, and the gate is to be judged again.
- Open before the gate: the synchronization data-safety fixes of task P1-003J ([pull request #50](https://github.com/heracles-jo/ai-engineering-os/pull/50), in review), a repeat of the two-machine synchronization and resource measurements on the merged code, and two independent reviews of the reassessed gate report against the current `main` ([ADR-038](docs/adr/ADR-038.md)).
- Acceptance cases of the thirty policies ([`evals/CASES.json`](evals/CASES.json)): 1 `PASSED`, 11 `PARTIAL`, 18 `NOT_RUN`. Seventeen of the `NOT_RUN` cases are first due in P2 or later.
- Until [backlog](context/BACKLOG.yaml) item BL-296 is solved and verified, configuration synchronization is for development and verification only, not for production, sensitive settings or real users' data ([owner decision](context/audits/2026-12-28_OWNER_DECISION_32.md) of 2026-12-28): a file the Worker holds back can be published to the other machines without a question when it is away for a moment and comes back, and it then stays in the revision history.
- No AI provider is connected, and nothing has been deployed to production.

Current records: [`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md) (log), [`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml) (tasks), [`context/HANDOFF.md`](context/HANDOFF.md) (handoff), [`context/BACKLOG.yaml`](context/BACKLOG.yaml) (known limits and deferred work).

## Development Roadmap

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

| Phase | Scope | Status |
|---|---|---|
| P0 Architecture & Foundation | Policies, contracts, version pins, Go and web skeleton, CI, tenant schema | Complete |
| P1 Core & Synchronization | Worker enrollment, mTLS, heartbeat, Git-based configuration synchronization with conflict handling and rollback, console, audit, backup | In progress |
| P2 Multi-AI Runtime | Provider registry, adapters for official CLIs and SDKs, capability probes, sessions and single runs, OS Adapter and Windows native Worker, minimal telemetry | Planned |
| P3 Adaptive Orchestration | Workflow engine and event bus, DAG, routing by model, effort and Worker, budget ledger, worktrees, evaluation, checkpoints | Planned |
| P4 Memory & Knowledge | Source ingestion with provenance, retrieval, knowledge projections | Planned |
| P5 Autonomous SDLC & Self-Development | Pull request and branch protection integration, CI deployment, independent security gate | Planned |
| P6 Collective Evolution & Proactive | Evaluation of candidate versions, goal scheduling, cost optimization | Planned |
| P7 Enterprise Platform | SSO, organizations, isolation, high availability, platform certification | Planned |

By vision area: P1 and P2 build the distributed foundation (Control Plane, Workers, provider runtimes). P3 adds multi-agent orchestration with adaptive routing and evaluation. P4 adds the knowledge system with personal and team memory, and governed development of this repository through its own orchestrator starts there. P5 adds autonomous software engineering and the canary and production promotion of the platform's own changes. P6 adds collective evolution and proactive runs, which are off by default. P7 adds organizations. P2 to P7 have not started. The directions listed as awaiting specification are not in this schedule.

Scope, gates and the planning estimate are in [ROADMAP.md](docs/ROADMAP.md); tasks are in [TASK_CATALOG.md](docs/TASK_CATALOG.md). A phase is entered only when every condition of the previous gate is met ([ADR-038](docs/adr/ADR-038.md)). A release after P7 needs the owner's approval.

## References

Five open-source projects are the official References of this project. Each was read at a pinned commit, without installing, building or running it. The analysis and the verdict on every idea are in [REFERENCE_ANALYSIS.md](docs/architecture/REFERENCE_ANALYSIS.md) and sections 5 and 6 of the [gap analysis](docs/architecture/COMMAND_CENTER_GAP.md); the rules for using a Reference are in [ADR-039](docs/adr/ADR-039.md).

**Direct technical adoption: none.** No code, protocol definition, schema, UI text or asset of any Reference is in this repository, and none is a dependency. All five are design references: their ideas were compared with AEOS's own decisions. From P2 onwards a task with a related Reference follows the procedure of ADR-039: it reuses the recorded analysis where that analysis covers the same feature at the same commit, reads the Reference's source only where the version, the feature or the recorded evidence requires it, and designs independently. P2 has not started, so no implementation has followed that procedure yet.

| Reference | Area it informs | What the records show |
|---|---|---|
| [Overseer](https://github.com/ErzenXz/overseer) | Machine and provider inventory, capability and sign-in state reporting, Worker update and rollback | Design reference. Ideas in line with AEOS decisions include reporting an unknown state as unknown and never showing an unread metric as zero. Driving CLIs through undocumented channels and sending account identifiers to the hub are not followed. |
| [Trizano](https://github.com/1molchuan/Trizano) | Adapter shape (required and optional capabilities), probe depth, process-tree handling per OS including Windows, hand-over between machines | Design reference, ideas only: the project is AGPL-3.0 and nothing is copied from it. Finding sessions by reading a CLI's own files is not followed. |
| [Paseo](https://github.com/getpaseo/paseo) | Adapter contract, opaque resume handles, incomplete model catalogues, graceful and forced stop | Design reference. Reading a CLI's credential store and commanding a machine without a control plane are not followed. |
| [Agent Dashboard](https://github.com/dustinblack/agent-dashboard) | Telemetry: per-provider telemetry capability, reported cost kept apart from estimated cost | Design reference. Receiving telemetry emitted by a CLI depends on a separate owner approval. Inferring state from terminal text is not followed. |
| [Claude-Code-Agent-Monitor](https://github.com/hoangsonww/Claude-Code-Agent-Monitor) | Agent and session monitoring: waiting reasons, stall determination, usage accounting, monitoring screens | Analysis recorded; most of its ideas have no corresponding AEOS decision yet or match one only in part. Reading CLI transcripts, session files, state databases and process lists is not followed. |

## Contributing

The project is developed by its owner with AI coding agents. No process for external contributions has been defined.

Changes follow [AGENTS.md](AGENTS.md) and the workflow above: one bounded task per pull request, results recorded with the commands that produced them, and no feature outside the current phase marked as complete. Documentation is kept current with the code in the pull request that makes the change, and the translated READMEs follow this English one.

## License

The license of this repository has not been determined. The repository contains no `LICENSE` file, and this README does not grant one.
