---
id: rel08.0-uc004-timeout
title: "Run command with time limit via timeout"
test_suite: test-rel08.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go timeout binary to run a command with a time limit. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gtimeout from coreutils) with the same arguments and compares exit codes. Tests use
fast commands (true, false, sleep) and short durations.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd063-timeout.yaml) and invokes do-work to produce
a passing differential test for cmd/timeout.

<!-- field: flow -->
## Flow

- F1: The operator exercises timeout with a command completing before the deadline, a command exceeding the deadline (exit 124), duration 0 (no limit), -s with named and numeric signals, -k kill-after escalation, --preserve-status, and error cases (no args, invalid duration, command not found).
- F2: The differential testing harness (pkg/testutils) executes both ./bin/timeout and gtimeout with the same arguments. Requires F1 (binary must be built). The harness compares exit codes and verifies the timed-out child process is terminated.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/timeout | deadline enforcement, signal selection, kill-after, foreground, preserve-status (srd063-timeout R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, exit code comparison |
| T3 | pkg/sys | process group management (setpgid, killpg) for child process cleanup |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for command completing before timeout, command
exceeding timeout, duration 0, signal selection, kill-after escalation,
preserve-status, and error cases, confirming exit code parity with gtimeout.

<!-- field: traces -->
#### Traces

- [srd063-timeout](../software-requirements/srd063-timeout.md) [AC1](../software-requirements/srd063-timeout.md#ac1)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [AC2](../software-requirements/srd063-timeout.md#ac2)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [AC3](../software-requirements/srd063-timeout.md#ac3)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [AC4](../software-requirements/srd063-timeout.md#ac4)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [AC5](../software-requirements/srd063-timeout.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- Interactive terminal behavior with --foreground is not tested in the differential harness.
- Long-running timeout tests are excluded to keep test execution fast.
