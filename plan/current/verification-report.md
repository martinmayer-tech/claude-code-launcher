# Verification report - 0000064-standard-cli-help

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it with a temporary `HOME`. The run used no terminal, so no window opened.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: every command answers the three forms | CLI loop over all 16 registered commands, plus `TestReq001EveryCommandAnswersTheThreeHelpForms` | verified | `{command} --help`, `{command} -h`, and `help {command}` each exited 0. The two hidden commands answered too. |
| AC-2 of REQ-001: project subcommands and the bare call | CLI, plus `TestReq001ProjectSubcommandPages` and `TestReq001BareProjectPrintsItsPage` | verified | `ccl project` printed the `project` page and exited 0. `ccl project add --help` printed the `add` page. |
| AC-3 of REQ-001: a missing page fails the build | `TestReq001EveryCommandHasAPageWithUsageAndDescription` | verified | The test walks the registry and checks each page. |
| AC-1 of REQ-002: the project add page names the window | CLI and `TestReq002ProjectAddPageNamesTheWindow` | verified | The page reads "opens a new Terminal window with its first session". |
| AC-2 of REQ-002: window commands name their windows | `TestReq002WindowCommandsNameTheirWindows` | verified | Eight pages contain the word `window`. |
| AC-1 of REQ-003: a help flag runs nothing | `TestReq003HelpFlagAmongOtherArguments` | verified | Recording commands never ran, and exit was 0. |
| AC-2 of REQ-003: project add opens no window | CLI with `project add . --help`, plus `TestReq003ProjectAddWithHelpRunsNothing` | verified | The run exited 0 and created no `Library` folder in the temporary `HOME`. The test finds no project in the store. |
| AC-1 of REQ-004: a usage error names its help page | CLI with `ccl open`, plus `TestReq004UsageErrorPointsToHelp` | verified | stderr held the message and `Run 'ccl open --help'`. Exit 2. |
| AC-2 of REQ-004: unknown command and topic | CLI with `ccl nothing` and `ccl help nothing` | verified | Both printed `Run 'ccl --help'` and exited 2. |
| A real Terminal window stays shut for `project add --help` | none | not-verifiable | An unattended session can't watch Terminal. The model test and the empty `Library` folder show that nothing ran. |
