# Baseline failures

Suites that fail on the base commit. P3 reports these as inherited and stops only on other failures.

None.

The agent ran `go test ./...` on the base commit and every package passed. The pack suite (`ravintio-zero/tests/run-tests.sh`) takes about 2 hours and CI does not run it.
