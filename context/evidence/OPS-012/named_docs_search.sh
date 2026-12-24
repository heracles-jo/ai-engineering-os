#!/bin/sh
# OPS-012: second pass of the survey. Read-only.
# Every line that has a word for approval in the documents owner instruction
# 31 section 7 names (and the ones they point to), whether or not the wide
# search (raw_search.sh) caught it.
REV="${1:-origin/main}"
git grep -nE '승인|[Aa]pprov|operator (accept|review)' "$REV" -- \
  AGENTS.md CLAUDE.md GEMINI.md prompts \
  docs/PROJECT_CONSTITUTION.md policies/POLICY_REGISTRY.yaml \
  docs/ROADMAP.md docs/specifications/ROADMAP.md docs/specifications/EVOLUTION.md docs/specifications/SDLC.md \
  docs/DEVELOPMENT_TRANSITION.md docs/MULTI_AI_DEVELOPMENT_POLICY.md docs/SELF_DEVELOPMENT_RUNBOOK.md docs/TASK_CATALOG.md |
  sed -e "s|^$REV:||" | cut -c1-240 | sed -e 's/[[:space:]]*$//'
