---
id: rel13.0-uc004-dircolors
title: "Set up ls color output via dircolors"
test_suite: test-rel13.0
---

<!-- field: summary -->
## Summary

The operator runs the Go dircolors binary. The differential testing harness runs both
the Go binary and the reference binary (gdircolors) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd109-dircolors.yaml) and invokes do-work to produce
a passing differential test for cmd/dircolors.

<!-- field: flow -->
## Flow

- F1: The operator exercises dircolors with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/dircolors and gdircolors with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/dircolors | dircolors outputs LS_COLORS shell commands (srd109-dircolors R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gdircolors.

<!-- field: traces -->
#### Traces

- [srd109-dircolors](../software-requirements/srd109-dircolors.md) [AC1](../software-requirements/srd109-dircolors.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
