# Changelog (0000024-install-doctor-guide, 24 Nov 2026)

**Feature:** Install, doctor, and user guide
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl install` copies the binary to `~/.local/bin/ccl` and signs it. The signature is ad hoc, or the identity in `CCL_SIGN_ID`. It writes the hub folder, loads the hub supervisor agent, and runs three Automation probes. `--no-probe` skips them.
- `ccl uninstall` removes the agent, the binary, the data folder, and the empty folders that install made. `--keep-data` keeps the data folder. An install then uninstall against a temporary HOME leaves no file.
- `ccl doctor` reports each check as `ok`, `warn`, or `fail`, with a fix. `--json` adds `status` and `fix` to each check. Only a `fail` exits 1.
- New doctor checks cover Claude Code and its cask, `claude auth status`, Remote Control, a sleep assertion, the Terminal window-restore setting, and the install.
- Three probes test the Terminal Automation grant, from a Terminal window, the hub's Bash tool, and a launchd job. The hidden `ccl probe terminal` writes each result.
- A new `install` component owns the binary, the signing, and the probes. `lifecycle.Cmd` gains the field `Dir`.
- `docs/user-guide.md` covers the Remote Control security model, the lid-closed-on-battery limit, and recovery.
- ADR-0000016 to ADR-0000018 record the decisions. The component docs and the living docs describe the new code.

## Why

The human needed one command to set up and remove the tool. They also needed a health check that names each fix, and a guide to the limits of the tool. The chart decision for this step says not to wait for a recorded permission test. Install triggers each prompt and the doctor probes each context.

## Deviations

- The `lifecycle` component gained the field `Cmd.Dir`, so the hub probe runs `claude` in the hub folder. The design, the brief, and the plan list `src/lifecycle/`.
- The hub probe waits up to 120 seconds and the other two wait up to 30, because a model runs the hub command.
- The probe result file is a new additive file that the chart did not predict. The chart fallback approved it.
- The units ran the TDD loop in one session and dispatched no subagent. The docs edit pass ran `prose-check.mjs` only.

## Validation results

- `gofumpt`, `golangci-lint`, and `go test -race` pass, with 90.3% total coverage. The coverage and file gates pass.
- A clean clone of `HEAD` shows 58 failing pack suites. All 58 also fail on the base commit.
- The security review found 10 findings, none critical or high.
- Execution verification confirmed 11 criteria. Three are not-verifiable. The three probes, the real `launchctl` load, and a real signing certificate need the human's Mac.

## Skipped phases

None.
