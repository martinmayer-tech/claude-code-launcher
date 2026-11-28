# Risk: resume

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | The transcript format drifts | The reader skips unknown records and keeps the rest. Fixture tests cover unknown types. |
| R-002 | `--resume` with `--remote-control` leaves Remote Control off. It applies only when the setting is on. | One retry with `--settings`. The human verifies the real run. |
| R-003 | A session id or name reaches a shell as code | The id matches a strict pattern. The launcher single-quotes every value. |
| R-004 | The command prints private prompt text | Output holds ids, titles, and an 80 character prompt preview. |
| R-005 | A session runs outside ccl and the open check misses it | The check scans claude processes for the id and checks the registry tty. |
| R-006 | A large transcript slows the list | The reader reads 128 KiB at most from each file. |
