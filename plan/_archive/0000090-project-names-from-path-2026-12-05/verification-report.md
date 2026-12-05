# Verification report - 0000090-project-names-from-path

## What ran

The agent built `ccl` from the branch and ran it with `HOME` set to a temporary folder. That folder held a `.claude.json` that trusts each test folder. The TUI ran with `--no-motion` and `NO_COLOR` in a pseudo terminal of 100 by 30 cells. The agent removed the temporary folder afterwards.

## Results

| Requirement | Criterion | Method | Outcome | Observation |
|-------------|-----------|--------|---------|-------------|
| REQ-001 | AC-1 default | `ccl project root` | verified | Exit 0, printed `$HOME/d` |
| REQ-001 | AC-2 set | `ccl project root ~/code`, then `--json` | verified | Exit 0, JSON `root` held `$HOME/code`. The file mode was `0600`. |
| REQ-001 | AC-3 bad input | A missing folder, then two arguments | verified | Exit 1 and exit 2 |
| REQ-002 | AC-1 nested and direct | `ccl project add` on `d/ravintio/zero` and `d/solo` | verified | Names `ravintio-zero` and `solo` |
| REQ-002 | AC-2 outside | `ccl project add` on `elsewhere/app` and on `d` | verified | Names `app` and `d` |
| REQ-002 | AC-3 override | `ccl project add d/acme/api --name demo` | verified | Name `demo` |
| REQ-003 | AC-1 prompt text | TUI: `a`, `~/d/tui/pane`, enter | verified | The name prompt held `tui-pane` |
| REQ-003 | AC-2 same rule | Enter in that prompt, then `ccl project list` | verified | The list held `tui-pane` |

Other observations:

- A folder with a space in its path gave exit 2, and the message named `--name`.
- After a root change, `ccl project list` showed every earlier project under its old name.
- `ccl project root --help` printed its page and exited 0.

## Coverage of requirements by tests

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `src/projects/root_test.go`, `src/cli/project_root_test.go`, and `src/cli/help_root_test.go` |
| REQ-002 | `TestReq002*` in the same files |
| REQ-003 | `TestReq003*` in `src/cli/tui_default_test.go`, `src/tui/model_test.go`, and `src/tui/projects_test.go` |
