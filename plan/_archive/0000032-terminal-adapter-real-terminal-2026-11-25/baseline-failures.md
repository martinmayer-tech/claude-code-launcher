# Baseline failures

Suites that fail on the base commit. P3 reports these as inherited and stops only on other failures.

None.

The agent stopped the pack suite (`ravintio-zero/tests/run-tests.sh`) after 55 of 425 files, because it takes about 2 hours and CI does not run it. Those 55 files held failures in `test-0000031-req-001-rename.sh`, `test-0000378-req-001-version-files.sh`, and `test-0000378-req-002-003-merge-queue.sh`. They concern the pack source, not the product. CI runs `go test`, `golangci-lint`, `gofumpt`, `scripts/file-gates.sh`, and the ravintio.yml checks, which pass on the base.
