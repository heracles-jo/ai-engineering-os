# 위협 모델 점검 (P1 gate 조건 8, 준비)

- 날짜: 2026-12-26. 대상: `docs/security/THREAT_MODEL.md`, main `61699d7`.
- 문서의 갱신 규칙(5행): "각 phase gate에서, 그리고 신뢰 경계가 바뀌는 PR에서 고친다."
- 문서를 마지막으로 고친 commit: `cb37a8b`(OPS-007 후속, #37, 2026-12-24). 그 앞은 `dde676b`(#45), `b9f7638`(#42). 머리말의 "P1-005A, 2026-12-19"는 그 뒤 갱신을 따라가지 않은 글이었다.
- 방법: `git log --first-parent origin/main`에서 `cb37a8b` 뒤에 들어온 merge를 모두 모으고, `git diff cb37a8b 61699d7 --name-status`로 파일 종류를 가렸다. 제품 code(`*.go`의 `_test.go가 아닌 것`은 `internal/testdb/*.go`뿐이다), 계약(OpenAPI, proto, schema), migration, `.github/workflows`, `scripts/`, `Makefile`은 바뀌지 않았다.

## cb37a8b 뒤 main에 들어온 PR

| PR | commit | 내용 | 신뢰 경계 · 자산 · 진입점 · 통제를 바꾸는가 |
|---|---|---|---|
| #51 OPS-012 | `05edcbb` | Phase 전환의 사전 조건부 승인(ADR-038): AGENTS.md·CLAUDE.md·prompts·문서의 "Phase 전환" 문장 | 제품의 경계·자산·진입점은 아니다. **통제의 서술을 바꾼다**: T-19·T-20이 "사람 gate", "사람 승인"이라고 쓴 개발 운영의 통제에서 Phase 전환은 조건부 사전 승인이 되었다(결정 6의 아홉 가지는 계속 사람 승인). → T-19, T-20에 사실로 적었다 |
| #48 OPS-009 | `1053caa` | backlog registry(`context/BACKLOG.yaml`), ADR-036, AGENTS.md·CLAUDE.md·GEMINI.md·review 지침, 소급 감사의 증거(`context/evidence/OPS-009/candidates/*.json`) | 제품의 경계는 아니다. **개발 운영의 통제를 바꾼다**: 승인되었거나 결정이 필요 없는 READY 항목은 묻지 않고 task로 편입한다(NEEDS_APPROVAL은 아님). → T-20에 적었다. 또 이 PR의 증거 파일이 gitleaks `generic-api-key`를 138건 낸다(이력). → 열린 위험 59번, `gitleaks_61699d7.txt` |
| #52 OPS-013 | `b0eca3d` | Command Center, Runtime 계약, Cross-Platform(ADR-039, ADR-040)과 명세·`api/CONTRACTS.md`의 문장. 문서와 계획이다 | 아니다. 새 진입점(원격 입력, attach, plugin)은 명세에만 있고 구현이 없다. ADR-039는 "보안 경계 변경"을 별도 승인 대상으로 유지한다. 구현하는 task가 경계를 만들 때 이 문서에 적는다 |
| #53 OPS-014 | `e0dfb15` | registry 변경 목록의 적용, 전달 기록 | 아니다(`context/`의 기록만) |
| #55 P1-001E | `b02e29b` | Worker·gateway test의 공백과 시간에 기대는 test(BL-056), test 보조(`internal/testdb`) | 아니다. 제품 code는 바뀌지 않았다(test 파일과 test 보조만) |
| #54 OPS-015 | `61699d7` | Reference E를 다섯째 Reference로(ADR-039 보완, 분석 문서 둘) | 아니다(문서). 이 PR은 Reference의 code를 가져오지 않는다 |

## 문서가 낡았거나 말이 없던 곳과 한 일

1. 머리말(3행)과 "지금 구현되어 검증된 통제" 문장(4행)이 P1-005A 시점이었다 → 표의 상태 열이 원본이라고 적고 구현된 묶음을 task로 이어 적었다. 머리말에 이 점검의 범위를 적었다.
2. T-17: CI의 SBOM·취약점 스캔은 적혀 있으나 이 저장소 자신의 비밀 scan이 CI에 없다는 말이 없었다 → 사실로 적었다(CI의 어느 job도 gitleaks를 이 저장소에 돌리지 않는다: `.github/workflows/ci.yml`, `Makefile`, `scripts/*.sh`에서 gitleaks는 도구 고정과 제품 test뿐이다).
3. POL-019 표의 secret 전송 줄 "남은 것": 같은 사실을 더했다.
4. T-19, T-20: ADR-038·ADR-036이 바꾼 서술(위 #51, #48)을 더했다. 통제를 더하거나 빼지 않았다.
5. 열린 위험 59번: 이 저장소 자신의 비밀 scan이 CI에 없다는 것과 2026-12-26 scan의 결과(분류는 기록 작성자의 읽기이고 독립 reviewer가 확인하지 않았다).

## 바꾸지 않은 것 · 소유자의 결정이 필요한 것

- 정책, 통제의 결정, 위협의 상태(구현·계약·계획)는 바꾸지 않았다.
- **소유자의 결정이 필요한 것**: (가) 이 저장소의 gitleaks scan을 CI에 넣을지(workflow 변경이고 gate 자체에 든다: AGENTS.md의 명시 승인 대상), 넣는다면 허용 목록·baseline으로 거짓 양성 148건을 어떻게 다룰지. (나) T-20의 상태 "정책 · 미해결"과 "열려 있는 위험" 1번(`--dangerously-skip-permissions` alias의 사용자 판단 대기)은 이 점검이 건드리지 않았다. 지금도 열려 있는지 소유자만 안다. (다) #51의 사전 조건부 승인으로 T-19의 "사람 gate"가 무엇을 뜻하는지(Phase 전환이 아니라 결정 6의 아홉 가지만 뜻하는지)는 소유자의 해석이다: 이 점검은 문서에 사실만 적었다.
- P1-003J(PR #50)는 main에 없어 보지 않았다. merge된 main에서 이 점검을 다시 한다.
