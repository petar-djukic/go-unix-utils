---
id: rel13.0-uc003-vdir
title: "List directory contents verbosely via vdir"
test_suite: test-rel13.0
---

<!-- field: summary -->
## Summary

The operator runs the Go vdir binary. The differential testing harness runs both
the Go binary and the reference binary (gvdir) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd108-vdir.yaml) and invokes do-work to produce
a passing differential test for cmd/vdir.

<!-- field: flow -->
## Flow

- F1: The operator exercises vdir with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/vdir and gvdir with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/vdir | vdir lists directory contents verbosely (srd108-vdir R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gvdir.

<!-- field: traces -->
#### Traces

- [srd108-vdir](../software-requirements/srd108-vdir.md) [AC1](../software-requirements/srd108-vdir.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
