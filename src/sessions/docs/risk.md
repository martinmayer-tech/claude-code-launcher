# Risk: sessions

Overall risk level: low.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | Two opens race for one default name | `Add` fails on a repeat. `Open` closes its window and retries with the next suffix. |
| R-002 | The registry write fails after the window opens | `Open` closes the window. |
| R-003 | A name reaches the launcher or the title as code | The name rule rejects it first. The launcher quotes each value. |
| R-004 | The session waits on a trust prompt nobody sees | The output says that the session awaits folder trust. |
| R-005 | The real `claude` rejects the argument set | The human runs the real-window check. |
