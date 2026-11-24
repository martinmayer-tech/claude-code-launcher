# Risk: install

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | An Automation prompt blocks a probe | Each probe times out and reports `fail` with a fix. |
| R-002 | Uninstall deletes the data folder with the session registry | `--keep-data` keeps it, and the guide says so. Uninstall refuses a folder that is not named `ccl` inside the home. |
| R-003 | `CCL_SIGN_ID` carries text that reaches a shell | The pattern check runs first, and the runner passes an argument array. |
| R-004 | A signing identity does not exist | Install removes the copy and reports the error. |
| R-007 | `~/.local/bin` is not on the `PATH` | The `install` doctor check warns and names the line to add. |
| R-008 | A probe file holds a token or a URL | A probe file holds a status, a detail, and a fix. |
