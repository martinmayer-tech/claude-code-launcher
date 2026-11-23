# Risk: terminal

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | A name breaks the launcher quoting and runs a command | Every value sits in single quotes. A test runs the launcher with hostile values. |
| R-002 | User text enters AppleScript source | The scripts are fixed embedded files. A test compares them to the embedded source. |
| R-003 | Real Terminal differs from the fake | One contract suite runs against both. The human records the real run. |
| R-004 | The Automation grant is missing | Error -1743 maps to `ErrPermission` with the setting named. |
| R-005 | A call never returns | Every call runs under a timeout. |
