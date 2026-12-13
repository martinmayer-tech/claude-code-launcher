# Test coverage: resume

Statement coverage of the package is 93.4%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `transcript_test.go` |
| REQ-002 | `TestReq002*` in `list_test.go`, and `TestReq002*` in `src/cli/resume_test.go` |
| REQ-003 | `TestReq003*` in `resume_test.go`, and `TestReq003*` in `src/cli/resume_test.go` |
| REQ-004 | `TestReq004*` in `resume_test.go`, and `TestReq004*` in `src/cli/resume_test.go` |
| REQ-005 | `TestReq005*` in `resume_test.go`, and `TestReq005*` in `src/cli/resume_test.go` |
| 0000121 REQ-002 | `restart_tty_test.go` |

No test calls `claude` or `osascript`. Tests use a recording terminal, a fake clock, and a fake process table.

The real run needs a claude.ai login and an Automation grant. The unattended step did not run it. The result stays pending until the human records it.
