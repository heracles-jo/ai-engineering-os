# 소유자 지시 30 (2026-12-24) — [Cross-Platform Verification & Phase Gate Policy 보완]

아래는 소유자가 보낸 글의 원문이다. 고치거나 줄이지 않았다.

```text
[Cross-Platform Verification & Phase Gate Policy 보완]

현재 실제 보유하고 있는 개발 장비는 다음 두 대다.

- MacBook Pro M1 Max
- Mac mini M4

Windows 및 Linux 전용 실장비는 현재 보유하고 있지 않다.

이에 따라 다음 검증 정책을 적용한다.

1. Windows 및 Linux 실장비 미보유 자체를
   P2 → P3 및 이후 Phase 전환의 Blocking 조건으로
   설정하지 않는다.

2. Cross-Platform 구현과 실장비 인증을 분리한다.

3. 현재 사용 가능한 다음 환경을 최대한 활용한다.

   - MacBook Pro 및 Mac mini 실제 장비
   - GitHub-hosted Windows Runner
   - GitHub-hosted Ubuntu Runner
   - GitHub-hosted macOS Runner
   - Cross Compilation
   - Container 및 사용 가능한 VM
   - Mock 및 Integration Test

4. OS별 검증 상태를 구분하여 관리한다.

   - IMPLEMENTED
   - BUILD_VERIFIED
   - CI_VERIFIED
   - VM_VERIFIED
   - PHYSICAL_DEVICE_VERIFIED
   - NOT_VERIFIED

5. 실장비가 없어 수행할 수 없는 검증은 별도의
   Backlog로 관리하고 장비가 확보되면 기존 자동
   Backlog 처리 정책에 따라 검증한다.

6. BL-035 및 BL-047은 구현과 실장비 검증을 분리한다.
   실장비 미보유에 따른 검증 대기는 Phase Gate의
   필수 차단 조건으로 편입하지 않는다.

7. 실제 구현 결함, 보안 문제, 데이터 유실 위험,
   필수 CI 실패 및 기존 필수 수용 기준 미충족은
   기존과 동일하게 차단 조건으로 유지한다.

8. 검증하지 못한 플랫폼을 정식 지원 완료로
   표시하지 않는다.

9. 실장비 미보유로 인한 검증 대기만 남은 경우
   해당 내용을 Gate 보고서에 명시하고 기존 Phase
   승인 절차에 따라 다음 단계로 진행한다.

10. 이 정책은 향후 모든 Phase에 지속적으로 적용하고
    관련 문서, ADR, Roadmap, Backlog 및 Phase별
    검증 기준에 반영한다.

기존 개발, 병렬 처리, 자동 Merge 및 자동 복구 정책은
변경하지 않으며 현재 진행 중인 작업을 계속 수행한다.
```
