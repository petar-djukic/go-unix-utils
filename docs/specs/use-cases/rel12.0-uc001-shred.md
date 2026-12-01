---
id: rel12.0-uc001-shred
title: "Securely overwrite files via shred"
test_suite: test-rel12.0
---

<!-- field: summary -->
## Summary

The operator runs the Go shred binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (gshred from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd099-shred.yaml) and invokes do-work to produce
a passing differential test for cmd/shred.

<!-- field: flow -->
## Flow

- F1: The operator exercises shred with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/shred and gshred with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/shred | shred overwrites files with random data (srd099-shred R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gshred.

<!-- field: traces -->
#### Traces

- [srd099-shred](../software-requirements/srd099-shred.md) [AC1](../software-requirements/srd099-shred.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
