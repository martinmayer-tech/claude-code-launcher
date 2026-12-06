# Dependencies: tui

## Runtime

| Module | Version | Licence | Use |
|--------|---------|---------|-----|
| `charm.land/bubbletea/v2` | v2.2.0 | MIT | The model, update loop, and key events |
| `charm.land/lipgloss/v2` | v2.1.1 | MIT | Colour, borders, and layout |
| `charm.land/bubbles/v2` | v2.2.2 | MIT | The key and help widgets |

`github.com/mattn/go-runewidth` v0.0.31 (MIT) is a direct requirement for the width test. It already linked as an indirect module, so the build gains no module. ADR-0000029 records it.

ADR-0000028 records the approval of the three modules. ADR-0000034 moved them to their v2 paths. `THIRD_PARTY_LICENSES.md` lists the modules that these three require.

## Dev tools

`scripts/render-tui-images.sh` calls `freeze` v0.2.2. It looks on `PATH`, then at `~/go/bin/freeze`. `ccl` does not link it.

## Other components

None. The `cli` component imports `tui` and implements its `Backend`.
