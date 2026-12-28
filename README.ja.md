# AI Engineering OS (AEOS)

[English](README.md) | [한국어](README.ko.md) | **日本語** | [简体中文](README.zh-CN.md)

[![ci](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/heracles-jo/ai-engineering-os/actions/workflows/ci.yml)

AI Engineering OS（AEOS、仮称）は、複数のマシンで商用 AI coding CLI を使って行うソフトウェア開発のための self-hosted システムです。長期の目標は、自ら発展する AI engineering OS（Self-Evolving AI Engineering OS）です。使うほど個人と組織の知識、経験、判断力、ソフトウェア開発の能力が伸び、すべての自己改善が権限、検証、監査の統制下にあるシステムを指します。プロジェクトは開発の初期で、8 段階（P0–P7）のうち P1 にあり、現在あるのはその目標の基盤です。Go で書かれた Control Plane が ID、tenant、署名付きの設定 revision、event、監査ログを管理し、各マシンの native Worker が mTLS で Control Plane に接続して、Control Plane が公開した内容を適用します。マシンの登録、Worker の接続、設定の同期、最初の console 画面は `main` にあります。AI provider adapter、multi-agent orchestration、agent の監視、Windows 対応、知識システム、自己改善は実装されていません。大半には仕様があり、長期の方向の一部にはまだ仕様がありません（ビジョンの節を参照）。

この文書は英語版 [README.md](README.md) の翻訳です。基準は英語版で、内容が異なる場合は英語版が正しいものです。図の label と code block は英語のままです。このリポジトリの設計文書、ADR、状態の記録は韓国語で書かれています。

## プロジェクト概要

AEOS は、multi-agent orchestrator、分散したマシンの管理ツール、開発自動化プラットフォームのいずれか一つとしてだけ定義されるものではありません。それらは AEOS の一部です。出発点は [PRD](docs/PRD.md) に書かれた二つの問題です。Skill、prompt、ルール、MCP の設定をマシン間で手作業でそろえなければならないこと、そして AI ツールごとにセッションと蓄積した経験がばらばらになることです。PRD の目標は、複数のマシンと provider にまたがる AI 支援開発を一つの console から運用し、プロジェクトと個人の知識を蓄積することで、個人利用から始めて組織へ広げます。その先の長期の方向はビジョンの節にあります。

このリポジトリは二つの binary を作ります。プログラム自身が名乗る名前は `aeos-controlplane` と `aeos-worker` で、`make build` が作るファイルは `bin/controlplane` と `bin/worker` です。

- `aeos-controlplane`: REST API、event stream、Worker gateway、設定ストア、組み込みの web console。
- `aeos-worker`: マシンを登録し、Control Plane との stream を維持し、所有者の設定に従います。AI task はまだ実行しません。

製品要件は所有者が決めた 30 の方針（[プロジェクト憲章](docs/PROJECT_CONSTITUTION.md)）で、それぞれが [`docs/TRACEABILITY.csv`](docs/TRACEABILITY.csv) で仕様と受け入れテストに対応付けられています。対象外は、local LLM とモデルの学習、既存 AI サービスの UI の複製、ログインや課金の中継、サブスクリプションアカウントの無人利用などです。

## ビジョン

所有者が示した目標は、以下の七つの領域を持つ Self-Evolving AI Engineering OS です。領域の名前は所有者によるもので、設計はこれらを[プロジェクト憲法](docs/PROJECT_CONSTITUTION.md)の政策名で持っています。表は二つを分けて示します。設計文書が仕様として定めているものとその部分の状態、そして所有者が示した方向にだけあり、まだどの仕様にもないものです。P0–P1 の基盤を除き、ここにあるものに製品 code はありません。

| 領域 | 設計に仕様があるもの | 設計の根拠 | 仕様がある部分の状態 | 仕様を待つもの |
|---|---|---|---|---|
| Distributed Multi-Agent Orchestration | 複数のマシンと provider の agent を、一つの Control Plane を通して計画し、割り当て、制御します | POL-009, POL-010, [ORCHESTRATION](docs/specifications/ORCHESTRATION.md) | 基盤は進行中 (P1)、provider runtime は計画 (P2)、orchestration は計画 (P3) | 見つかっていません |
| Autonomous Software Engineering | 要求から設計、実装、検証、pull request、デプロイを経て学習まで続き、リスクに応じて承認を受けます | POL-021, [SDLC](docs/specifications/SDLC.md) | 計画 (P5) | 見つかっていません |
| Adaptive Intelligence | 作業、予算、品質、時間、可用性で決め、結果から学ぶ routing、リスクと予算に応じた自律性、多層の評価 | POL-006, POL-011, POL-016, [EVALUATION](docs/specifications/EVALUATION.md) | 計画 (P3)。評価を経た route の昇格は P6 | 一つの領域としての定義、および判断力の成長を要求として書いた文 |
| Self-Evolving Knowledge System | 出所とともに収集し、検証し、version を付け、元が変われば stale と表示するか作り直す知識 | POL-014, [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 計画 (P4) | 知識の再構成、既存の知識と新しい経験の結合 |
| Personal Intelligence | 一人の作業記憶、学習、好み。既定では個人 tenant にあります | POL-001, POL-013, [TENANT](docs/specifications/TENANT.md), [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 計画 (P4) | パーソナライズ |
| Collective Intelligence | 政策が名前を挙げるチームの記憶、承認を経た個人の記憶と企業の記憶の間の共有、そして Skill・戦略・チーム編成を評価して改善すること | POL-013, POL-015, POL-026 | 計画。チームの記憶は P4、集団的な進化は P6。共有には、ロードマップにも task 一覧にも Phase が割り当てられていません | 知識の仕様におけるチームの範囲、組織の記憶 |
| Governed Continuous Self-Improvement | 改善は、評価と承認を経て元に戻せる version 候補です。プラットフォーム自身のリポジトリは隔離して開発し、外部 CI、承認、署名、rollback を経ます | POL-027, POL-015, [EVOLUTION](docs/specifications/EVOLUTION.md) | 計画。このリポジトリ自身の開発は P4 から、canary と production への昇格は P5、Skill・prompt・routing の進化は P6 | 開発政策の改善（設計は政策の変更を ADR と所有者の承認に置いています） |

示された方向が仕様を超える箇所は、その差を[指示の記録](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)に書き、後の Phase で検討します。最後の列はその一覧を短くしたものです。予定された作業ではなく、P1 には要件を一つも加えません。

## 背景と動機

- あるマシンで変えた設定は、手でコピーしなくても利用者のほかのマシンに届くべきで、秘密の値とマシン固有のパスは除かれるべきです。
- AI CLI は提供元ごとに認証、自動化の手段、報告内容が異なります。運用者には、マシンと provider ごとに何ができるかを一か所で示し、検証されていないものを成功と見せずに止める仕組みが必要です。
- AI agent に任せる作業にも、通常のエンジニアリングと同じ統制が必要です。ID、権限、承認、監査、レビュー、再現できる検証です。

## 設計思想

- **方針が先。** 30 の方針が最上位の要件です。方針の変更には ADR と所有者の承認が必要です。
- **商用 AI のみ、公式の手段のみ。** local モデル（Ollama、Hermes）は対象外です。サブスクリプションのログインは、利用者のマシンにある提供元の公式 client の中だけで行います。AEOS は認証情報を収集・中継・共有せず、quota を回避せず、有料 API へ黙って切り替えません。`claude -p` は既定で無効です。提供元の自動化の許容範囲がはっきりしない場合は、対話的な作業に限るか、別途承認された API 経路を使います。モデル名と推論オプションは仮定せず、runtime ごとに確認します。
- **検証されていないものは止める。** provider、OS、CPU architecture、CLI version について確認されていない capability は、使えないものとして扱います。
- **Control Plane が決め、Worker が実行する。** すべての制御要求は Control Plane の認証、認可、方針、監査を通ります。console 自体は命令の権限を持ちません。
- **Go-first の modular monolith。** Control Plane の binary 一つと Worker の binary 一つから始め、サービスは既存の interface に沿って後で分割します（[ADR-001](docs/adr/ADR-001.md)）。
- **主張より証拠。** 結果は、それを出したコマンドとともに記録します。プラットフォームは証拠が裏付ける最も強い検証状態でのみ記述し、mock test は provider 連携として数えません。
- **段階的な進行。** 各 Phase は、基準を明記した gate で終わります。
- **統制下の自己改善。** 自己改善は無制限の自己修正ではありません。agent の役割、Skill、prompt、記憶の索引、routing の重み、計画の戦略への変更は version の付いた候補であり、sandbox、holdout での評価、承認、canary を経てはじめて有効になり、元に戻せます。政策 gate、quota、監査、release の有効性は自分では変更せず、セキュリティと中核の変更は独立した人が承認し、どの agent も自分の変更を最終承認しません（[EVOLUTION](docs/specifications/EVOLUTION.md)、POL-027）。計画です。自前の Orchestrator によるこのリポジトリの統制された開発は P4 で始まり、canary と production への昇格は P5、Skill・prompt・routing の進化は P6 です。

## 主な機能

この README で使う状態の表記：

| 表記 | 意味 |
|---|---|
| 実装済み (Implemented) | code と自動テストが `main` にあります。 |
| 進行中 (In Progress) | 一部が `main` にあるか、open の pull request にあり、残りの作業が Phase gate を止めています。 |
| 計画 (Planned) | 文書に仕様があり、製品 code はありません。 |
| 実験的 (Experimental) | 現在動きますが開発用途のみで、互換性は約束しません。 |
| 未検証 (Not Yet Verified) | code または build はありますが、その環境で実行して確認していません。 |

| 領域 | あるもの | 状態 |
|---|---|---|
| ID と tenant | 一回限りの設定 code、passphrase によるログイン、cookie セッション、PostgreSQL の row-level security を使う tenant、owner/admin/member の役割 | 実装済み |
| Worker の登録 | 一回限りの登録 code、Worker 上で生成する key pair、内部 CA が発行する短期の client 証明書、更新と失効 | 実装済み |
| Worker の接続 | 専用の gateway listener への外向き mTLS gRPC stream、heartbeat と lease、再接続後の replay、任意の WSS fallback（既定では無効） | 実装済み |
| 設定ストア | Git bundle のアップロード、パス・サイズ・秘密情報の検査、compare-and-swap による公開、scope ごとの署名付き revision、新しい revision として行う rollback | 実装済み |
| 設定の同期 | Worker が revision を取得して検証し、原子的に適用し、local の変更を公開し、3-way merge を行い、競合はそのマシンに残します | 進行中：データ安全性の修正（task P1-003J）がレビュー中です |
| Event と監査 | tenant ごとの event ストアと replay 付きの SSE、hash chain の監査ログとその検証・書き出し | 実装済み |
| Backup と復旧 | 封印した backup セット、別に保管した digest との照合、復旧訓練 | 実装済み |
| Web console | 初期設定、ログイン、概要、Worker、設定同期の画面。静的に export して Control Plane の binary に組み込みます。画面の文言は韓国語のみです | 実装済み（[UI 仕様](docs/specifications/UI.md)の画面は 19 で、残りは計画です） |
| Tracing | サーバー側の OpenTelemetry span を構造化された local log に記録 | 実装済み。metric と exporter は計画 |
| Local 配備 | Control Plane と PostgreSQL の Docker Compose 構成、許可リストで検査 | 実験的 |
| Worker の鍵の OS keychain 保管 | `--key-storage` で選びます。これまでの実行はファイル保管を使いました | 未検証 |
| Skill、prompt、ルール、MCP server、plugin、hook の種類を扱う registry | 仕様のみ | 計画 (P2) |
| AI provider と runtime adapter | 契約の仕様あり | 計画 (P2) |
| セッション、run、agent の監視 | 仕様のみ | 計画 (P2–P3) |
| Multi-agent orchestration | 仕様のみ | 計画 (P3) |
| Windows native Worker | cross compile のみ。Windows 向けの実装はありません | 計画 (P2) |
| 知識と記憶、自律 SDLC、進化、企業向け機能 | 仕様のみ | 計画 (P4–P7) |

## 技術的な差別化

この節の内容はどれも実装されていません。知識システムの設計を、文書ストア、RAG、LLM が書く wiki と比べますが、二つの部分に分けて示します。現在、仕様または政策が定めているもの、そして所有者が示した方向が加えるものの、まだどの仕様にもないものです。

### 設計に仕様があるもの

各行は、横に挙げた文書が定めているものです。Phase は、[ロードマップ](docs/ROADMAP.md)または [task 一覧](docs/TASK_CATALOG.md)が割り当てている場合にだけ書いています。

| 機能 | 仕様のある場所 | 状態 |
|---|---|---|
| 文書だけでなく経験と作業の結果を蓄積します：作業の checkpoint、実行した episode、事実、手順、好み。元になるのはノートと、承認された code diff、ADR、test、review です | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 計画 (P4) |
| 作業記憶、ユーザーの学習、個人とチームの記憶を持ち、出所・検証・削除を追跡します | POL-013 | 計画 (P4) |
| 正確さ、信頼度、鮮度を評価します：公開の前に引用と根拠を検証し、confidence は点数であって事実の判定ではなく、元が変われば派生した知識を stale と表示するか作り直します | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md)、POL-014 | 計画 (P4) |
| 重複と矛盾を見つけます：取り込みの段階で source の重複を除き、矛盾する項目は reviewer が解決するまでリンクしたまま併存させます | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 計画 (P4) |
| 型のある entity と edge で知識を結びます。すべての edge は tenant の範囲、出所への参照、confidence、有効性を持ちます | [KNOWLEDGE](docs/specifications/KNOWLEDGE.md) | 計画 (P4) |
| 個人の記憶と企業の記憶の間の共有は、分類、出所、license、review を伴う明示的な export と import でのみ行います。承認された共有の記録がなければ、graph の edge は範囲を越えません | [TENANT](docs/specifications/TENANT.md)、POL-026 | 計画。ロードマップにも task 一覧にも Phase が割り当てられていません |
| 多層で評価します。agent・model・Skill の version の経時的な結果と知識の正確さが含まれ、候補は固定した同じ dataset と holdout で基準と比較します | [EVALUATION](docs/specifications/EVALUATION.md) | 計画 (P3)。候補 version は P6 |
| agent の役割、Skill、prompt、記憶の索引、routing の重み、計画の戦略を、根拠と評価への参照を持つ不変の version 候補として改善します。政策 gate は自分では変更しません | [EVOLUTION](docs/specifications/EVOLUTION.md)、POL-015 | 計画 (P6) |
| 明示された目標、event、スケジュールから先回りして実行します。予算、重複の防止、停止スイッチがあり、既定では無効です | [EVOLUTION](docs/specifications/EVOLUTION.md)、POL-017、[ROADMAP](docs/ROADMAP.md) | 計画 (P6) |

### 仕様を待つ方向

以下の行は、[指示の記録](context/audits/2026-12-26_OWNER_INSTRUCTION_40.md)にある所有者の三つ目の文章から来ています。まだどの仕様もこれらを定めていないため、状態も、予定された Phase もありません。最後の列は、その項目をいつ検討するかの提案で、その記録から取りました。約束ではなく、ロードマップの一部でもありません。

| 方向 | 現在の設計にあるもの | 検討を提案する Phase |
|---|---|---|
| 知識システムの範囲としてのチーム別・組織別の記憶 | POL-013 がチームの記憶の名前を挙げ、[TENANT](docs/specifications/TENANT.md) に組織とチームの階層があります。[KNOWLEDGE](docs/specifications/KNOWLEDGE.md) は tenant で範囲を決め、チームや組織の範囲はありません | P4, P7 |
| 成功と失敗から学び、再利用すること | ontology の issue、fix、原因の関係（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)）、結果から学ぶ routing（POL-006）。このプロジェクト自身の開発については、ロードマップと[自己開発の runbook](docs/SELF_DEVELOPMENT_RUNBOOK.md)が書いています | P4, P6 |
| 既存の知識と新しい経験の結合 | 置き換え（supersede）、version を付けた公開、ユーザーの訂正の優先、stale になった派生知識の作り直し（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)、POL-014） | P4, P6 |
| 新しい関係の発見と知識の再構成 | 取り込みは候補となる事実と entity を抽出します。ontology の型のある edge は出所への参照を持ち、`CAUSED_BY` には根拠が必要です。手動の修正には version が残ります（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)） | P4 |
| パーソナライズ、および蓄積した知識を使う先回りの支援 | 好みの記憶とユーザーの学習（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)、POL-013）。プロアクティブ実行の scheduler には仕様がありますが、保存された知識と結び付ける仕様はありません（[EVOLUTION](docs/specifications/EVOLUTION.md)） | P4, P6 |
| 個人の知識を組織と共有する際に検証を条件とすること | export と import に review が含まれます（[TENANT](docs/specifications/TENANT.md)）。検証は条件として書かれておらず、組織は対象の範囲として書かれていません | P4, P7 |
| 開発政策の改善 | 進化の範囲の外です。政策 gate は自分では変更せず、政策は ADR と所有者の承認で変わります（[EVOLUTION](docs/specifications/EVOLUTION.md)、[AGENTS.md](AGENTS.md)）。提案までを意味するのかは未定です | P6 |
| 改善を評価した結果を経験として残す閉じた循環 | 部分的な基盤：entity の型 Evaluation と Skill、edge の `LEARNED_FROM` と `VERIFIED_BY`（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)）、進化の version ごとに付く評価への参照（[EVOLUTION](docs/specifications/EVOLUTION.md)）、自己開発の runbook の開発記録。この循環を定めた文書はありません | P6 |

