#!/bin/sh
# OPS-012: the wide search of the survey. Read-only.
# Prints every line of the given commit (default origin/main) that matches
# a deliberately wide pattern: words for approval next to words for a Phase
# or a gate. Most matches are not statements of the manual-transition rule;
# survey.md says what each one is. Repository URLs are shortened.
REV="${1:-origin/main}"
BROAD='gate 승인|사람 gate|[Hh]uman (gate|approval)|사람(의)? 승인|사용자(의)? (P4 )?승인 (전|뒤|후)|승인(하기)? 전에는|승인 후 수행|승인 전 P|Phase 전환|Phase 진입|Phase 승인|[Pp]hase [Gg]ates?|다음 Phase|다음 단계|자동 진입|자동으로 넘어가|P[0-9] 진입|P[0-9]에 들어가|P[0-9]로 (가|넘어|진입)|P[0-9]를 시작|operator (review|acceptance)|조건부 승인|진입 gate|답 전에는|답이 오기 전|답할 때까지'
git grep -nE "$BROAD" "$REV" -- . |
  sed -e "s|^$REV:||" -e 's|https://github\.com/[A-Za-z0-9_.-]*/[A-Za-z0-9_.-]*/|<repo>/|g' |
  cut -c1-240 | sed -e 's/[[:space:]]*$//'
