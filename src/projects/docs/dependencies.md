# Dependencies: projects

## Runtime

None. The component uses the Go standard library only (ADR-0000001).

## Other components

None. The `cli` component imports `projects`, and `projects` imports nothing from the repo.

## External files

| File | Use |
|------|-----|
| `~/.claude.json` | Read only. The trust check reads the `projects` key. |
