# 관측 및 의사결정
OpenTelemetry trace context across API, workflow activity, dispatcher, worker, events; IDs trace/workflow/task/attempt/agent/worker/decision/evaluation/knowledgeRef. Logs structured event/state/error class and redacted metadata. Metrics task throughput, p50/p95 duration, worker heartbeat, queue lag, retries, cost actual vs estimated, quality, model/provider failure, sync drift, memory index lag, approval wait. Avoid unbounded cardinality (task IDs in traces/logs only). 
DecisionRecord schema described in ORCHESTRATION, source inputs/candidates/constraints and scores, policy evaluation and confidence, no private reasoning. Redact before transport/export; audit distinct from debug logs, sample traces not audit. Retention per CONTINUITY. UI timeline shows gaps/clock skew/unknown. 
Diagnostic agents use redacted evidence and proposed remediation, not direct prod write. Alerts dedup, incident correlation trace + version + deployment. Automatic remediation only approved reversible actions; unknown side effect blocks. OTel exporter/collector and optional Grafana stack phased; no raw credential/prompt payload in span attributes.

## P2의 최소 (2026-12-24, [ADR-039](../adr/ADR-039.md) 결정 8)
위의 문장은 그대로다. provider run이 생기는 P2부터 아래가 보여야 한다(P2-013).

- **이어져야 하는 식별자**: Tenant, Project, Worker, Provider, Agent, Session, Task, Attempt, Trace, Span, Decision. 필요한 경우에만 부여한다: P2에는 Agent·Task·Attempt·Decision이 없으므로(P3) 그 자리는 비어 있고, P2의 run은 Tenant·Project·Worker·Provider·Session·Trace·Span으로 이어진다.
- **모으는 항목**(provider와 surface가 주는 범위에서. 주지 않는 것은 UNSUPPORTED로 적고 꾸며 내지 않는다): 실행 시간, 첫 응답 시간, 마지막 활동 시간, model, input·output·cache token, tool 실행 횟수, 성공과 실패, retry 횟수, 승인 대기 시간, CPU와 memory 사용량(사용자의 PC에서 무엇을 얼마나 자주 읽는지의 결정 뒤에만: ADR-039 "별도 승인으로 남는 것" 3), 중단과 복구의 이력, provider 오류, 비용과 사용량.
- **값 구분**: 사용량과 비용에는 ACTUAL·ESTIMATED·UNKNOWN·UNSUPPORTED를 함께 싣는다([Runtime 명세](RUNTIME.md)). token에서 계산한 금액을 구독의 결제 금액으로 보이지 않는다.
- **metric의 label**: Session·Task·Attempt·Trace·Span·Decision처럼 값이 계속 늘어나는 식별자는 label로 쓰지 않는다(trace와 log에만. 위의 "task IDs in traces/logs only"와 같다). Tenant·Project·Worker·Provider·model처럼 수가 한정된 것만 쓴다.
- **모으지 않는 것**은 셋으로 갈린다. 한 문장으로 묶지 않는다.
  - **credential, secret, API key, OAuth token: 어떤 경우에도 모으지 않는다.** 예외도, 켜는 설정도, 동의에 따른 수집도 없다. span·log·event·metric·telemetry·사용량 보고·진단 묶음 어디에도 싣지 않고, Worker에서 Control Plane으로 보내지 않는다(보안 명세 "native tokens only in official local client", [ADR-024](../adr/ADR-024.md) 결정 3 "자격증명·본문·환경·header·스택은 span에 넣지 않는다", 위 "no raw credential/prompt payload in span attributes", Runtime 명세 "native secret 자체는 API에 없다"). 이것을 여는 승인 항목은 없다.
  - **민감한 prompt**: 원문을 telemetry로 모으지 않는다. 지금의 규칙 그대로다: span attribute에 prompt payload를 두지 않고, 내보내거나 옮기기 전에 redaction을 하며(위 "Redact before transport/export"), redaction이 실패하면 보내지 않고 막는다(보안 명세 "redaction failure block rather than send"). 이 절은 그 규칙에 예외를 더하지 않는다.
  - **terminal 원문**: 기본으로 모으지 않는다. 보안 명세가 terminal 내용에 대해서만 둔 조건(꺼짐이 기본, 암호화, 사용자 동의, TTL)은 **terminal 내용에만** 해당하고 위의 둘로 넓혀 읽지 않는다. 그 조건으로 기록을 켜는 것은 이 문서가 정하지 않았다: 별도 승인이다(ADR-039 "별도 승인으로 남는 것" 12). 켜더라도 그 내용 안의 credential은 첫 항목의 것이다: redaction에 실패하면 보내지 않는다.
- **감사 기록과 운영 telemetry는 다른 길이다.** 감사는 hash chain이 있는 `audit_log`이고 telemetry의 손실이나 sampling이 닿지 않는다. telemetry는 감사의 근거가 아니다.
- **수집하는 쪽이 멈춰도 실행은 멈추지 않는다.** 내보내기는 실행의 길 밖에서 하고(한정된 buffer, 넘치면 버리고 그 수를 센다) 실패해도 정책이 허락한 run을 막거나 늦추지 않는다. 이 문장은 telemetry에 대한 것이고 감사 기록은 여기 들지 않는다: 감사를 남겨야 하는 제어 요청이 감사를 쓰지 못할 때의 동작은 지금의 규칙 그대로다([ADR-024](../adr/ADR-024.md)).
- **무엇으로 하는가**: 승인 전에는 지금 있는 것(OTel Go SDK의 span, 구조화된 log, event 저장소)으로 한다. OTLP exporter, CLI가 내보내는 telemetry를 받는 receiver, collector, dashboard stack은 소유자의 별도 승인 뒤에 들인다(ADR-039 "별도 승인으로 남는 것" 1). provider마다 telemetry를 내보내는 공식 수단이 있는지는 capability로 적는다: 한 provider에서 되는 것을 다른 provider에서도 된다고 적지 않는다.
