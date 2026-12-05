# Risk: projects

Overall risk level: low.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | Claude Code changes the layout of `~/.claude.json` | The check fails closed and names the file and the key. |
| R-002 | A name with a path separator reaches a path join | The name rule runs before any join. `TestReq002InvalidNamesFailBeforeAnyJoin` covers it. |
| R-003 | Two adds race on one name | `os.Mkdir` fails for an existing folder, so the second add fails. |
| R-004 | Two folders give one default name, such as `a/b-c` and `a-b/c` | `Store.Add` refuses a taken name, and `--name` sets another. |
