---
id: rel15.0-uc002-stty
title: "Change terminal settings via stty"
test_suite: test-rel15.0
---

<!-- field: summary -->
## Summary

The operator runs the Go stty binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gstty from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd105-stty.yaml) and invokes do-work to produce
a passing differential test for cmd/stty.

<!-- field: flow -->
## Flow

- F1: The operator exercises stty with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/stty and gstty with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/stty | stty prints and changes terminal settings (srd105-stty R1, R2, R3, R4, R5, R6, R7) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gstty.

<!-- field: traces -->
#### Traces

- [srd105-stty](../software-requirements/srd105-stty.md) [AC1](../software-requirements/srd105-stty.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
