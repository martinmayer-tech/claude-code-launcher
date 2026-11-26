# Risk: hub

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | The allowlist grants more than the five named commands | A test pins the three lists. The human checks the prompt for `close --all`. |
| R-002 | Tool output gives the hub an order | `CLAUDE.md` forbids it, and the allowlist limits what the hub can run. |
| R-003 | A resumed hub has no saved conversation | The window shows the error. The supervisor retries within the backoff limit, then stops. |
| R-004 | Two starts race | `Add` fails for the second call, which closes its window. |
| R-005 | The registry write fails after the window opens | `Start` closes the window. |
| R-006 | The status file holds terminal escape codes | `Start` removes control characters and cuts the text. |
| R-007 | The supervisor and an update job race | Both take `job.lock`, and `Ensure` skips an open job. |
| R-008 | The supervisor reopens a hub that the human closed on purpose | The human runs `ccl hub agent remove`. |
| R-009 | A broken hub opens three windows before the backoff stops it | The limit is three starts in ten minutes, then the stopped state. Nothing opens until `ccl hub start`. |
| R-010 | `hub-health.json` is corrupt | `Ensure` treats it as an empty history and rewrites it. |
| R-011 | The agent plist names a `ccl` path that no longer exists | Each run fails and logs to `hub-supervisor.log`. Step 12 reinstalls the agent. |
