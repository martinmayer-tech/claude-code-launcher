# Component Registry

> Living document. Lists every component and links its purpose doc.

Last updated: 0000131-restart-mark-survives-a-failed-check

| Component | Purpose | Manifest | Docs |
|-----------|---------|----------|------|
| cli | The `ccl` entry point, command registry, help pages, and doctor skeleton | [component.yml](../src/cli/component.yml) | [purpose](../src/cli/docs/purpose.md) |
| registry | The owner of `sessions.json`, with safe writes and reconciliation. It also reads the live Claude Code session files for sessions that `ccl` did not open | [component.yml](../src/registry/component.yml) | [purpose](../src/registry/docs/purpose.md) |
| terminal | Opens, closes, and focuses Terminal windows through fixed AppleScript files and a private launcher script | [component.yml](../src/terminal/component.yml) | [purpose](../src/terminal/docs/purpose.md) |
| resume | Reads transcripts, lists past sessions, and reopens one | [component.yml](../src/resume/component.yml) | [purpose](../src/resume/docs/purpose.md) |
| sessions | Opens a session in a window, with Remote Control only on request, records it, closes sessions with a checked timeline, and removes exited entries | [component.yml](../src/sessions/component.yml) | [purpose](../src/sessions/docs/purpose.md) |
| lifecycle | Owns the job file, its lock, and the update status file. Closes and reopens the sessions exactly once, and runs the update and restart as a launchd job | [component.yml](../src/lifecycle/component.yml) | [purpose](../src/lifecycle/docs/purpose.md) |
| install | Copies and signs the binary at a fixed path, removes files left by an earlier hub install, and probes the Terminal Automation grant | [component.yml](../src/install/component.yml) | [purpose](../src/install/docs/purpose.md) |
| projects | The trust check against `~/.claude.json` and the project folders under the ccl data folder. Also their Remote Control setting, the motion setting, the notify setting, and the projects folder with its default name rule. It also stores the project groups | [component.yml](../src/projects/component.yml) | [purpose](../src/projects/docs/purpose.md) |
| tui | The terminal screen with a project pane and a detail pane. It shows the git branch of each project and the wait of each waiting session. It adds, removes, renames, filters, and opens projects. It also resumes, closes, clears, and updates sessions, and it pastes into prompts and copies selected text. Paste and copy go through a backend. Animated characters show each state. A dev script renders its captured frames | [component.yml](../src/tui/component.yml) | [purpose](../src/tui/docs/purpose.md) |
