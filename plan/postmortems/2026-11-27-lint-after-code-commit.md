---
title: "Postmortem: 2026-11-27 - Lint findings after the code commit"
summary: "A blameless record of why two lint findings reached a commit in step 1 of initiative 0000041."
status: "closed"
---
# Postmortem: 2026-11-27 - Lint findings after the code commit

> Path: `plan/postmortems/2026-11-27-lint-after-code-commit.md`. Written by `ravintio-postmortem`.

**Trigger:** P2 self-correction
**Feature:** 0000049-project-config
**Date:** 2026-11-27

## Summary

`golangci-lint` reported two issues in `src/projects/` after the code commits. The agent fixed them in one commit before P2 closed. No defect reached CI.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-11-27T02:13:07Z | The `projects` component committed with tests green | commit `f1d4e3f` |
| 2026-11-27T02:13:52Z | The CLI commit ran lint for the first time and reported 4 findings | commit `c5d7cd6`, build log line `Done: U-cli` |
| 2026-11-27T02:14:02Z | The fix commit cleared the findings | commit `d4103ea` |

First missed chance to catch it: the commit `f1d4e3f`. The TDD loop for U-projects ran `go vet` and `go test`, and no lint step ran before it.

## 5 whys

1. Two lint findings reached a commit.
2. The U-projects unit ran `go test` and `go vet` but not `golangci-lint`.
3. The per-cycle checks of the implement skill name tests and no linter.
4. The skill describes lint only in the P3 CI order.
5. The pack gives a P2 unit no lint step, so each unit relies on the author to add one.

**Gap:** `ravintio-implement` has no lint or format check in its per-cycle checks.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Fix the two findings | done | step 1 | `src/projects/trust.go`, `src/projects/trust_test.go` | `golangci-lint run ./...` reports 0 issues | d4103ea |
| preventive | Add the repo lint and format commands to the per-cycle checks of `ravintio-implement` | filed | pack maintainer | `ravintio-zero/skills/ravintio-implement/SKILL.md` | A later run shows no lint fix commit | 0000056 |
| detective | none, because the P3 lint check and the CI lint job already catch the finding | none | none | none | none | none |
