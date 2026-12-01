---
id: rel11.1-uc003-pinky
title: "Display lightweight finger information via pinky"
test_suite: test-rel11.1
---

<!-- field: summary -->
## Summary

The operator runs the Go pinky binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gpinky from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd098-pinky.yaml) and invokes do-work to produce
a passing differential test for cmd/pinky.

<!-- field: flow -->
## Flow

- F1: The operator exercises pinky with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/pinky and gpinky with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/pinky | pinky prints user info in short/long format (srd098-pinky R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gpinky.

<!-- field: traces -->
#### Traces

- [srd098-pinky](../software-requirements/srd098-pinky.md) [AC1](../software-requirements/srd098-pinky.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
