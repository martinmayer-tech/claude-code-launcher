# Baseline failures

Suites that fail on the base commit. P3 reports these as inherited and stops only on other failures.

None.

The agent stopped the pack suite (`ravintio-zero/tests/run-tests.sh`) after about 10 minutes and 44 suite files. The full run takes about 2 hours, and CI does not run it. Those files held failures in the pack governance, boot-file, and layout suites. They concern the pack source, not the product. CI runs `go test`, `golangci-lint`, `gofumpt`, `scripts/file-gates.sh`, and the ravintio.yml checks.
