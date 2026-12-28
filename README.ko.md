# AI Engineering OS (AEOS)

[English](README.md) | **한국어** | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

[![ci](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml)

AI Engineering OS(AEOS, 가칭)는 여러 장비에서 상용 AI coding CLI를 써서 하는 소프트웨어 개발을 위한 self-hosted 시스템입니다. 장기 목표는 스스로 발전하는 AI engineering OS(Self-Evolving AI Engineering OS)입니다. 쓸수록 개인과 조직의 지식, 경험, 판단 능력, 소프트웨어 개발 역량이 자라고, 모든 자가개선이 권한, 검증, 감사의 통제 아래에 있는 시스템입니다. 프로젝트는 개발 초기로 여덟 단계(P0–P7) 가운데 P1에 있으며, 지금 있는 것은 그 목표의 기반입니다. Go로 작성한 Control Plane이 신원, tenant, 서명된 설정 revision, event, 감사 기록을 관리하고, 각 장비의 native Worker가 mTLS로 Control Plane에 접속해 Control Plane이 게시한 내용을 적용합니다. 장비 등록, Worker 연결, 설정 동기화, 첫 console 화면은 `main`에 있습니다. AI provider adapter, multi-agent orchestration, agent 모니터링, Windows 지원, 지식 시스템, 자가개선은 구현되지 않았습니다. 대부분은 명세가 있고, 장기 방향의 일부는 아직 명세가 없습니다(비전 절 참고).

이 문서는 영어 [README.md](README.md)의 번역입니다. 기준 문서는 영어판이며, 두 문서가 다르면 영어판이 맞습니다. 다이어그램의 label과 code block은 영어 그대로 둡니다. 이 저장소의 설계 문서, ADR, 상태 기록은 한국어로 작성되어 있습니다.

## 프로젝트 개요

AEOS는 multi-agent orchestrator, 분산 장비 관리 도구, 개발 자동화 플랫폼 가운데 하나로만 정의되지 않습니다. 그것들은 AEOS의 일부입니다. 출발점은 [PRD](docs/PRD.md)가 적은 두 가지 문제입니다. Skill, prompt, 규칙, MCP 설정을 장비 사이에서 손으로 맞춰야 하고, AI 도구마다 세션과 쌓인 경험이 따로 흩어집니다. PRD의 목표는 여러 장비와 provider에 걸친 AI 기반 개발을 하나의 console에서 운영하고 프로젝트와 개인의 지식을 축적하는 것이며, 개인용으로 시작해 조직으로 확장합니다. 그 너머의 장기 방향은 비전 절에 있습니다.

이 저장소는 binary 두 개를 만듭니다. program이 스스로 밝히는 이름은 `aeos-controlplane`과 `aeos-worker`이고, `make build`가 만드는 파일은 `bin/controlplane`과 `bin/worker`입니다.

- `aeos-controlplane`: REST API, event stream, Worker gateway, 설정 저장소, 내장 web console.
- `aeos-worker`: 장비를 등록하고 Control Plane과의 stream을 유지하며 소유자의 설정을 따릅니다. 아직 AI task를 실행하지 않습니다.

제품 요구사항은 소유자가 정한 정책 30개([프로젝트 헌법](docs/PROJECT_CONSTITUTION.md))이고, 정책마다 명세와 수용 시험이 [`docs/TRACEABILITY.csv`](docs/TRACEABILITY.csv)로 이어집니다. 비목표는 local LLM과 모델 학습, 기존 AI 서비스 UI의 복제, 로그인이나 과금의 중계, 구독 계정의 무인 사용 등입니다.

## 비전

소유자가 밝힌 목표는 아래 일곱 영역을 가진 Self-Evolving AI Engineering OS입니다. 영역의 이름은 소유자의 것이고, 설계는 이를 [프로젝트 헌법](docs/PROJECT_CONSTITUTION.md)의 정책 이름으로 담고 있습니다. 표는 두 가지를 나누어 적습니다. 설계 문서가 명세한 것과 그 부분의 상태, 그리고 소유자가 밝힌 방향에만 있고 아직 어떤 명세에도 없는 것입니다. P0–P1의 기반을 빼면 여기의 어느 것도 제품 code가 없습니다.

| 영역 | 설계에 명세된 것 | 설계 근거 | 명세된 부분의 상태 | 명세를 기다리는 것 |
|---|---|---|---|---|
| Distributed Multi-Agent Orchestration | 여러 장비와 provider의 agent를 하나의 Control Plane을 통해 계획하고 배정하고 제어합니다 | POL-009, POL-010, [ORCHESTRATION](docs/specifications/ORCHESTRATION.md) | 기반은 진행 중 (P1), provider runtime은 계획 (P2), orchestration은 계획 (P3) | 찾지 못했습니다 |
| Autonomous Software Engineering | 요구사항에서 설계, 구현, 검증, pull request, 배포를 거쳐 학습까지 이어지며, 위험도에 따라 승인을 받습니다 | POL-021, [SDLC](docs/specifications/SDLC.md) | 계획 (P5) | 찾지 못했습니다 |
| Adaptive Intelligence | 작업, 예산, 품질, 시간, 가용성으로 정하고 결과에서 배우는 routing, 위험과 예산에 따른 자율성, 여러 층의 평가 | POL-006, POL-011, POL-016, [EVALUATION](docs/specifications/EVALUATION.md) | 계획 (P3). 평가를 거친 route의 승격은 P6 | 하나의 영역으로서의 정의, 그리고 판단 능력의 성장을 요구로 적은 문장 |
| Self-Evolving Knowledge System | 출처와 함께 수집하고, 검증하고, version을 매기며, 원본이 바뀌면 stale로 표시하거나 다시 만드는 지식 | POL-014, [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 계획 (P4) | 지식의 재구성, 기존 지식과 새 경험의 결합 |
| Personal Intelligence | 한 사람의 작업 기억, 학습, 선호. 기본은 개인 tenant입니다 | POL-001, POL-013, [TENANT](docs/specifications/TENANT.md), [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 계획 (P4) | 개인화 |
| Collective Intelligence | 정책이 이름을 든 팀 기억, 승인을 거치는 개인 기억과 기업 기억 사이의 공유, 그리고 Skill·전략·팀 조합을 평가해 개선하는 것 | POL-013, POL-015, POL-026 | 계획. 팀 기억은 P4, 집단 진화는 P6. 공유는 로드맵과 task 목록에 Phase가 배정되어 있지 않습니다 | 지식 명세의 팀 범위, 조직 기억 |
| Governed Continuous Self-Improvement | 개선은 평가와 승인을 거치고 되돌릴 수 있는 version 후보입니다. 플랫폼 자신의 저장소는 격리해 개발하며 외부 CI, 승인, 서명, rollback을 거칩니다 | POL-027, POL-015, [EVOLUTION](docs/specifications/EVOLUTION.md) | 계획. 이 저장소의 자체 개발은 P4부터, canary와 production 승격은 P5, Skill·prompt·routing의 진화는 P6 | 개발 정책의 개선 (설계는 정책 변경을 ADR과 소유자의 승인에 둡니다) |

밝힌 방향이 명세를 넘어서는 곳은 그 차이를 [지시 기록](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)에 적어 뒤의 Phase에서 검토합니다. 마지막 열은 그 목록을 줄인 것입니다. 일정이 잡힌 작업이 아니며, P1에는 어떤 요구사항도 더하지 않습니다.

## 배경과 동기

- 한 장비에서 바꾼 설정은 손으로 복사하지 않아도 사용자의 다른 장비에 반영되어야 하며, 비밀 값과 장비별 경로는 제외되어야 합니다.
- 공급자마다 AI CLI의 인증, 자동화 수단, 보고 내용이 다릅니다. 운영자에게는 장비와 provider마다 무엇이 가능한지를 한곳에서 보여 주고, 검증되지 않은 것은 성공으로 꾸미지 않고 막는 체계가 필요합니다.
- AI agent에게 맡기는 작업에도 일반적인 엔지니어링의 통제가 필요합니다. 신원, 권한, 승인, 감사, 리뷰, 재현 가능한 검증이 그것입니다.

## 설계 철학

- **정책 우선.** 정책 30개가 최상위 요구사항입니다. 정책을 바꾸려면 ADR과 소유자의 승인이 필요합니다.
- **상용 AI만, 공식 수단으로만.** local 모델(Ollama, Hermes)은 대상이 아닙니다. 구독 로그인은 사용자의 장비에 있는 공급자의 공식 client 안에서만 합니다. AEOS는 자격 증명을 수집·중계·공유하지 않고, quota를 우회하지 않으며, 유료 API로 조용히 전환하지 않습니다. `claude -p`는 기본으로 꺼져 있습니다. 공급자의 자동화 허용 범위가 불명확하면 대화형 작업으로 제한하거나 별도로 승인된 API 경로를 씁니다. 모델 이름과 추론 옵션은 가정하지 않고 runtime별로 확인합니다.
- **검증되지 않은 것은 막습니다.** provider, OS, CPU architecture, CLI version에 대해 확인되지 않은 capability는 쓸 수 없는 것으로 다룹니다.
- **Control Plane이 결정하고 Worker가 실행합니다.** 모든 제어 요청은 Control Plane의 인증, 권한, 정책, 감사를 거칩니다. console 자체에는 명령 권한이 없습니다.
- **Go-first modular monolith.** Control Plane binary 하나와 Worker binary 하나로 시작하고, 서비스는 기존 interface를 따라 나중에 분리합니다([ADR-001](docs/adr/ADR-001.md)).
- **주장보다 증거.** 결과는 그것을 낸 명령과 함께 기록합니다. 플랫폼은 증거가 뒷받침하는 가장 강한 검증 상태로만 적고, mock test는 provider 연동으로 치지 않습니다.
- **단계별 진행.** 각 Phase는 기준이 명시된 gate로 끝납니다.
- **통제 아래의 자가개선.** 자가개선은 무제한의 자기 수정이 아닙니다. agent 역할, Skill, prompt, 기억 색인, routing 가중치, 계획 전략의 변경은 version이 붙은 후보이고, sandbox, holdout 평가, 승인, canary를 거친 뒤에야 활성화되며 되돌릴 수 있습니다. 정책 gate, quota, 감사, release의 유효성은 스스로 고치지 않고, 보안과 핵심 변경은 독립된 사람이 승인하며, 어떤 agent도 자기 변경을 최종 승인하지 않습니다([EVOLUTION](docs/specifications/EVOLUTION.md), POL-027). 계획입니다. 자체 Orchestrator를 통한 이 저장소의 통제된 개발은 P4에서 시작하고, canary와 production 승격은 P5, Skill·prompt·routing의 진화는 P6입니다.

## 주요 기능

이 README에서 쓰는 상태 표기:

| 표기 | 뜻 |
|---|---|
| 구현됨 (Implemented) | code와 자동화된 test가 `main`에 있습니다. |
| 진행 중 (In Progress) | 일부가 `main`에 있거나 열린 pull request에 있고, 남은 작업이 Phase gate를 막고 있습니다. |
| 계획 (Planned) | 문서에 명세되어 있고 제품 code는 없습니다. |
| 실험적 (Experimental) | 지금 실행되지만 개발 용도 전용이며 호환성을 약속하지 않습니다. |
| 미검증 (Not Yet Verified) | code나 build는 있으나 해당 환경에서 실행해 확인하지 않았습니다. |

| 영역 | 있는 것 | 상태 |
|---|---|---|
| 신원과 tenant | 일회용 설정 code, passphrase 로그인, cookie 세션, PostgreSQL row-level security를 쓰는 tenant, owner/admin/member 역할 | 구현됨 |
| Worker 등록 | 일회용 등록 code, Worker에서 만드는 key pair, 내부 CA가 발급하는 단기 client 인증서, 갱신과 폐기 | 구현됨 |
| Worker 연결 | 전용 gateway listener로 나가는 mTLS gRPC stream, heartbeat와 lease, 재접속 뒤 replay, 선택 사항인 WSS fallback(기본은 꺼짐) | 구현됨 |
| 설정 저장소 | Git bundle 업로드, 경로·크기·비밀 검사, compare-and-swap 게시, scope별 서명된 revision, 새 revision으로 하는 rollback | 구현됨 |
| 설정 동기화 | Worker가 revision을 받아 검증하고 원자적으로 적용하며, local 변경을 게시하고, 3-way 병합을 하고, 충돌은 그 장비에 남깁니다 | 진행 중: 데이터 안전성 수정(task P1-003J)이 리뷰 중입니다 |
| Event와 감사 | tenant별 event 저장소와 replay를 지원하는 SSE, hash chain 감사 기록과 그 검증·내보내기 | 구현됨 |
| Backup과 복구 | 봉인된 backup 세트, 따로 보관한 digest에 대한 검증, 복구 훈련 | 구현됨 |
| Web console | 초기 설정, 로그인, 개요, Worker, 설정 동기화 화면. 정적으로 export해 Control Plane binary에 내장합니다. 화면 문구는 한국어뿐입니다 | 구현됨 ([UI 명세](docs/specifications/UI.md)의 화면은 열아홉이고 나머지는 계획입니다) |
| Tracing | 서버 쪽 OpenTelemetry span을 구조화된 local log로 기록 | 구현됨. metric과 exporter는 계획 |
| Local 배포 | Control Plane과 PostgreSQL의 Docker Compose 구성, 허용 목록으로 검사 | 실험적 |
| Worker key의 OS keychain 보관 | `--key-storage`로 선택합니다. 지금까지의 실행은 파일 보관을 썼습니다 | 미검증 |
| Skill, prompt, 규칙, MCP server, plugin, hook의 종류를 아는 registry | 명세만 있음 | 계획 (P2) |
| AI provider와 runtime adapter | 계약이 명세됨 | 계획 (P2) |
| 세션, run, agent 모니터링 | 명세만 있음 | 계획 (P2–P3) |
| Multi-agent orchestration | 명세만 있음 | 계획 (P3) |
| Windows native Worker | cross compile만 됩니다. Windows용 구현은 없습니다 | 계획 (P2) |
| 지식과 기억, 자율 SDLC, 진화, 기업용 기능 | 명세만 있음 | 계획 (P4–P7) |

## 기술적 차별점

이 절의 어느 것도 구현되어 있지 않습니다. 지식 시스템의 설계를 문서 저장소, RAG, LLM이 쓰는 wiki와 견주되, 두 부분으로 나누어 적습니다. 지금 명세나 정책이 적고 있는 것, 그리고 소유자가 밝힌 방향이 더하지만 아직 어떤 명세에도 없는 것입니다.

### 설계에 명세된 것

각 행은 옆에 적은 문서가 적고 있는 것입니다. Phase는 [로드맵](docs/ROADMAP.md)이나 [task 목록](docs/TASK_CATALOG.md)이 배정한 경우에만 적었습니다.

| 기능 | 명세된 곳 | 상태 |
|---|---|---|
| 문서만이 아니라 경험과 작업 결과를 축적합니다: 작업 checkpoint, 실행한 episode, 사실, 절차, 선호. 원천은 노트와 승인된 code diff, ADR, test, review입니다 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 계획 (P4) |
| 작업 기억, 사용자 학습, 개인과 팀의 기억을 두고, 출처·검증·삭제를 추적합니다 | POL-013 | 계획 (P4) |
| 정확성, 신뢰도, 최신성을 평가합니다: 게시 전에 인용과 근거를 검증하고, confidence는 점수이지 사실 판정이 아니며, 원본이 바뀌면 파생 지식을 stale로 표시하거나 다시 만듭니다 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md), POL-014 | 계획 (P4) |
| 중복과 상충을 찾습니다: 수집 단계에서 source의 중복을 없애고, 서로 모순되는 항목은 reviewer가 해결할 때까지 연결된 채로 함께 둡니다 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 계획 (P4) |
| 종류가 정해진 entity와 edge로 지식을 잇습니다. 모든 edge는 tenant 범위, 출처 참조, confidence, 유효성을 가집니다 | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 계획 (P4) |
| 개인 기억과 기업 기억 사이의 공유는 분류, 출처, license, review를 갖춘 명시적 export와 import로만 합니다. 승인된 공유 기록 없이는 graph edge가 범위를 넘지 않습니다 | [TENANT](docs/specifications/TENANT.md), POL-026 | 계획. 로드맵과 task 목록에 Phase가 배정되어 있지 않습니다 |
| 여러 층으로 평가합니다. agent·model·Skill version의 시간에 따른 결과와 지식의 정확성이 들어 있고, 후보는 고정된 같은 dataset과 holdout으로 기준선과 비교합니다 | [EVALUATION](docs/specifications/EVALUATION.md) | 계획 (P3). 후보 version은 P6 |
| agent 역할, Skill, prompt, 기억 색인, routing 가중치, 계획 전략을 근거와 평가 참조를 가진 불변의 version 후보로 개선합니다. 정책 gate는 스스로 고치지 않습니다 | [EVOLUTION](docs/specifications/EVOLUTION.md), POL-015 | 계획 (P6) |
| 명시된 목표, event, 일정에서 시작해 능동적으로 실행합니다. 예산, 중복 방지, 중지 스위치가 있고 기본은 꺼짐입니다 | [EVOLUTION](docs/specifications/EVOLUTION.md), POL-017, [ROADMAP](docs/ROADMAP.md) | 계획 (P6) |

### 명세를 기다리는 방향

아래 행은 [지시 기록](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)에 있는 소유자의 셋째 글에서 온 것입니다. 아직 어떤 명세도 이것을 적고 있지 않으므로 상태도, 일정이 잡힌 Phase도 없습니다. 마지막 열은 그 항목을 언제 검토할지에 대한 제안이며 그 기록에서 가져왔습니다. 약속이 아니고 로드맵의 일부도 아닙니다.

| 방향 | 지금 설계에 있는 것 | 검토를 제안하는 Phase |
|---|---|---|
| 지식 시스템의 범위로서의 팀별·조직별 기억 | POL-013이 팀 기억의 이름을 들고, [TENANT](docs/specifications/TENANT.md)에 조직과 팀의 계층이 있습니다. [KNOWLEDGE](docs/specifications/KNOWLEDGE.md)는 tenant로 범위를 정하며 팀이나 조직 범위는 없습니다 | P4, P7 |
| 성공과 실패에서 배우고 다시 쓰는 것 | ontology의 issue, fix, 원인 관계([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)), 결과에서 배우는 routing(POL-006). 이 프로젝트 자신의 개발에 대해서는 로드맵과 [자체 개발 runbook](docs/SELF_DEVELOPMENT_RUNBOOK.md)이 적고 있습니다 | P4, P6 |
| 기존 지식과 새 경험의 결합 | 대체(supersede), version을 매긴 게시, 사용자의 정정이 앞서는 것, stale이 된 파생 지식의 재생성([KNOWLEDGE](docs/specifications/KNOWLEDGE.md), POL-014) | P4, P6 |
| 새 관계의 발견과 지식의 재구성 | 수집 단계는 후보 사실과 entity를 추출합니다. ontology의 종류가 정해진 edge는 출처 참조를 가지며 `CAUSED_BY`에는 근거가 필요합니다. 수동 수정에는 version이 남습니다([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)) | P4 |
| 개인화, 그리고 축적된 지식을 쓰는 선제적 지원 | 선호 기억과 사용자 학습([KNOWLEDGE](docs/specifications/KNOWLEDGE.md), POL-013). 능동 실행 scheduler는 명세되어 있지만, 저장된 지식과 잇는 명세는 없습니다([EVOLUTION](docs/specifications/EVOLUTION.md)) | P4, P6 |
| 개인 지식을 조직과 공유할 때 검증을 조건으로 두는 것 | export와 import에 review가 들어 있습니다([TENANT](docs/specifications/TENANT.md)). 검증은 조건으로 적혀 있지 않고, 조직은 대상 범위로 적혀 있지 않습니다 | P4, P7 |
| 개발 정책의 개선 | 진화의 범위 밖입니다. 정책 gate는 스스로 고치지 않고, 정책은 ADR과 소유자의 승인으로 바뀝니다([EVOLUTION](docs/specifications/EVOLUTION.md), [AGENTS.md](AGENTS.md)). 제안까지를 뜻하는지는 열려 있습니다 | P6 |
| 개선을 평가한 결과를 경험으로 남기는 닫힌 순환 | 부분적인 기반: entity 종류 Evaluation과 Skill, edge `LEARNED_FROM`과 `VERIFIED_BY`([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)), 진화 version마다 붙는 평가 참조([EVOLUTION](docs/specifications/EVOLUTION.md)), 자체 개발 runbook의 개발 기록. 그 순환을 적은 문서는 없습니다 | P6 |

흐름과 범위는 같은 구분으로 [DIAGRAMS.md 10절](docs/architecture/DIAGRAMS.md#10-knowledge-and-experience-flow-planned)과 [11절](docs/architecture/DIAGRAMS.md#11-personal-and-collective-intelligence-planned)에 그려져 있습니다. AI는 지식을 제안할 수 있지만 근거 없는 자기 주장을 스스로 검증할 수 없고, 신뢰되지 않는 내용은 도구를 실행하지 못합니다([KNOWLEDGE](docs/specifications/KNOWLEDGE.md)).

## 시스템 아키텍처

실선 상자는 `main`에 있는 것입니다. 점선 상자는 계획이며 제품 code가 없습니다.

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

P1의 시스템은 Control Plane binary 하나, Worker binary 하나, PostgreSQL, Git입니다. 목표 설계는 P3에 workflow engine과 event bus를, P4에 파생 지식 저장소를 더하며, 이미 module을 나누고 있는 interface 뒤에 둡니다. 목표 아키텍처와 실행 흐름은 [ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md)에, 그 밖의 다이어그램은, 계획된 지식과 경험의 흐름과 개인·팀·조직 범위를 포함해, [DIAGRAMS.md](docs/architecture/DIAGRAMS.md)에 있습니다. 평가(P3)와 진화, 능동 실행 scheduler(P6)는 Control Plane의 계획된 부분입니다.

## 분산 Control Plane과 Worker 아키텍처

연결은 항상 Worker가 밖으로 엽니다. Control Plane은 Worker로 연결을 열지 않으며 Worker에는 inbound port가 필요 없습니다. Worker는 사용자 자신의 계정으로 실행됩니다.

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

- private key는 Worker 밖으로 나가지 않습니다. OS keychain에 보관하고, 그것이 안 되면 소유자만 읽을 수 있는 파일에 두며 이때 Worker는 보호 수준을 "약함"으로 보고합니다.
- gateway는 발급 기록이 있는 인증서만 받습니다. 인증서는 stream 위에서 갱신되고, gateway 자신의 인증서를 바꾸는 절차는 [WORKER_RENEWAL.md](docs/runbooks/WORKER_RENEWAL.md)에 있습니다.
- 전송은 TLS 1.3 위의 gRPC입니다. 같은 listener의 인증된 WebSocket(WSS) fallback은 구현되어 있으나 기본으로 꺼져 있습니다. Control Plane을 `--gateway-wss`로 시작해야 받으며, Compose 구성은 이 option을 주지 않습니다. 제어 update는 저장되었다가 재접속 뒤에 replay됩니다.
- 상세: [Worker 명세](docs/specifications/WORKER.md), [ADR-011](docs/adr/ADR-011.md), [ADR-013](docs/adr/ADR-013.md), [ADR-031](docs/adr/ADR-031.md), [ADR-033](docs/adr/ADR-033.md).

## Multi-Agent Orchestration

상태: **계획 (P3)**. orchestration code는 없습니다. Worker protocol에 초안 message `Assignment`, `Cancel`, `Result`가 있을 뿐이고 gateway는 작업을 배정하지 않습니다.

[orchestration 명세](docs/specifications/ORCHESTRATION.md)가 의도한 설계를 적고 있습니다. task는 DAG로 계획되고 결정적인 validator가 이를 검사합니다. 후보(runtime, model, effort, Worker)는 점수를 매기기 전에 정책으로 먼저 걸러집니다. 선택은 decision record로 남고, 예산은 transaction으로 예약되며, 실행은 epoch가 있는 lease 아래에서 이루어지고 독립 평가로 끝납니다. workflow engine과 event bus로는 Temporal과 NATS JetStream을 계획하고 있습니다. task lifecycle은 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#5-agent-orchestration-and-task-lifecycle-planned)에 있습니다.

## AI Provider와 Runtime Adapter

상태: **계획 (P2)**. adapter code는 없으며, 제품이 AI provider를 호출한 적도 없습니다.

[runtime 명세](docs/specifications/RUNTIME.md)의 계약에는 필수 operation이 다섯 개 있습니다(`Probe`, `Validate`, `Start`, `Cancel`, `Status`). 모든 capability는 provider, OS, CPU architecture, CLI version의 조합마다 지원 상태 다섯 가운데 하나를 갖습니다: `SUPPORTED`, `APPROVAL_REQUIRED`, `DISABLED_BY_POLICY`, `UNSUPPORTED`, `UNVERIFIED`. 실행되는 것은 첫째, 그리고 승인 기록이 있는 둘째뿐입니다. 사용량과 비용의 값에는 `ACTUAL`, `ESTIMATED`, `UNKNOWN`, `UNSUPPORTED` 가운데 하나를 함께 적습니다.

계획한 provider는 Claude Code, Codex CLI, 그리고 세 번째로 Google Antigravity CLI입니다([ADR-005](docs/adr/ADR-005.md)). provider adapter는 OS Adapter를 통해서만 운영체제에 닿습니다([ADR-040](docs/adr/ADR-040.md)). 자격 증명은 장비에 있는 공급자의 client 안에 남고, Control Plane은 상태와 참조만 갖습니다. [CLI capability matrix](docs/CLI_CAPABILITY_MATRIX.md)는 2026-12-19에 공급자 문서와 local `--help` 출력만으로, 로그인 없이 작성한 시점 기록이며 P2에서 다시 probe합니다.

## 설정과 Skills 동기화

상태: 파일 동기화는 **진행 중**, 종류를 아는 registry는 **계획 (P2)**.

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

의도한 규칙은 파일이 이전 revision이 놓은 내용 그대로일 때에만 Worker가 그 파일을 바꾸거나 지운다는 것입니다. 이 commit에서는 그 규칙이 모든 경우에 지켜지지는 않습니다. [P1 gate 보고서](context/gates/P1_GATE.md)는 task P1-003J가 고치고 있는 동작 세 가지를 기록합니다. 2초 넘게 쉬었다가 이어 쓴 내용은 파일이 완성되기 전에 게시될 수 있고, 게시를 보내는 사이에 되돌린 파일은 게시한 내용으로 덮어써질 수 있으며, Worker가 revision을 놓는 바로 그 순간의 저장은 그 장비에서 잃을 수 있습니다.

- 지금 동기화되는 것은 `--sync-dir`로 Worker에 준 directory입니다. `personal`은 소유자의 scope로 자동 게시되고, `shared`는 조직의 scope로 받기만 합니다(owner와 admin이 API로 게시합니다). AI CLI의 실제 설정 directory는 건드리지 않습니다.
- revision은 manifest가 있는 Git commit이고 Control Plane이 Ed25519로 서명합니다. 업로드는 다음의 경우에 거부됩니다. 경로가 알려진 자격 증명 파일 이름, key 파일의 접두어와 확장자, 세션 directory와 파일의 목록에 해당할 때, 파일이 실행 파일일 때, 내용에 인식되는 형식의 장비 home directory 경로가 들어 있을 때, gitleaks의 기본 규칙이 비밀 값을 찾았을 때입니다. 이 검사는 아는 것만 잡습니다. 규칙에 없는 형식의 token, 짧은 비밀번호, 다른 형식의 장비 경로는 통과하며, 게시된 revision은 지울 수 없습니다([ADR-014](docs/adr/ADR-014.md)). 비밀 값은 동기화 directory에 두지 마십시오.
- rollback은 이전 revision의 내용을 새 revision으로 게시합니다. 이력을 고쳐 쓰지 않습니다.
- 어느 파일이 Skill, prompt, 규칙, MCP server, plugin, hook인지를 알고 provider별 형식으로 변환하는 registry는 P2의 계획입니다(task P2-015). hook과 그 밖의 실행 파일은 목록으로 보여 주는 데까지가 계획이고, 배포는 별도 승인이 있을 때까지 꺼 둡니다.
- 상세: [동기화 명세](docs/specifications/SYNC.md), [ADR-014](docs/adr/ADR-014.md)–[ADR-017](docs/adr/ADR-017.md), [ADR-034](docs/adr/ADR-034.md).

## 신원, 보안, Governance

구현됨:

- argon2id passphrase verifier를 쓰는 local 로그인과 `HttpOnly`, `SameSite` 세션 cookie. 다른 origin에서 온 상태 변경 요청은 거부합니다. bearer token은 없습니다([ADR-010](docs/adr/ADR-010.md)).
- tenant와 actor는 세션에서만 정해집니다. PostgreSQL row-level security와 분리된 database role이 tenant 경계를 지킵니다([ADR-006](docs/adr/ADR-006.md)). 역할 판단은 Go code의 고정된 표이며 기본은 거부입니다([ADR-012](docs/adr/ADR-012.md)).
- Worker의 신원은 내부 CA가 발급한 mTLS client 인증서입니다. 발급한 인증서를 모두 기록하고 폐기할 수 있습니다([ADR-011](docs/adr/ADR-011.md)).
- tenant별 hash chain 감사 기록과 Control Plane의 `audit verify`, `audit export` 명령([ADR-024](docs/adr/ADR-024.md)).
- 공급망 검사(`make supply-chain`: SBOM, 취약점과 라이선스 보고서)와, 전체 commit id로 고정한 CI action([ADR-032](docs/adr/ADR-032.md)).

계획: OIDC와 기업 SSO, 정책 engine(OPA), 위험 기반 승인, sandbox와 egress 허용 목록([보안 명세](docs/specifications/SECURITY.md)). [위협 모델](docs/security/THREAT_MODEL.md)은 어떤 통제가 구현되었고 어떤 통제가 명세뿐인지를 기록합니다. 인증과 권한의 흐름은 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#7-authentication-and-authorization)에 있습니다.

프로젝트 자체의 governance도 설계의 일부입니다. 정책은 [`policies/POLICY_REGISTRY.yaml`](policies/POLICY_REGISTRY.yaml), 결정은 [ADR](docs/adr/), Phase gate는 [`context/gates/`](context/gates/), backlog registry는 [`context/BACKLOG.yaml`](context/BACKLOG.yaml)에 있습니다.

## 관측과 Agent 모니터링

구현됨: tenant별 append-only event 저장소와 console이 따라 읽는 SSE stream([ADR-019](docs/adr/ADR-019.md)), 구조화된 JSON log, 서버가 만드는 OpenTelemetry span(내보내는 곳은 local log뿐입니다). console은 Worker와 그 연결·인증서 상태, 각 Worker가 적용한 설정 revision을 보여 줍니다.

계획 (P2–P3): metric, tenant부터 trace까지 식별자가 이어지는 provider·세션·run telemetry, 위의 값 구분을 붙인 사용량과 비용, 세션 상태와 정체 감지, provider·세션·multi-agent 관제 화면([관측 명세](docs/specifications/OBSERVABILITY.md), [차이 분석](docs/architecture/COMMAND_CENTER_GAP.md)). OTLP exporter, collector, dashboard는 소유자의 별도 승인이 필요합니다. 자격 증명, API key, OAuth token은 어떤 경우에도 수집하지 않습니다.

## 지원 플랫폼

지원 목표인 플랫폼이라도 검증되기 전에는 지원 플랫폼이 아닙니다. 검증 상태의 정의는 [ADR-040](docs/adr/ADR-040.md)에 있고, 증거와 한계를 함께 적은 기준 표는 [차이 분석](docs/architecture/COMMAND_CENTER_GAP.md) 4절입니다. 아래는 그 표의 기준 시점(2026-12-24)의 Go binary에 대한 요약입니다.

| 플랫폼 | Worker | Control Plane |
|---|---|---|
| macOS arm64 | `PHYSICAL_DEVICE_VERIFIED` | `PHYSICAL_DEVICE_VERIFIED` |
| Linux amd64 | `CI_VERIFIED` | `CI_VERIFIED` |
| Linux arm64 | `BUILD_VERIFIED` | `VM_VERIFIED` (Apple Silicon의 Linux VM 안 Compose) |
| macOS amd64 | `BUILD_VERIFIED` | `BUILD_VERIFIED` |
| Windows amd64·arm64 native | `BUILD_VERIFIED`, Windows용 구현 없음 | `BUILD_VERIFIED`, Windows용 구현 없음 |
| Windows WSL2 | `NOT_VERIFIED` | `NOT_VERIFIED` |

`BUILD_VERIFIED`는 그 대상으로 compile되고 `go vet`을 통과한다는 뜻이며 실행한 것은 없습니다. macOS arm64의 실행은 OS keychain 보관과 장비 사이의 LAN 직접 연결을 다루지 않았습니다. console을 실제로 써 본 것은 macOS arm64와 Linux amd64의 headless Chromium뿐입니다. Podman, Synology NAS, mobile browser는 `NOT_VERIFIED`입니다. Windows native 지원은 P2의 계획입니다.

macOS, Linux, Windows에 걸친 분산 구성은 [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#3-distributed-execution-across-macos-linux-and-windows)에 있습니다.

## 기술 스택

사용 중인 것. 도구의 version은 [`mise.toml`](mise.toml)에, Go module은 [`go.mod`](go.mod)에, web 의존성은 [`web/package.json`](web/package.json)에, PostgreSQL image는 [`deploy/compose/compose.yaml`](deploy/compose/compose.yaml)에 고정되어 있습니다. Git은 최소 version만 정해져 있고, host의 Docker와 Compose는 고정하지 않습니다([ADR-004](docs/adr/ADR-004.md), [ADR-009](docs/adr/ADR-009.md)).

| 계층 | 기술 |
|---|---|
| Control Plane과 Worker | Go 1.27, chi, pgx, goose, cobra, gRPC와 Protocol Buffers, WebSocket, OpenTelemetry SDK |
| Database | PostgreSQL 18 |
| 설정 저장소 | Git(2.38 이상), gitleaks |
| Web console | Next.js 16, React 19, TypeScript, Tailwind CSS, TanStack Query |
| 계약 | OpenAPI, Protocol Buffers(buf), event용 JSON Schema, vacuum |
| Test | Go test, Vitest, Playwright |
| 도구와 CI | mise, pnpm, Docker Compose, syft, osv-scanner, GitHub-hosted runner의 GitHub Actions |

계획이며 저장소에 없는 것: Temporal, NATS JetStream, OPA(P3), Qdrant와 Neo4j(P4).

## 저장소 구조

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

## 시작하기

아래 절차는 local 개발 배포를 띄웁니다. macOS arm64의 Docker Desktop과 CI의 Linux amd64에서 실행해 보았습니다. 운영 배포가 아니며, 두 장비에서 하는 검증을 대신하지 않습니다.

무엇이든 실행하기 전에 [COMPOSE.md](docs/runbooks/COMPOSE.md)를 읽으십시오. 절차의 원본은 그 문서이고 아래는 요약입니다. 준비물은 그 runbook이 적은 것이며, 다른 출처가 있는 항목은 그 항목에 적었습니다:

- 관리자가 아닌 계정.
- 장비와 같은 architecture의 local Docker Engine 28 이상과 Compose 2.26 이상. Engine 28 전에는 `127.0.0.1`에 내놓은 port가 같은 network segment의 다른 장비에서 닿을 수 있습니다. 원격 Docker는 쓰지 않습니다.
- Python 3.9 이상, OpenSSL, mise. Git은 그 runbook의 목록에 없습니다. Worker는 `git`을 `PATH`에서 찾아 실행하고, 두 장비 절차([P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md))는 거기에 Git 2.38 이상을 요구합니다.
- 개발용 사용자의 home directory와 Docker 디스크에는 암호화된 저장소.

```sh
mise install                  # toolchain pinned in mise.toml
mise exec -- make dev-up      # build, prepare private files, start PostgreSQL and the Control Plane
mise exec -- make dev-code    # print the one-time setup code for /setup
```

1. `dev-up`이 출력한 HTTPS 주소를 열고, [COMPOSE.md](docs/runbooks/COMPOSE.md)의 설명대로 생성된 인증서를 신뢰한 뒤 `/setup`에서 설정 code를 입력합니다.
2. Worker 화면에서 등록 code를 발급합니다. host에서 Worker를 등록하고 실행합니다.

   ```sh
   bin/worker enroll --server <host:gateway-port> --server-fingerprint <fingerprint>
   bin/worker run --sync-dir <directory>
   ```

   `--server`에는 web port가 아니라 Worker gateway의 주소(기본 port 8443)를 주고, fingerprint는 Worker 화면에 표시된 것을 씁니다. 등록 code는 flag가 아니라 표준 입력이나 `AEOS_ENROLLMENT_CODE`에서 읽습니다. `--sync-dir`에는 전용 directory를 씁니다.
3. `mise exec -- make dev-down`으로 배포를 내립니다. database volume과 개발 directory는 남습니다.

port, directory, 인증서 갱신, 복구는 [COMPOSE.md](docs/runbooks/COMPOSE.md)와 [RECOVERY.md](docs/runbooks/RECOVERY.md)에, 두 장비 절차는 [P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md)에 있습니다.

설계를 읽으려면 [헌법](docs/PROJECT_CONSTITUTION.md), [PRD](docs/PRD.md), [아키텍처](docs/architecture/ARCHITECTURE.md), [공식 자료 검증 기록](docs/SOURCE_VALIDATION.md)부터 보십시오.

## 개발 Workflow

고정된 toolchain을 쓰도록 mise를 거쳐 실행합니다.

| 명령 | 하는 일 |
|---|---|
| `mise exec -- make check` | console의 lint·test·build, Go의 format·vet·test·build, 기록 검사, Compose 허용 목록 검사, 계약 검사 |
| `mise exec -- make test-integration` | 일회용 PostgreSQL container에 대한 통합 test(Docker 필요) |
| `mise exec -- make test-e2e` | 실제 binary에 대한 browser test(Docker와 Playwright의 Chromium 필요) |
| `mise exec -- make test-compose` | 임시 Compose 배포를 띄우고 검사 |
| `mise exec -- make contract-breaking` | 기준 ref에 대한 Worker protocol과 구현된 REST operation의 호환성 |
| `mise exec -- make docs-check` | 정책, 추적표, 수용 시험, CI workflow 규칙의 정합성과 pull request 감사 도구의 test. 기록을 검사할 뿐 제품 test를 실행하지 않습니다 |
| `mise exec -- make supply-chain` | SBOM, 취약점과 라이선스 보고서 |

개발은 [AGENTS.md](AGENTS.md)에 따라 AI coding agent가 수행하고, 정책 변경과 high-risk 변경은 소유자가 승인합니다. 공급자의 CLI에는 사용자가 공식 client로 직접 로그인합니다. agent는 그렇게 로그인된 환경에서 작업하며 자격 증명을 다루지 않습니다. agent는 [`prompts/MASTER_PROMPT.md`](prompts/MASTER_PROMPT.md)와 [`prompts/phases/`](prompts/phases/)의 현재 Phase prompt에서 시작합니다. task마다 id, 전용 worktree와 branch(`agent/<task-id>-<attempt>`), pull request가 있습니다. 현재 Phase의 task는 [`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml)에 있고, 상태 이력 [`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md)는 merge 뒤에 갱신합니다.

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

변경을 작성한 agent는 그 변경을 리뷰하거나 승인하지 않습니다. reviewer 둘이 서로 독립적으로, 할 수 있으면 같은 commit에서 변경을 봅니다. 첫째는 리뷰하는 범위를 구현하지 않은 provider의 model입니다. Claude Code가 구현했으면 Codex CLI이고, Codex가 구현했으면 새 문맥의 Claude Code reviewer입니다. 둘째는 작성자의 문맥과 결론을 받지 않은 새 문맥의 reviewer입니다. 한 회차의 수정은 두 보고서가 모두 온 뒤에만 시작하며 예외가 없습니다. 회차 중에 나온 CI 실패도 같은 묶음에서 고칩니다. 리뷰가 시작되기 전에 나온 CI 실패는 바로 고칠 수 있습니다. 고친 commit은 CI를 새로 돌리고, 각 reviewer가 바뀐 범위를 다시 보며, 결함은 그것을 낸 reviewer가 닫습니다.

pull request는 [AGENTS.md](AGENTS.md)의 조건이 모두 충족될 때에만 소유자에게 묻지 않고 merge합니다. 조건은 수용 기준 충족, 단위·통합·회귀 test 통과, 최신 commit의 CI 통과, 두 리뷰의 통과, 보안과 아키텍처 정책 준수, base가 지금의 `main`이고 conflict가 없음, 변경 이력이 있고 rollback할 수 있음, 대상 branch의 보호 규칙과 필수 승인 충족입니다. 하나라도 아니면 merge하지 않고 보고합니다. high-risk 변경은 조건이 모두 충족되어도 소유자의 명시 승인을 기다립니다.

상세는 [ADR-018](docs/adr/ADR-018.md), [ADR-027](docs/adr/ADR-027.md), [ADR-035](docs/adr/ADR-035.md)에 있고, CI는 [ADR-032](docs/adr/ADR-032.md)와 [CI_RUNNERS.md](docs/runbooks/CI_RUNNERS.md)가 설명합니다. P3까지는 Claude Code 중심으로 개발합니다. P4부터는 AEOS 자신의 orchestrator와 둘 이상의 provider로 개발할 계획이며, 이는 [Development Transition Gate](docs/DEVELOPMENT_TRANSITION.md)에 달려 있습니다. 그 gate의 조건 열 개는 아직 실행되지 않았습니다.

## 현재 구현 상태

2026-12-26 기준:

| Phase | 상태 |
|---|---|
| P0 Architecture & Foundation | 완료. 소유자가 2026-12-19에 gate를 승인했습니다([보고서](context/gates/P0_GATE.md)). |
| P1 Core & Synchronization | 진행 중. gate를 통과하지 않았고 P2는 시작하지 않았습니다. |
| P2–P7 | 계획. |

- 2026-12-24의 [P1 gate 보고서](context/gates/P1_GATE.md)는 exit criteria 열아홉 가운데 열여섯을 충족으로 평가합니다. 이는 작성 쪽의 평가이며 gate는 다시 판정합니다.
- gate 전에 남은 것: task P1-003J의 동기화 데이터 안전성 수정([pull request #50](https://github.com/heracles-jo/ai-engineering-os/pull/50), 리뷰 중), merge된 code로 두 장비의 동기화와 자원 사용을 다시 측정하는 것, 그리고 다시 평가한 gate 보고서를 지금의 `main`에 대어 보는 독립 리뷰 둘([ADR-038](docs/adr/ADR-038.md)).
- 정책 30개의 수용 시험([`evals/CASES.json`](evals/CASES.json)): `PASSED` 1, `PARTIAL` 11, `NOT_RUN` 18. `NOT_RUN` 가운데 열일곱은 P2 이후에 처음 도입되는 것입니다.
- [backlog](context/BACKLOG.yaml)의 BL-296을 해결하고 검증할 때까지 설정 동기화는 개발과 검증에만 쓰며, 운영 환경, 민감한 설정, 실사용자의 데이터에는 쓰지 않습니다(2026-12-28의 [소유자 결정](context/audits/2026-12-28_OWNER_DECISION_32.md)): Worker가 보류한 파일이 잠깐 없어졌다가 돌아오면 묻지 않고 다른 장비에 게시될 수 있고, 그 내용은 revision 이력에 남습니다.
- 연결된 AI provider는 없으며, 운영 환경에 배포한 것도 없습니다.

현재 기록: [`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md)(이력), [`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml)(task), [`context/HANDOFF.md`](context/HANDOFF.md)(인계), [`context/BACKLOG.yaml`](context/BACKLOG.yaml)(알려진 한계와 미룬 작업).

## 개발 로드맵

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

| Phase | 범위 | 상태 |
|---|---|---|
| P0 Architecture & Foundation | 정책, 계약, version 고정, Go와 web의 골격, CI, tenant schema | 완료 |
| P1 Core & Synchronization | Worker 등록, mTLS, heartbeat, 충돌 처리와 rollback이 있는 Git 기반 설정 동기화, console, 감사, backup | 진행 중 |
| P2 Multi-AI Runtime | provider registry, 공식 CLI와 SDK의 adapter, capability probe, 세션과 단일 run, OS Adapter와 Windows native Worker, 최소 telemetry | 계획 |
| P3 Adaptive Orchestration | workflow engine과 event bus, DAG, model·effort·Worker routing, budget ledger, worktree, 평가, checkpoint | 계획 |
| P4 Memory & Knowledge | 출처를 추적하는 source 수집, 검색, 지식 projection | 계획 |
| P5 Autonomous SDLC & Self-Development | pull request와 branch 보호 연동, CI 배포, 독립 보안 gate | 계획 |
| P6 Collective Evolution & Proactive | 후보 version의 평가, 목표 scheduling, 비용 최적화 | 계획 |
| P7 Enterprise Platform | SSO, 조직, 격리, 고가용성, 플랫폼 인증 | 계획 |

비전 영역으로 보면 이렇습니다. P1과 P2는 분산 기반(Control Plane, Worker, provider runtime)을 만듭니다. P3는 multi-agent orchestration과 적응형 routing, 평가를 더합니다. P4는 개인과 팀의 기억을 갖춘 지식 시스템을 더하고, 자체 Orchestrator를 통한 이 저장소의 통제된 개발이 여기서 시작합니다. P5는 자율 소프트웨어 개발과, 플랫폼 자신의 변경에 대한 canary와 production 승격을 더합니다. P6는 집단 진화와 능동 실행을 더하며, 능동 실행은 기본이 꺼짐입니다. P7은 조직을 더합니다. P2부터 P7까지는 시작하지 않았습니다. 명세를 기다리는 방향으로 적은 것은 이 일정에 들어 있지 않습니다.

범위, gate, 계획용 추정은 [ROADMAP.md](docs/ROADMAP.md)에, task는 [TASK_CATALOG.md](docs/TASK_CATALOG.md)에 있습니다. 다음 Phase에는 앞 gate의 조건이 모두 채워졌을 때만 들어갑니다([ADR-038](docs/adr/ADR-038.md)). P7 뒤의 release에는 소유자의 승인이 필요합니다.

## Reference

이 프로젝트의 공식 Reference는 open source 프로젝트 다섯입니다. 각각을 고정한 commit에서 읽기만 했고 설치, build, 실행은 하지 않았습니다. 분석과 생각마다의 판정은 [REFERENCE_ANALYSIS.md](docs/architecture/REFERENCE_ANALYSIS.md)와 [차이 분석](docs/architecture/COMMAND_CENTER_GAP.md) 5절·6절에, Reference를 쓰는 규칙은 [ADR-039](docs/adr/ADR-039.md)에 있습니다.

**직접적인 기술 채택: 없음.** 어느 Reference의 code, protocol 정의, schema, 화면 문구, asset도 이 저장소에 없고, 의존성도 아닙니다. 다섯 모두 설계상 참고이며, 그 생각을 AEOS의 결정과 대조했습니다. P2부터는 관련 Reference가 있는 task가 ADR-039의 절차를 따릅니다. 기록된 분석이 같은 기능을 같은 commit에서 다뤘으면 그 분석을 재사용하고, version이나 기능이나 기록된 근거가 요구하는 곳에서만 Reference의 source를 읽으며, 설계는 독립적으로 합니다. P2는 시작하지 않았으므로 그 절차를 따른 구현은 아직 없습니다.

| Reference | 참고한 영역 | 기록이 보여 주는 것 |
|---|---|---|
| [Overseer](https://github.com/ErzenXz/overseer) | 장비와 provider inventory, capability와 로그인 상태의 보고, Worker 업데이트와 rollback | 설계상 참고. AEOS의 결정과 같은 방향인 생각으로는 모르는 상태를 모름으로 보고하는 것, 읽지 못한 지표를 0으로 보이지 않는 것이 있습니다. 문서화되지 않은 통로로 CLI를 조종하는 것과 계정 식별자를 hub로 보내는 것은 따르지 않습니다. |
| [Trizano](https://github.com/1molchuan/Trizano) | adapter의 구조(필수와 선택 capability), probe의 깊이, Windows를 포함한 OS별 process tree 처리, 장비 사이의 인계 | 설계상 참고이며 생각만입니다. 이 프로젝트는 AGPL-3.0이고 아무것도 복사하지 않습니다. CLI 자신의 파일을 읽어 세션을 찾는 것은 따르지 않습니다. |
| [Paseo](https://github.com/getpaseo/paseo) | adapter 계약, 불투명한 resume handle, 완전하지 않은 model 목록의 표시, 부드러운 중단과 강제 중단 | 설계상 참고. CLI의 credential 보관소를 읽는 것과 control plane 없이 장비를 조종하는 것은 따르지 않습니다. |
| [Agent Dashboard](https://github.com/dustinblack/agent-dashboard) | Telemetry: provider별 telemetry capability, 보고된 비용과 추정 비용의 구분 | 설계상 참고. CLI가 내보내는 telemetry를 받는 것은 소유자의 별도 승인에 달려 있습니다. terminal 문자로 상태를 추정하는 것은 따르지 않습니다. |
| [Claude-Code-Agent-Monitor](https://github.com/hoangsonww/Claude-Code-Agent-Monitor) | Agent와 세션 모니터링: 대기 이유, 정체 판정, 사용량 집계, 모니터링 화면 | 분석이 기록되어 있습니다. 대부분의 생각은 아직 대응하는 AEOS의 결정이 없거나 일부만 대응합니다. CLI의 transcript, 세션 파일, 상태 database, process 목록을 읽는 것은 따르지 않습니다. |

## 기여

이 프로젝트는 소유자가 AI coding agent와 함께 개발합니다. 외부 기여 절차는 정해지지 않았습니다.

변경은 [AGENTS.md](AGENTS.md)와 위 workflow를 따릅니다. pull request 하나에 범위가 정해진 task 하나, 결과는 그것을 낸 명령과 함께 기록, 현재 Phase 밖의 기능을 완료로 표시하지 않음. 문서는 그 변경을 담은 pull request에서 code와 함께 최신으로 유지하고, 번역된 README는 영어 README를 따릅니다.

## 라이선스

이 저장소의 라이선스는 정해지지 않았습니다. 저장소에 `LICENSE` 파일이 없으며, 이 README가 라이선스를 부여하지도 않습니다.
