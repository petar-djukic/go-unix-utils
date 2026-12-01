---
id: rel11.0-uc003-nice
title: "Run commands with modified priority via nice"
test_suite: test-rel11.0
---

<!-- field: summary -->
## Summary

The operator runs the Go nice binary to execute a command with an adjusted scheduling
priority. The differential testing harness runs both the Go binary and the Homebrew
reference binary (gnice from coreutils) with identical inputs and confirms behavior
parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd094-nice.yaml) and invokes do-work to produce
a passing differential test for cmd/nice.

<!-- field: flow -->
## Flow

- F1: The operator exercises nice with default adjustment, custom adjustment (-n), no-command mode (print current nice value), and error cases.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/nice and gnice with the same inputs and compares stdout and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/nice | priority adjustment, command execution (srd094-nice R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for default adjustment, custom adjustment, current
nice value display, and error cases, confirming full parity with gnice.

<!-- field: traces -->
#### Traces

- [srd094-nice](../software-requirements/srd094-nice.md) [AC1](../software-requirements/srd094-nice.md#ac1)
- [srd094-nice](../software-requirements/srd094-nice.md) [AC2](../software-requirements/srd094-nice.md#ac2)
- [srd094-nice](../software-requirements/srd094-nice.md) [AC3](../software-requirements/srd094-nice.md#ac3)
- [srd094-nice](../software-requirements/srd094-nice.md) [AC4](../software-requirements/srd094-nice.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Real-time scheduling priorities.
