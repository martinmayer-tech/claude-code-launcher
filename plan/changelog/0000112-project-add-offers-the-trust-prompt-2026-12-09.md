
# Changelog (0000112-project-add-offers-the-trust-prompt, 09 Dec 2026)

**Feature:** Project add offers the trust prompt
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl project add` on a terminal asks `Open Claude Code in {folder} to accept the trust prompt? [y/N]` when Claude Code does not trust the folder. On yes, it opens a Terminal window that runs `claude` in the folder. It reads the trust flag every 2 seconds for up to 2 minutes, then adds the project.
- On timeout, the command fails and names the folder. With `--json`, with no terminal, or on any other answer, it asks nothing, opens no window, and fails as before.
- In the TUI, an add on an untrusted folder shows a status line that offers to open Claude Code there. A second `enter` opens the window and waits. Any other key cancels. The step adds no key.
- The `Backend` interface gains `AddProjectAfterTrust`, and the `tui` package exports `ErrNotTrusted`. `ccl` never writes `~/.claude.json`, and the window is not a registry entry.

## Why

On 2026-12-07, `ccl project add` failed for `~/d/ravintio/north-star` with `ErrNotTrusted`. The human had to open Claude Code in the folder, accept the prompt, and run the add again.

## Deviations

- u1 also added `tui.ErrNotTrusted`, `Backend.AddProjectAfterTrust`, and the fake method in `src/tui/model_test.go`, because `cli` cannot build without them. The plan had them in u2.

## Validation results

- The suite with the race detector, lint, vulnerability check, coverage gate (92.1%), and file gates pass. The clean-clone `go test ./...` passes.
- The built `ccl` binary failed on an untrusted folder with `--json` and with no terminal. It named the folder, asked no question, opened no window, and left `~/.claude.json` alone.
- A yes answer on a real Terminal window is not-verifiable in an unattended run.

## Skipped phases

None.
