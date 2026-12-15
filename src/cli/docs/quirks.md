# Quirks: cli

- The component schema has no `cli` value for an input type. `component.yml` uses `http` and says so in the description.
- `gate-write` ignores a Component Paths entry with no slash. `design.md` writes root files as `./go.mod`.
- `scripts/coverage-gate.sh` exits 2 when standard input is a terminal. Its test needs the macOS `script` command and skips elsewhere.
- The version defaults to `dev`. The release build sets it with a linker flag.
- `component.yml` omits the web-stack field of the stack section. The pack test `test-0000042-req-010-pack-wording-allowlist.sh` bans that field name in tracked files outside its allowlist. The component has no web stack.
- `.github/workflows/govulncheck.yml` runs `govulncheck ./...` each day. GitHub starts a scheduled run from the default branch only, so the schedule starts after the initiative reaches `main`. `workflow_dispatch` starts a run before then. `workflow_test.go` reads the file.
