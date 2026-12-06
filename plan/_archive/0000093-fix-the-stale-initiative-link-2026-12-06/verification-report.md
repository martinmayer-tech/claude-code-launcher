# Verification report - 0000093-fix-the-stale-initiative-link

Nothing needed starting. The checks read files.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| `grep -rn "plan/current-initiative" src` finds no match | Ran the command | verified | Exit 1 with no output |
| The new path holds the cited schema row | Searched the target file | verified | `plan/_archive/0000063-cli-help-and-tui-v2-initiative-2026-11-29/initiative.md:37` holds the `registry` row for step 3 |
