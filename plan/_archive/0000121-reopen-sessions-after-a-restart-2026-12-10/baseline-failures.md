# Baseline failures

Suites that fail on the base commit. P3 reports these as inherited and stops only on other failures.

None.

`govulncheck ./...` also fails on the base commit with GO-2026-7038 (Go standard library 1.27.4, fixed in 1.27.5). It is not a test suite, so the list above holds nothing.
