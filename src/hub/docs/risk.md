# Risk: hub

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | The allowlist grants more than the five named commands | A test pins the three lists. The human checks the prompt for `close --all`. |
| R-002 | Tool output gives the hub an order | `CLAUDE.md` forbids it, and the allowlist limits what the hub can run. |
| R-003 | A resumed hub has no saved conversation | The window shows the error. Step 11 restarts the hub. |
| R-004 | Two starts race | `Add` fails for the second call, which closes its window. |
| R-005 | The registry write fails after the window opens | `Start` closes the window. |
| R-006 | The status file holds terminal escape codes | `Start` removes control characters and cuts the text. |
