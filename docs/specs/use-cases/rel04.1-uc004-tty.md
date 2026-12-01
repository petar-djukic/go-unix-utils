---
id: rel04.1-uc004-tty
title: "Print terminal device name via tty"
test_suite: test-rel04.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go tty binary to print the file name of the terminal
connected to stdin, or to check terminal status silently via -s. When stdin is not
a terminal, tty prints "not a tty" and exits 1. The differential testing harness
runs both the Go binary and the Homebrew reference binary (gtty from coreutils)
with the same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd052-tty.yaml) and invokes do-work to
produce a passing differential test for cmd/tty.

<!-- field: flow -->
## Flow

- F1: Build cmd/tty via mage build. Requires no prior steps.
- F2: Run ./bin/tty with each flag combination (default, -s) under both piped stdin and terminal stdin (when available). Requires F1 (binary must be built).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/tty and gtty with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/tty | terminal device name output (srd052-tty R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations (default, -s) under
piped and terminal stdin, confirming full parity with gtty.

<!-- field: traces -->
#### Traces

- [srd052-tty](../software-requirements/srd052-tty.md) [AC1](../software-requirements/srd052-tty.md#ac1)
- [srd052-tty](../software-requirements/srd052-tty.md) [AC2](../software-requirements/srd052-tty.md#ac2)
- [srd052-tty](../software-requirements/srd052-tty.md) [AC3](../software-requirements/srd052-tty.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- Terminal configuration is not supported; use stty for that.
- Testing with an actual terminal device depends on the test environment and may be skipped in CI.
