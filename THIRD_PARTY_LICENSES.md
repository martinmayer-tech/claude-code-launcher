# Third-party licences

The `ccl` binary links the modules below. Each module keeps its own licence text in its repository. The list covers the macOS build. `go list -deps ./src/cli/cmd/ccl` produces it, and a test in `src/cli` fails when a linked module is missing here.

| Module | Version | Licence |
|--------|---------|---------|
| `github.com/aymanbagabas/go-osc52/v2` | v2.0.1 | MIT |
| `github.com/charmbracelet/bubbles` | v1.0.0 | MIT |
| `github.com/charmbracelet/bubbletea` | v1.3.10 | MIT |
| `github.com/charmbracelet/colorprofile` | v0.4.1 | MIT |
| `github.com/charmbracelet/lipgloss` | v1.1.0 | MIT |
| `github.com/charmbracelet/x/ansi` | v0.11.6 | MIT |
| `github.com/charmbracelet/x/cellbuf` | v0.0.15 | MIT |
| `github.com/charmbracelet/x/term` | v0.2.2 | MIT |
| `github.com/clipperhouse/displaywidth` | v0.9.0 | MIT |
| `github.com/clipperhouse/stringish` | v0.1.1 | MIT |
| `github.com/clipperhouse/uax29/v2` | v2.5.0 | MIT |
| `github.com/lucasb-eyer/go-colorful` | v1.3.0 | MIT |
| `github.com/mattn/go-isatty` | v0.0.20 | MIT |
| `github.com/mattn/go-runewidth` | v0.0.19 | MIT |
| `github.com/muesli/ansi` | v0.0.0-20230316100256-276c6243b2f6 | MIT |
| `github.com/muesli/cancelreader` | v0.2.2 | MIT |
| `github.com/muesli/termenv` | v0.16.0 | MIT |
| `github.com/rivo/uniseg` | v0.4.7 | MIT |
| `github.com/xo/terminfo` | v0.0.0-20220910002029-abceb7e1c41e | MIT |
| `golang.org/x/sys` | v0.38.0 | BSD-3-Clause |
