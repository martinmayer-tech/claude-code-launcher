---
title: "Risk Register - Repo catalogue"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.2.0"
---
# Risk Register - Repo catalogue

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000008-repo-catalogue
**Version:** 0.2.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Two repos share a name under two roots, and the user expects one. | medium | low | Resolution reports an ambiguity and names each candidate. It never guesses. | open |
| R-002 | security | A name with a path separator or a leading dot-dot reaches a path join. | low | high | Resolution matches names against the scan list and never joins a name to a path. The name rule rejects separators first. | open |
| R-003 | technical | The config file holds bad JSON or an invalid name, and the user cannot tell which. | medium | low | The error names the file and the field. | open |
| R-004 | operational | A root on a network disk makes the scan slow. | low | low | The scan reads one level only. | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | A git repo holds `.git` as a folder or a file. | The scan misses a repo. | open |
| A-002 | Repos sit one level below a root. | A nested repo has no name. The operator adds a root or an alias. | open |
