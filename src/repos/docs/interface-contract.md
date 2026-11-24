# Interface contract: repos

## Go API

| Name | Use |
|------|-----|
| `ConfigPath(home)` | Returns `{home}/.ccl/repos.json`. |
| `Load(path)` | Reads the config. A missing file gives an empty `Config`. A bad file returns an error that names it. |
| `Roots(cfg, env, home)` | Returns the roots. `CCL_ROOTS` wins, then `cfg.Roots`, then `{home}/d`. |
| `Scan(roots, aliases)` | Returns the sorted `[]Repo`. A repo that an alias also names appears under both names. |
| `Resolve(list, query)` | Returns one `Repo`, or `ErrInvalidName`, `ErrNotFound`, or `*AmbiguousError`. |
| `ValidName(s)` | Reports whether `s` matches `^[A-Za-z0-9._-]+$` and holds 255 characters or fewer. |

## Resolution rule

1. Reject a query that fails the name rule.
2. If any repo has the name equal to the query, use that set. Otherwise use the repos whose name starts with the query.
3. One distinct path resolves. More than one fails with every candidate. None fails as not found.

## Command line

| Call | Result |
|------|--------|
| `ccl repos` | One `name  path` line per repo. Exit 0. |
| `ccl repos --json` | `{"roots":[...],"repos":[{"name","path"}]}`. Exit 0. |
| `ccl repos {name}` | The resolved repo. Exit 0. |
| `ccl repos {ambiguous}` | Exit 1. stderr names each candidate. |
| `ccl repos {unknown}` | Exit 1. |
| `ccl repos {bad name}` | Exit 2. |
