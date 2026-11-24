# Verification Report - Install, doctor, and user guide

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000024-install-doctor-guide

## What ran

The agent built the binary with `go build -o /tmp/s12/ccl ./src/cli/cmd/ccl`. It ran the usage paths of the binary, because a full `ccl install` would load a real launchd agent and open real windows. It ran `go test -race ./...` with coverage, `golangci-lint`, `gofumpt`, and `scripts/file-gates.sh`. It also read the real output of `pmset -g assertions`, `defaults read com.apple.Terminal NSQuitAlwaysKeepsWindows`, `claude --help`, and `codesign` on a copy of the binary in `/tmp`.

## Criteria

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| An install then uninstall against a temporary HOME leaves no file | `TestReq002InstallThenUninstallLeavesNoFile` with a fake runner | verified | The walk of the HOME found 0 files. |
| Each doctor check reports `ok`, `warn`, or `fail`, and a fix when it is not `ok` | `TestReq003LevelsInJSON` and the check tests in `doctor_checks_test.go` | verified | Each check held a `status`, and each `warn` and `fail` held a `fix`. |
| A warning alone exits 0, and a failure exits 1 | `TestReq003WarningOnlyExitsZero` and `TestReq003LevelsInJSON` | verified | Exit 0, then exit 1. |
| `CCL_SIGN_ID` selects the signing identity, and unset signs ad hoc | `TestReq001InstallPlacesAndSignsTheBinary` and `TestReq001InstallUsesTheSigningIdentity` | verified | `codesign --force --sign - {path}`, then the named identity as one argument. |
| A bad identity writes nothing and exits 2 | `TestReq001InstallRejectsABadIdentity`, and the binary with `CCL_SIGN_ID='a;b'` | verified | Exit 2 and the message `CCL_SIGN_ID holds characters that are not allowed`. |
| A bad argument exits 2 | The binary with `install --bogus`, `uninstall --all`, `probe terminal`, and `probe terminal --out /tmp/x.json` | verified | Exit 2 each time, with the usage line or the probe-folder message. |
| `codesign --force --sign -` works on a copy of the binary | The command on `/tmp/s12/ccl` | verified | `replacing existing signature`, and `codesign -dv` printed an identifier. |
| The pmset parser matches the real output | The real `pmset -g assertions` on this Mac | verified | The output holds lines such as `PreventSystemSleep             1`. The pattern matches that form. |
| The window-restore check handles a missing key | The real `defaults read` on this Mac | verified | The key is missing and the command exits 1. The check reports `warn`. |
| The Remote Control check matches the real help text | The real `claude --help` | verified | The help lists `--remote-control`, which holds the matched text. |
| Each probe reports `ok` or `fail` with a fix, and cleans up | `TestReq004*` in `probe_test.go` with fakes | verified | Each probe deleted its file, closed its window, and unloaded its job. |
| The guide holds the three sections and every doctor check | `TestReq005GuideHasTheThreeSections` and `TestReq005GuideCoversEveryDoctorCheck` | verified | The headings exist, and every registered check appears in the guide. |
| Statement coverage is 80% or more | `go tool cover` and `scripts/coverage-gate.sh` | verified | 90.3% in total. The `install` package reads above 90%. |
| The three probes pass on a real Mac | not run | not-verifiable | They need a real Terminal Automation grant, a claude.ai login, and a launchd session. The chart decision says the human runs `ccl doctor` after delivery. |
| `ccl install` loads the agent under the real `launchctl` | not run | not-verifiable | The test uses a fake `launchctl`. A real run would load an agent on this machine. The human runs it. |
| The real `codesign` accepts `CCL_SIGN_ID` with a real certificate | not run | not-verifiable | This machine holds no certificate for the test. The human runs it. |
