---
title: "Risk Register - Hub supervisor"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.11.0"
---
# Risk Register - Hub supervisor

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000022-hub-supervisor
**Version:** 0.11.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | The supervisor and an update job race. | low | medium | Both take `job.lock`, and `Ensure` skips an open job. | open |
| R-002 | operational | The supervisor reopens a hub that the human closed on purpose. | medium | low | The human runs `ccl hub agent remove`. | accepted |
| R-003 | operational | A broken hub opens three windows before the backoff stops it. | low | low | The limit is three starts in ten minutes. | open |
| R-004 | technical | `hub-health.json` is corrupt or missing. | low | low | `Ensure` treats it as an empty history and rewrites it. | open |
| R-005 | technical | The agent plist names a `ccl` path that no longer exists. | low | medium | Each run fails and logs to `hub-supervisor.log`. Step 12 reinstalls. | accepted |
| R-006 | security | The plist or the health file holds a token or a URL. | low | high | Neither holds one. A test checks the fields. | open |
| R-007 | technical | Two timer runs overlap. | low | low | The second run fails to take the lock and skips. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | A launchd user agent can open a Terminal window. | Each start fails, and the backoff writes `hub unhealthy`. | open |
| A-002 | `StartInterval` of 60 runs the job each minute in a login session. | The hub stays down until the next login. | open |
| A-003 | The `ccl` binary stays at the path the plist names. | The agent fails each run. | open |
