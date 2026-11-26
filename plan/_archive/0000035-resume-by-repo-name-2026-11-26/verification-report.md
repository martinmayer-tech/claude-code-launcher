# Verification report - 0000035-resume-by-repo-name

The agent built the binary with `go build` and ran it against a temporary root that held the repos `alpha`, `alto`, and `beta`. Each run set `CCL_ROOTS` to that root.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| AC-1: resolve a short name | CLI run: `ccl resume beta` | verified | Exit 0. The output named the resolved folder of `beta`. |
| AC-2: reject an ambiguous name | CLI run: `ccl resume al` | verified | Exit 1. The error named `alpha` and `alto` with their paths. |
| AC-3: unknown name | CLI run: `ccl resume nope` | verified | Exit 1 with `no repo matches "nope"`. |
| AC-3: invalid name | CLI run: `ccl resume "bad name"` | verified | Exit 2 with `invalid repo name`. |
| AC-3: path form | CLI run with the folder path of `beta` | verified | Exit 0. The output named the same folder. |
| Real `claude --resume` | Not run | not-verifiable | The command needs a claude.ai login and an Automation grant. The change does not touch that path. |
