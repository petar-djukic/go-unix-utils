---
id: rel11.1-uc002-who
title: "Show who is logged on via who"
test_suite: test-rel11.1
---

<!-- field: summary -->
## Summary

The operator runs the Go who binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gwho from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd097-who.yaml) and invokes do-work to produce
a passing differential test for cmd/who.

<!-- field: flow -->
## Flow

- F1: The operator exercises who with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/who and gwho with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/who | who prints user, terminal, and time info (srd097-who R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gwho.

<!-- field: traces -->
#### Traces

- [srd097-who](../software-requirements/srd097-who.md) [AC1](../software-requirements/srd097-who.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
