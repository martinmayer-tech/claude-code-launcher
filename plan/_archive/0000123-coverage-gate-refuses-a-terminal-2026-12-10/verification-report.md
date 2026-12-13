# Verification report

The run called the script with `bash`. It started no server.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| AC-1: terminal call | `script -q /dev/null bash scripts/coverage-gate.sh` | verified | It printed the usage line and exited 2 in under 1 second |
| AC-2: piped call | Piped the `go tool cover -func` output of the full run | verified | It reported 92.1% against 80% and exited 0 |
| Error path | Closed standard input with no total line | verified | It exited 1 with `the input has no total line` |
