# Dependencies: sessions

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time the launcher calls `claude`.

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| terminal | `Terminal.Open`, `Terminal.Close`, `Lister.List`, `Sender.Send`, and `NewUUID` |
| registry | `List`, `Add`, and `Update` on `sessions.json`, and the `WindowLister` type |
| cli | The `ccl open` and `ccl close` command files call this component |

## System programs

| Program | Use |
|---------|-----|
| `ps` | `ps -t {tty} -o pid=,command=` reads the processes on a tty. |
| `kill` (the `kill` system call) | `SIGTERM` to a pid that `ps` reported on the entry's tty. |
