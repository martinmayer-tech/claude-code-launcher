# Acceptance evidence - 0000053 remove the hub

- **Checks:** `go vet`, `gofumpt`, `golangci-lint` (0 issues), `govulncheck` (0 called vulnerabilities), `go test -race ./...`, and a clean-clone `go test ./...` all pass. `scripts/file-gates.sh` passes.
- **Coverage:** 90.8% of statements, above the 80% gate.
- **Self-corrections:** 1. `golangci-lint` flagged QF1002 in `src/sessions/close.go`, and the agent fixed it.
- **Security:** 0 critical or high findings. The report lists 2 low findings, both accepted. See `plan/_archive/0000053-remove-hub-2026-11-28/security-report.md`.
- **Execution:** the agent built `ccl` and ran it against a temporary home with an old hub install. `ccl hub start` exits 2. `ccl install` removes all four hub paths and the plist, and a second run exits 0. A `sessions.json` entry with `"hub": true` loads, and `ccl list --json` holds no `hub` key. `ccl doctor --json` lists no hub check.
- **Not verified:** the initiative asks for a local check that launchd holds no `com.ccl.hub-supervisor` job after `ccl install` on a Mac with the old hub. The agent ran no such Mac. The human runs `launchctl print gui/$(id -u)/com.ccl.hub-supervisor` after install and expects a failure.
- **Docs edit pass:** `prose-check.mjs` exits 0 over 354 files. No subagent reviewed the prose.
- **Baseline:** no inherited failures. The pack suite `ravintio-zero/tests/run-tests.sh` fails in this repo before and after the change, so the agent did not use it.
