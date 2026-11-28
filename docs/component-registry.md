# Component Registry

> Living document. Lists every component and links its purpose doc.

Last updated: 0000055-tui-animated-characters

| Component | Purpose | Manifest | Docs |
|-----------|---------|----------|------|
| cli | The `ccl` entry point, command registry, and doctor skeleton | [component.yml](../src/cli/component.yml) | [purpose](../src/cli/docs/purpose.md) |
| registry | The owner of `sessions.json`, with safe writes and reconciliation | [component.yml](../src/registry/component.yml) | [purpose](../src/registry/docs/purpose.md) |
| terminal | Opens and closes Terminal windows through fixed AppleScript files and a private launcher script | [component.yml](../src/terminal/component.yml) | [purpose](../src/terminal/docs/purpose.md) |
| resume | Reads transcripts, lists past sessions, and reopens one | [component.yml](../src/resume/component.yml) | [purpose](../src/resume/docs/purpose.md) |
| sessions | Opens a session in a window, with Remote Control only on request, records it, and closes sessions with a checked timeline | [component.yml](../src/sessions/component.yml) | [purpose](../src/sessions/docs/purpose.md) |
| lifecycle | Owns the job file, its lock, and the update status file. Closes and reopens the sessions exactly once, and runs the update and restart as a launchd job | [component.yml](../src/lifecycle/component.yml) | [purpose](../src/lifecycle/docs/purpose.md) |
| hub | Writes the hub folder, opens or resumes the hub session, records it with the hub flag, and supervises it with a launch agent | [component.yml](../src/hub/component.yml) | [purpose](../src/hub/docs/purpose.md) |
| install | Copies and signs the binary at a fixed path, sets up and removes the hub folder and agent, and probes the Terminal Automation grant | [component.yml](../src/install/component.yml) | [purpose](../src/install/docs/purpose.md) |
| projects | The trust check against `~/.claude.json`, the project folders under the ccl data folder, and their Remote Control setting, and the motion setting | [component.yml](../src/projects/component.yml) | [purpose](../src/projects/docs/purpose.md) |
| tui | The terminal screen that lists projects and sessions and opens, resumes, and closes them through a backend, with animated characters | [component.yml](../src/tui/component.yml) | [purpose](../src/tui/docs/purpose.md) |
