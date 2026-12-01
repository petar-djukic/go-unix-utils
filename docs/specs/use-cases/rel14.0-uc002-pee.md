---
id: rel14.0-uc002-pee
title: "Tee stdin to pipes via pee"
test_suite: test-rel14.0
---

<!-- field: summary -->
## Summary

The operator runs the Go pee binary. The differential testing harness runs both
the Go binary and the reference binary (pee) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd113-pee.yaml) and invokes do-work to produce
a passing differential test for cmd/pee.

<!-- field: flow -->
## Flow

- F1: The operator exercises pee with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/pee and pee with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/pee | pee pipes stdin to multiple commands (srd113-pee R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with pee.

<!-- field: traces -->
#### Traces

- [srd113-pee](../software-requirements/srd113-pee.md) [AC1](../software-requirements/srd113-pee.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
