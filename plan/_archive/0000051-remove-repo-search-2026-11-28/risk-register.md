---
title: "Risk Register - Remove repos.json and the root search"
summary: "Technical and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Remove repos.json and the root search

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Version:** 0.15.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | A script that calls `ccl repos` or a path argument stops working | low | low | The chart accepts the break. The changelog carries a `Breaking:` line. | open |
| R-002 | security | A name with a path separator reaches a path join | low | high | `projects.Store` checks the name rule before it joins a path. A test covers a name with `/` and `..`. | open |
| R-003 | technical | The guard test fails on a legitimate `.ccl` string, such as a launchd label | medium | low | The test matches the `.ccl/` folder path only. Labels such as `com.ccl.job.` stay allowed. | open |
| R-004 | operational | Removal of `src/repos/` loses a data contract that a human has not approved | low | high | Hard Limit 4 stops the step. The agent deletes nothing in `src/repos/` before the human approves the proposal. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Nobody uses `ccl` yet | A user loses the old short names until they add projects | open |
