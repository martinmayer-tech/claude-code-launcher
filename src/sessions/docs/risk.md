# Risk: sessions

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | Two opens race for one default name | `Add` fails on a repeat. `Open` closes its window and retries with the next suffix. |
| R-002 | The registry write fails after the window opens | `Open` closes the window. |
| R-003 | A name reaches the launcher or the title as code | The name rule rejects it first. The launcher quotes each value. |
| R-004 | The session waits on a trust prompt nobody sees | The output says that the session awaits folder trust. |
| R-005 | The real `claude` rejects the argument set | The human runs the real-window check. |
| R-006 | A close types `/exit` into a tab that runs another program | The tty check refuses unless a `claude` process names the session id. |
| R-007 | `SIGTERM` ends a session that holds unsaved state | The close sends it only after 15 seconds of silence after `/exit`. |
| R-008 | A process survives `SIGTERM` | The close fails with `ErrStillRunning` and leaves the window and the entry unchanged. |
| R-009 | An exited entry whose window got a new id leaves its window open | The close still marks the entry `exited`. The user closes the window. |
