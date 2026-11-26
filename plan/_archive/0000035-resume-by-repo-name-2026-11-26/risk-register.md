---
title: "Risk Register - Resume by short repo name"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Resume by short repo name

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000035-resume-by-repo-name
**Version:** 0.12.2
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A short name that matches a prefix of two repos resolves to the wrong repo | low | medium | `repos.Resolve` returns an ambiguous error, and the command names the candidates | mitigated |
| R-002 | technical | A repo folder named like a path form, such as `.x`, can't resolve by name | low | low | The user passes the path. The docs state the rule. | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `openRepoFolder` holds the wanted rule | The step adds a second copy of the rule | open |
