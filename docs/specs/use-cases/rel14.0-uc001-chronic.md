---
id: rel14.0-uc001-chronic
title: "Run commands quietly unless they fail via chronic"
test_suite: test-rel14.0
---

<!-- field: summary -->
## Summary

The operator runs the Go chronic binary. The differential testing harness runs both
the Go binary and the reference binary (chronic) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd112-chronic.yaml) and invokes do-work to produce
a passing differential test for cmd/chronic.

<!-- field: flow -->
## Flow

- F1: The operator exercises chronic with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/chronic and chronic with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/chronic | chronic suppresses output on success (srd112-chronic R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with chronic.

<!-- field: traces -->
#### Traces

- [srd112-chronic](../software-requirements/srd112-chronic.md) [AC1](../software-requirements/srd112-chronic.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
