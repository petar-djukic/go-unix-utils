---
id: rel08.0-uc002-sleep
title: "Pause for a duration via sleep"
test_suite: test-rel08.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go sleep binary to pause execution for a specified duration. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gsleep from coreutils) with the same arguments and compares exit codes. Tests use zero
or very short durations to avoid slow test execution.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd061-sleep.yaml) and invokes do-work to produce
a passing differential test for cmd/sleep.

<!-- field: flow -->
## Flow

- F1: The operator exercises sleep with zero duration, fractional seconds (0.01), suffix multipliers (0.001s, 0.001m), multiple arguments summed, and error cases (no args, non-numeric arg, negative arg).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/sleep and gsleep with the same arguments. Requires F1 (binary must be built). Only exit codes are compared; stdout and stderr are compared for error cases.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/sleep | duration parsing, suffix handling, multi-arg sum (srd061-sleep R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for zero duration, fractional seconds, suffix
multipliers, multiple arguments, and error cases, confirming exit code parity
with gsleep.

<!-- field: traces -->
#### Traces

- [srd061-sleep](../software-requirements/srd061-sleep.md) [AC1](../software-requirements/srd061-sleep.md#ac1)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [AC2](../software-requirements/srd061-sleep.md#ac2)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [AC3](../software-requirements/srd061-sleep.md#ac3)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [AC4](../software-requirements/srd061-sleep.md#ac4)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [AC5](../software-requirements/srd061-sleep.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Long-duration sleeps are not tested (would make tests slow).
- Signal interruption behavior is not tested in the differential harness.
