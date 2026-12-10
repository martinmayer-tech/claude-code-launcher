---
title: "Risk Register - Project rows show the git branch"
summary: "Risks of reading git state."
status: "active"
version: "0.1.0"
---
# Risk Register - Project rows show the git branch

**Feature:** 0000119-project-rows-show-the-git-branch
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | A repository filter setting runs a command during `git status` | low | high | Projects are folders the human already trusts in Claude Code | accepted |
| R-002 | technical | A large repository passes the 2-second timeout | low | low | The row shows no branch | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `git` sits on the `PATH` | Every row shows no branch | open |