流れと範囲は、同じ区別で [DIAGRAMS.md の 10 節](docs/architecture/DIAGRAMS.md#10-knowledge-and-experience-flow-planned)と [11 節](docs/architecture/DIAGRAMS.md#11-personal-and-collective-intelligence-planned)に描かれています。AI は知識を提案できますが、根拠のない自分の主張を自分で検証することはできず、信頼されない内容がツールを実行することはありません（[KNOWLEDGE](docs/specifications/KNOWLEDGE.md)）。

## システムアーキテクチャ

実線の箱は `main` にあるものです。破線の箱は計画で、製品 code はありません。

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

P1 のシステムは、Control Plane の binary 一つ、Worker の binary 一つ、PostgreSQL、Git です。目標の設計では、P3 で workflow engine と event bus を、P4 で派生的な知識ストアを加え、すでに module を分けている interface の背後に置きます。目標アーキテクチャと実行の流れは [ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md) に、そのほかの図は、計画されている知識と経験の流れ、個人・チーム・組織の範囲を含めて、[DIAGRAMS.md](docs/architecture/DIAGRAMS.md) にあります。評価（P3）と、進化、プロアクティブ実行の scheduler（P6）は、Control Plane の計画中の部分です。

## 分散 Control Plane と Worker のアーキテクチャ

接続は常に Worker が外向きに開きます。Control Plane から Worker へ接続を開くことはなく、Worker に inbound port は要りません。Worker は利用者自身のアカウントで動きます。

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

- private key は Worker の外に出ません。OS keychain に保管し、それができない場合は所有者だけが読めるファイルに置きます。その場合、Worker は保護の水準を「弱い」と報告します。
- gateway は発行の記録がある証明書だけを受け付けます。証明書は stream 上で更新され、gateway 自身の証明書を替える手順は [WORKER_RENEWAL.md](docs/runbooks/WORKER_RENEWAL.md) にあります。
- 転送は TLS 1.3 上の gRPC です。同じ listener での認証付き WebSocket（WSS）fallback は実装されていますが、既定では無効です。Control Plane を `--gateway-wss` 付きで起動した場合にのみ受け付け、Compose の定義はこの option を渡しません。制御の update は保存され、再接続後に replay されます。
- 詳細：[Worker 仕様](docs/specifications/WORKER.md)、[ADR-011](docs/adr/ADR-011.md)、[ADR-013](docs/adr/ADR-013.md)、[ADR-031](docs/adr/ADR-031.md)、[ADR-033](docs/adr/ADR-033.md)。

## Multi-Agent Orchestration

状態：**計画 (P3)**。orchestration の code はありません。Worker protocol に草案の message `Assignment`、`Cancel`、`Result` があるだけで、gateway は作業を割り当てません。

[orchestration 仕様](docs/specifications/ORCHESTRATION.md)が意図した設計を記述しています。task は DAG として計画され、決定的な validator がそれを検査します。候補（runtime、model、effort、Worker）は、採点の前に方針で絞り込まれます。選択は decision record として残り、予算は transaction で予約され、実行は epoch 付きの lease の下で行われ、独立した評価で終わります。workflow engine と event bus には Temporal と NATS JetStream を計画しています。task のライフサイクルは [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#5-agent-orchestration-and-task-lifecycle-planned) にあります。

## AI Provider と Runtime Adapter

状態：**計画 (P2)**。adapter の code はなく、製品が AI provider を呼び出したこともありません。

[runtime 仕様](docs/specifications/RUNTIME.md)の契約には、必須の operation が五つあります（`Probe`、`Validate`、`Start`、`Cancel`、`Status`）。すべての capability は、provider、OS、CPU architecture、CLI version の組み合わせごとに五つの対応状態のいずれかを持ちます：`SUPPORTED`、`APPROVAL_REQUIRED`、`DISABLED_BY_POLICY`、`UNSUPPORTED`、`UNVERIFIED`。実行できるのは一つ目と、承認の記録がある二つ目だけです。使用量と費用の値には `ACTUAL`、`ESTIMATED`、`UNKNOWN`、`UNSUPPORTED` のいずれかを付けます。

計画している provider は Claude Code、Codex CLI、そして三つ目として Google Antigravity CLI です（[ADR-005](docs/adr/ADR-005.md)）。provider adapter は OS Adapter を通してのみ OS に触れます（[ADR-040](docs/adr/ADR-040.md)）。認証情報はマシン上の提供元の client の中に残り、Control Plane は状態と参照だけを持ちます。[CLI capability matrix](docs/CLI_CAPABILITY_MATRIX.md) は、2026-12-19 に提供元の文書と local の `--help` 出力だけから、ログインせずに作成した時点の記録で、P2 で改めて probe します。

## 設定と Skills の同期

状態：ファイルの同期は**進行中**、種類を扱う registry は**計画 (P2)**。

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

意図した規則は、ファイルが前の revision の置いた内容のままである場合に限り、Worker がそのファイルを置き換えるか削除する、というものです。この commit では、その規則がすべての場合に守られるわけではありません。[P1 gate 報告書](context/gates/P1_GATE.md)は、task P1-003J が修正している動作を三つ記録しています。2 秒を超える間を置いて書き継いだ内容は、ファイルが完成する前に公開されることがあります。公開を送信している間に元に戻したファイルは、公開した内容で上書きされることがあります。Worker が revision を置くまさにその瞬間の保存は、そのマシンで失われることがあります。

- 現在同期されるのは、`--sync-dir` で Worker に渡した directory です。`personal` は所有者の scope で自動的に公開され、`shared` は組織の scope で受け取るだけです（owner と admin が API で公開します）。AI CLI の実際の設定 directory には触れません。
- revision は manifest を持つ Git commit で、Control Plane が Ed25519 で署名します。アップロードが拒否されるのは次の場合です。パスが、既知の認証情報ファイル名、鍵ファイルの接頭辞と拡張子、セッションの directory とファイルの一覧に該当する場合。ファイルが実行ファイルである場合。内容に、認識できる形式でマシンの home directory のパスが含まれる場合。gitleaks の既定のルールが秘密情報を検出した場合。これらの検査が捕まえるのは認識できるものだけです。ルールにない形式の token、短いパスワード、別の形式のマシンのパスは通過し、公開された revision は削除できません（[ADR-014](docs/adr/ADR-014.md)）。秘密情報は同期する directory に置かないでください。
- rollback は以前の revision の内容を新しい revision として公開します。履歴は書き換えません。
- どのファイルが Skill、prompt、ルール、MCP server、plugin、hook であるかを把握し、provider ごとの形式に変換する registry は P2 の計画です（task P2-015）。hook とそのほかの実行ファイルについては一覧と表示までが計画で、配布は別途の承認があるまで無効のままです。
- 詳細：[同期仕様](docs/specifications/SYNC.md)、[ADR-014](docs/adr/ADR-014.md)–[ADR-017](docs/adr/ADR-017.md)、[ADR-034](docs/adr/ADR-034.md)。

## ID、セキュリティ、ガバナンス

実装済み：

- argon2id の passphrase verifier を使う local ログインと、`HttpOnly`、`SameSite` のセッション cookie。別の origin からの状態変更要求は拒否します。bearer token はありません（[ADR-010](docs/adr/ADR-010.md)）。
- tenant と actor はセッションからのみ決まります。PostgreSQL の row-level security と分離した database role が tenant の境界を守ります（[ADR-006](docs/adr/ADR-006.md)）。役割の判定は Go code 内の固定の表で、既定は拒否です（[ADR-012](docs/adr/ADR-012.md)）。
- Worker の ID は内部 CA が発行した mTLS の client 証明書です。発行した証明書をすべて記録し、失効できます（[ADR-011](docs/adr/ADR-011.md)）。
- tenant ごとの hash chain の監査ログと、Control Plane の `audit verify`、`audit export` コマンド（[ADR-024](docs/adr/ADR-024.md)）。
- サプライチェーンの検査（`make supply-chain`：SBOM、脆弱性とライセンスの報告）と、完全な commit id で固定した CI の action（[ADR-032](docs/adr/ADR-032.md)）。

計画：OIDC と企業向け SSO、方針 engine（OPA）、リスクに基づく承認、sandbox と egress の許可リスト（[セキュリティ仕様](docs/specifications/SECURITY.md)）。[脅威モデル](docs/security/THREAT_MODEL.md)は、どの統制が実装済みで、どの統制が仕様のみかを記録しています。認証と認可の流れは [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#7-authentication-and-authorization) にあります。

プロジェクト自体の governance も設計の一部です。方針は [`policies/POLICY_REGISTRY.yaml`](policies/POLICY_REGISTRY.yaml)、決定は [ADR](docs/adr/)、Phase gate は [`context/gates/`](context/gates/)、backlog の registry は [`context/BACKLOG.yaml`](context/BACKLOG.yaml) にあります。

## 可観測性と Agent の監視

実装済み：tenant ごとの append-only の event ストアと、console が追従する SSE stream（[ADR-019](docs/adr/ADR-019.md)）、構造化された JSON log、サーバーが生成する OpenTelemetry span（出力先は local log のみ）。console は Worker とその接続・証明書の状態、各 Worker が適用した設定 revision を表示します。

計画 (P2–P3)：metric、tenant から trace まで識別子がつながる provider・セッション・run の telemetry、上記の値の区分を付けた使用量と費用、セッションの状態と停滞の検出、provider・セッション・multi-agent の管制画面（[可観測性仕様](docs/specifications/OBSERVABILITY.md)、[差分分析](docs/architecture/COMMAND_CENTER_GAP.md)）。OTLP exporter、collector、dashboard には所有者の別途の承認が必要です。認証情報、API key、OAuth token はいかなる場合も収集しません。

## 対応プラットフォーム

対応を目標とするプラットフォームでも、検証されるまでは対応プラットフォームではありません。検証状態の定義は [ADR-040](docs/adr/ADR-040.md) にあり、証拠と制約を併記した基準の表は[差分分析](docs/architecture/COMMAND_CENTER_GAP.md)の第 4 節です。以下は、その表の基準時点（2026-12-24）における Go binary の要約です。

| プラットフォーム | Worker | Control Plane |
|---|---|---|
| macOS arm64 | `PHYSICAL_DEVICE_VERIFIED` | `PHYSICAL_DEVICE_VERIFIED` |
| Linux amd64 | `CI_VERIFIED` | `CI_VERIFIED` |
| Linux arm64 | `BUILD_VERIFIED` | `VM_VERIFIED`（Apple Silicon 上の Linux VM 内の Compose） |
| macOS amd64 | `BUILD_VERIFIED` | `BUILD_VERIFIED` |
| Windows amd64・arm64 native | `BUILD_VERIFIED`、Windows 向けの実装なし | `BUILD_VERIFIED`、Windows 向けの実装なし |
| Windows WSL2 | `NOT_VERIFIED` | `NOT_VERIFIED` |

`BUILD_VERIFIED` は、その対象向けに compile でき `go vet` を通るという意味で、実行したものはありません。macOS arm64 での実行は、OS keychain への保管とマシン間の LAN 直接接続を対象にしていません。console を実際に動かしたのは、macOS arm64 と Linux amd64 の headless Chromium だけです。Podman、Synology NAS、mobile browser は `NOT_VERIFIED` です。Windows native の対応は P2 の計画です。

macOS、Linux、Windows にまたがる分散構成は [DIAGRAMS.md](docs/architecture/DIAGRAMS.md#3-distributed-execution-across-macos-linux-and-windows) にあります。

## 技術スタック

使用中のもの。ツールの version は [`mise.toml`](mise.toml)、Go module は [`go.mod`](go.mod)、web の依存関係は [`web/package.json`](web/package.json)、PostgreSQL の image は [`deploy/compose/compose.yaml`](deploy/compose/compose.yaml) で固定しています。Git は最小 version だけを定めており、host の Docker と Compose は固定していません（[ADR-004](docs/adr/ADR-004.md)、[ADR-009](docs/adr/ADR-009.md)）。

| 層 | 技術 |
|---|---|
| Control Plane と Worker | Go 1.27、chi、pgx、goose、cobra、gRPC と Protocol Buffers、WebSocket、OpenTelemetry SDK |
| Database | PostgreSQL 18 |
| 設定ストア | Git（2.38 以上）、gitleaks |
| Web console | Next.js 16、React 19、TypeScript、Tailwind CSS、TanStack Query |
| 契約 | OpenAPI、Protocol Buffers（buf）、event 用の JSON Schema、vacuum |
| テスト | Go test、Vitest、Playwright |
| ツールと CI | mise、pnpm、Docker Compose、syft、osv-scanner、GitHub-hosted runner 上の GitHub Actions |

計画でありリポジトリにないもの：Temporal、NATS JetStream、OPA（P3）、Qdrant と Neo4j（P4）。

## リポジトリ構成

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

## はじめに

以下の手順は local の開発用配備を起動します。macOS arm64 の Docker Desktop と CI の Linux amd64 で実行したことがあります。本番配備ではなく、2 台のマシンでの検証の代わりにもなりません。

何かを実行する前に [COMPOSE.md](docs/runbooks/COMPOSE.md) を読んでください。手順の原本はその文書で、以下は要約です。前提はその runbook が挙げるもので、別の出所がある項目にはその項目に書いてあります：

- 管理者ではないアカウント。
- マシンと同じ architecture の local Docker Engine 28 以上と、Compose 2.26 以上。Engine 28 より前では、`127.0.0.1` に公開した port に同じ network segment のほかのマシンから到達できることがあります。リモートの Docker は使いません。
- Python 3.9 以上、OpenSSL、mise。Git はその runbook の一覧にありません。Worker は `git` を `PATH` から探して実行し、2 台構成の手順（[P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md)）はそこに Git 2.38 以上を求めます。
- 開発用ユーザーの home directory と Docker のディスクには、暗号化されたストレージ。

```sh
mise install                  # toolchain pinned in mise.toml
mise exec -- make dev-up      # build, prepare private files, start PostgreSQL and the Control Plane
mise exec -- make dev-code    # print the one-time setup code for /setup
```

1. `dev-up` が表示した HTTPS のアドレスを開き、[COMPOSE.md](docs/runbooks/COMPOSE.md) の説明に従って生成された証明書を信頼し、`/setup` で設定 code を入力します。
2. Worker の画面で登録 code を発行します。host 上で Worker を登録して起動します。

   ```sh
   bin/worker enroll --server <host:gateway-port> --server-fingerprint <fingerprint>
   bin/worker run --sync-dir <directory>
   ```

   `--server` には web の port ではなく Worker gateway のアドレス（既定の port は 8443）を渡し、fingerprint は Worker の画面に表示されたものを使います。登録 code は flag ではなく、標準入力または `AEOS_ENROLLMENT_CODE` から読み取ります。`--sync-dir` には専用の directory を使います。
3. `mise exec -- make dev-down` で配備を停止します。database の volume と開発用 directory は残ります。

port、directory、証明書の更新、復旧は [COMPOSE.md](docs/runbooks/COMPOSE.md) と [RECOVERY.md](docs/runbooks/RECOVERY.md) に、2 台のマシンでの手順は [P1_GATE_SMOKE.md](docs/runbooks/P1_GATE_SMOKE.md) にあります。

設計を読むには、[憲章](docs/PROJECT_CONSTITUTION.md)、[PRD](docs/PRD.md)、[アーキテクチャ](docs/architecture/ARCHITECTURE.md)、[公式資料の検証記録](docs/SOURCE_VALIDATION.md)から始めてください。

## 開発ワークフロー

固定した toolchain を使うため、mise 経由で実行します。

| コマンド | 内容 |
|---|---|
| `mise exec -- make check` | console の lint・test・build、Go の format・vet・test・build、記録の検査、Compose の許可リスト検査、契約の検査 |
| `mise exec -- make test-integration` | 使い捨ての PostgreSQL container に対する統合テスト（Docker が必要） |
| `mise exec -- make test-e2e` | 実際の binary に対する browser テスト（Docker と Playwright の Chromium が必要） |
| `mise exec -- make test-compose` | 一時的な Compose 配備を起動して検査 |
| `mise exec -- make contract-breaking` | 基準の ref に対する Worker protocol と実装済み REST operation の互換性 |
| `mise exec -- make docs-check` | 方針、追跡表、受け入れテスト、CI workflow のルールの整合性と、pull request 監査ツールのテスト。記録を検査するだけで、製品のテストは実行しません |
| `mise exec -- make supply-chain` | SBOM、脆弱性とライセンスの報告 |

開発は [AGENTS.md](AGENTS.md) に従って AI coding agent が行い、方針の変更と high-risk の変更は所有者が承認します。提供元の CLI には、利用者が公式 client で自らログインします。agent はそのログイン済みの環境で作業し、認証情報を扱いません。agent は [`prompts/MASTER_PROMPT.md`](prompts/MASTER_PROMPT.md) と [`prompts/phases/`](prompts/phases/) にある現在の Phase の prompt から始めます。task ごとに、id、専用の worktree と branch（`agent/<task-id>-<attempt>`）、pull request があります。現在の Phase の task は [`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml) にあり、状態の履歴 [`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md) は merge の後に更新します。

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

変更を書いた agent は、その変更をレビューも承認もしません。二人の reviewer が互いに独立して、可能なら同じ commit で変更を読みます。一人目は、レビュー対象の範囲を実装していない provider の model です。Claude Code が実装した場合は Codex CLI、Codex が実装した場合は新しい文脈の Claude Code reviewer です。二人目は、作成者の文脈も結論も受け取っていない新しい文脈の reviewer です。一回分の修正は両方の報告書が届いてからのみ始め、例外はありません。その回の途中で見つかった CI の失敗も同じまとまりで直します。レビューが始まる前に出た CI の失敗は、すぐに直せます。修正した commit では CI を新たに実行し、各 reviewer が変更された範囲を読み直し、指摘はそれを出した reviewer が閉じます。

pull request は、[AGENTS.md](AGENTS.md) の条件がすべて満たされた場合に限り、所有者に確認せずに merge します。条件は、受け入れ基準の充足、単体・統合・回帰テストの合格、最新 commit での CI の合格、二つのレビューの合格、セキュリティとアーキテクチャの方針の順守、base が現在の `main` で conflict がないこと、変更履歴があり rollback できること、対象 branch の保護ルールと必須の承認を満たすことです。一つでも満たされなければ merge せずに報告します。high-risk の変更は、条件がすべて満たされていても所有者の明示的な承認を待ちます。

詳細は [ADR-018](docs/adr/ADR-018.md)、[ADR-027](docs/adr/ADR-027.md)、[ADR-035](docs/adr/ADR-035.md) にあり、CI は [ADR-032](docs/adr/ADR-032.md) と [CI_RUNNERS.md](docs/runbooks/CI_RUNNERS.md) が説明しています。P3 までは Claude Code を中心に開発します。P4 からは AEOS 自身の orchestrator と二つ以上の provider で開発する計画で、これは [Development Transition Gate](docs/DEVELOPMENT_TRANSITION.md) に依存します。その gate の 10 の条件はまだ実行されていません。

## 現在の実装状況

2026-12-26 時点：

| Phase | 状態 |
|---|---|
| P0 Architecture & Foundation | 完了。所有者が 2026-12-19 に gate を承認しました（[報告書](context/gates/P0_GATE.md)）。 |
| P1 Core & Synchronization | 進行中。gate は通過しておらず、P2 は始まっていません。 |
| P2–P7 | 計画。 |

- 2026-12-24 の [P1 gate 報告書](context/gates/P1_GATE.md)は、exit criteria 19 項目のうち 16 項目を充足と評価しています。これは作成側の評価で、gate は改めて判定されます。
- gate の前に残っているもの：task P1-003J の同期データ安全性の修正（[pull request #50](https://github.com/heracles-jo/ai-engineering-os/pull/50)、レビュー中）、merge 後の code で 2 台のマシンの同期とリソース使用量を測り直すこと、そして再評価した gate 報告書を現在の `main` に照らして読む二つの独立レビュー（[ADR-038](docs/adr/ADR-038.md)）。
- 30 の方針の受け入れテスト（[`evals/CASES.json`](evals/CASES.json)）：`PASSED` 1、`PARTIAL` 11、`NOT_RUN` 18。`NOT_RUN` のうち 17 件は P2 以降で初めて対象になるものです。
- [backlog](context/BACKLOG.yaml) の BL-296 が解決され検証されるまで、設定の同期は開発と検証だけに使い、本番環境、機密性のある設定、実ユーザーのデータには使いません（2026-12-28 の[所有者の決定](context/audits/2026-12-28_OWNER_DECISION_32.md)）：Worker が保留しているファイルは、一時的になくなって戻ると確認なしに他のマシンへ公開されることがあり、その内容は revision の履歴に残ります。
- 接続されている AI provider はなく、本番環境に配備したものもありません。

現在の記録：[`context/PROJECT_STATUS.md`](context/PROJECT_STATUS.md)（履歴）、[`context/ACTIVE_TASKS.yaml`](context/ACTIVE_TASKS.yaml)（task）、[`context/HANDOFF.md`](context/HANDOFF.md)（引き継ぎ）、[`context/BACKLOG.yaml`](context/BACKLOG.yaml)（既知の制約と先送りした作業）。

## 開発ロードマップ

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

| Phase | 範囲 | 状態 |
|---|---|---|
| P0 Architecture & Foundation | 方針、契約、version の固定、Go と web の骨格、CI、tenant schema | 完了 |
| P1 Core & Synchronization | Worker の登録、mTLS、heartbeat、競合処理と rollback を備えた Git ベースの設定同期、console、監査、backup | 進行中 |
| P2 Multi-AI Runtime | provider registry、公式 CLI と SDK の adapter、capability probe、セッションと単一の run、OS Adapter と Windows native Worker、最小限の telemetry | 計画 |
| P3 Adaptive Orchestration | workflow engine と event bus、DAG、model・effort・Worker の routing、budget ledger、worktree、評価、checkpoint | 計画 |
| P4 Memory & Knowledge | 出所を追跡する source の取り込み、検索、知識の projection | 計画 |
| P5 Autonomous SDLC & Self-Development | pull request と branch 保護の連携、CI による配備、独立したセキュリティ gate | 計画 |
| P6 Collective Evolution & Proactive | 候補 version の評価、目標の scheduling、費用の最適化 | 計画 |
| P7 Enterprise Platform | SSO、組織、分離、高可用性、プラットフォーム認証 | 計画 |

ビジョンの領域で見ると次のとおりです。P1 と P2 は分散の基盤（Control Plane、Worker、provider runtime）を作ります。P3 は multi-agent orchestration と、適応的な routing、評価を加えます。P4 は個人とチームの記憶を備えた知識システムを加え、自前の Orchestrator によるこのリポジトリの統制された開発がここで始まります。P5 は自律的なソフトウェア開発と、プラットフォーム自身の変更の canary と production への昇格を加えます。P6 は集団的な進化とプロアクティブ実行を加え、プロアクティブ実行は既定で無効です。P7 は組織を加えます。P2 から P7 は始まっていません。仕様を待つ方向として挙げたものは、この予定に含まれていません。

範囲、gate、計画上の見積もりは [ROADMAP.md](docs/ROADMAP.md) に、task は [TASK_CATALOG.md](docs/TASK_CATALOG.md) にあります。次の Phase には、前の gate の条件がすべて満たされた場合にのみ進みます（[ADR-038](docs/adr/ADR-038.md)）。P7 の後の release には所有者の承認が必要です。

## Reference

このプロジェクトの公式 Reference は五つの open source プロジェクトです。それぞれを固定した commit で読んだだけで、インストール、build、実行はしていません。分析と、アイデアごとの判定は [REFERENCE_ANALYSIS.md](docs/architecture/REFERENCE_ANALYSIS.md) と[差分分析](docs/architecture/COMMAND_CENTER_GAP.md)の第 5 節・第 6 節に、Reference の使い方のルールは [ADR-039](docs/adr/ADR-039.md) にあります。

**直接の技術採用：なし。** どの Reference の code、protocol 定義、schema、画面の文言、asset もこのリポジトリにはなく、依存関係でもありません。五つとも設計上の参考で、そのアイデアを AEOS 自身の決定と照らし合わせています。P2 以降は、関連する Reference がある task が ADR-039 の手順に従います。記録済みの分析が同じ機能を同じ commit で扱っていればその分析を再利用し、version、機能、または記録された根拠が必要とする箇所に限って Reference の source を読み、設計は独立に行います。P2 は始まっていないため、その手順に従った実装はまだありません。

| Reference | 参考にした領域 | 記録が示すこと |
|---|---|---|
| [Overseer](https://github.com/ErzenXz/overseer) | マシンと provider の inventory、capability とログイン状態の報告、Worker の更新と rollback | 設計上の参考。AEOS の決定と同じ方向のアイデアには、不明な状態を不明と報告すること、読み取れなかった指標を 0 と表示しないことがあります。文書化されていない経路で CLI を操作すること、アカウントの識別子を hub へ送ることは採りません。 |
| [Trizano](https://github.com/1molchuan/Trizano) | adapter の形（必須と任意の capability）、probe の深さ、Windows を含む OS ごとの process tree の扱い、マシン間の引き継ぎ | 設計上の参考で、アイデアのみです。このプロジェクトは AGPL-3.0 で、何もコピーしません。CLI 自身のファイルを読んでセッションを探すことは採りません。 |
| [Paseo](https://github.com/getpaseo/paseo) | adapter の契約、不透明な resume handle、完全でない model 一覧の表示、穏やかな停止と強制停止 | 設計上の参考。CLI の credential の保管場所を読むこと、control plane なしでマシンを操作することは採りません。 |
| [Agent Dashboard](https://github.com/dustinblack/agent-dashboard) | Telemetry：provider ごとの telemetry capability、報告された費用と推定の費用の区別 | 設計上の参考。CLI が出力する telemetry を受け取ることは、所有者の別途の承認次第です。terminal の文字から状態を推測することは採りません。 |
| [Claude-Code-Agent-Monitor](https://github.com/hoangsonww/Claude-Code-Agent-Monitor) | Agent とセッションの監視：待機の理由、停滞の判定、使用量の集計、監視画面 | 分析が記録されています。アイデアの大半は、対応する AEOS の決定がまだないか、一部しか対応していません。CLI の transcript、セッションファイル、状態 database、process 一覧を読むことは採りません。 |

## コントリビューション

このプロジェクトは所有者が AI coding agent とともに開発しています。外部からの貢献の手順は定められていません。

変更は [AGENTS.md](AGENTS.md) と上記の workflow に従います。pull request 一つにつき範囲を限った task 一つ、結果はそれを出したコマンドとともに記録、現在の Phase の外の機能を完了と表示しない、です。文書は、変更を行う pull request の中で code とともに最新に保ち、翻訳版の README は英語版の README に従います。

## ライセンス

このリポジトリのライセンスは決まっていません。リポジトリに `LICENSE` ファイルはなく、この README がライセンスを与えることもありません。
