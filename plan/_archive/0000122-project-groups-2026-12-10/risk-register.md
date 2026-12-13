---
title: "Risk Register - Project groups"
summary: "Risks of the group store and the group open."
status: "active"
version: "0.1.0"
---
# Risk Register - Project groups

**Feature:** 0000122-project-groups
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | A group name with a path separator reaches a path join | low | high | The name rule runs before every join | mitigated |
| R-002 | technical | A fault between a project rename and the group write leaves an old name | low | low | The group open reports that project and opens the rest | accepted |
| R-003 | operational | A large group opens many windows at once | low | low | The human chose the list | accepted |
