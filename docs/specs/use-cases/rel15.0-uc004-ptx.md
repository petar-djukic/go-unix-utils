---
id: rel15.0-uc004-ptx
title: "Produce a permuted index via ptx"
test_suite: test-rel15.0
---

<!-- field: summary -->
## Summary

The operator runs the Go ptx binary. The differential testing harness runs both
the Go binary and the reference binary (gptx) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd111-ptx.yaml) and invokes do-work to produce
a passing differential test for cmd/ptx.

<!-- field: flow -->
## Flow

- F1: The operator exercises ptx with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/ptx and gptx with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/ptx | ptx produces KWIC index (srd111-ptx R1, R2, R3, R4, R5) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gptx.

<!-- field: traces -->
#### Traces

- [srd111-ptx](../software-requirements/srd111-ptx.md) [AC1](../software-requirements/srd111-ptx.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
