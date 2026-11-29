# Third-party licences

The `ccl` binary links the modules below. Each module keeps its own licence text in its repository. The list covers the macOS build. `go list -deps ./src/cli/cmd/ccl` produces it, and a test in `src/cli` fails when a linked module is missing here.

| Module | Version | Licence |
|--------|---------|---------|
| `charm.land/bubbles/v2` | v2.2.2 | MIT |
| `charm.land/bubbletea/v2` | v2.2.0 | MIT |
| `charm.land/lipgloss/v2` | v2.1.1 | MIT |
| `github.com/charmbracelet/colorprofile` | v0.4.3 | MIT |
| `github.com/charmbracelet/ultraviolet` | v0.0.0-20261008173134-6b8d4baf91b4 | MIT |
| `github.com/charmbracelet/x/ansi` | v0.12.0 | MIT |
| `github.com/charmbracelet/x/term` | v0.2.2 | MIT |
| `github.com/charmbracelet/x/termios` | v0.1.1 | MIT |
| `github.com/charmbracelet/x/windows` | v0.2.2 | MIT |
| `github.com/clipperhouse/displaywidth` | v0.11.0 | MIT |
| `github.com/clipperhouse/uax29/v2` | v2.7.0 | MIT |
| `github.com/lucasb-eyer/go-colorful` | v1.4.1 | MIT |
| `github.com/mattn/go-runewidth` | v0.0.31 | MIT |
| `github.com/muesli/cancelreader` | v0.2.2 | MIT |
| `github.com/rivo/uniseg` | v0.4.8-0.20261110175422-3a370411ca06 | MIT |
| `github.com/xo/terminfo` | v1.0.0 | MIT |
| `golang.org/x/sync` | v0.22.0 | BSD-3-Clause |
| `golang.org/x/sys` | v0.47.0 | BSD-3-Clause |
