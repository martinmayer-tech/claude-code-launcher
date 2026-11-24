# Scope: resume

## In scope

- The transcript reader, the session list, and the resume logic.
- The open-session check, the `--settings` fallback, and the 10 second failure rule.
- The `ccl resume` command file in `src/cli/`.

## Out of scope

- Repo aliases and roots.
- `ccl open`, `ccl list`, and `ccl close`.
- Any change to a transcript.

## Deferred

- A real `claude --resume` run needs a claude.ai login and an Automation grant. The human runs it and records the result.
- Alias resolution of `{repo}` waits for step 4. The command swaps one function, `resolveRepo`, in `src/cli/resume.go`.
