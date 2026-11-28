# Dependencies: tui

## Runtime

| Module | Version | Licence | Use |
|--------|---------|---------|-----|
| `github.com/charmbracelet/bubbletea` | v1.3.10 | MIT | The model, update loop, and key events |
| `github.com/charmbracelet/lipgloss` | v1.1.0 | MIT | Colour, borders, and layout |
| `github.com/charmbracelet/bubbles` | v1.0.0 | MIT | The key and help widgets |

`github.com/mattn/go-runewidth` v0.0.19 (MIT) is a direct requirement for the width test. It already linked as an indirect module, so the build gains no module. ADR-0000029 records it.

ADR-0000028 records the approval of the three modules. `THIRD_PARTY_LICENSES.md` lists the modules that these three require.

## Other components

None. The `cli` component imports `tui` and implements its `Backend`.
