---
id: rel13.0-uc002-dir
title: "List directory contents in columns via dir"
test_suite: test-rel13.0
---

<!-- field: summary -->
## Summary

The operator runs the Go dir binary. The differential testing harness runs both
the Go binary and the reference binary (gdir) with identical inputs and confirms
behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd107-dir.yaml) and invokes do-work to produce
a passing differential test for cmd/dir.

<!-- field: flow -->
## Flow

- F1: The operator exercises dir with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/dir and gdir with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/dir | dir lists directory contents (srd107-dir R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with gdir.

<!-- field: traces -->
#### Traces

- [srd107-dir](../software-requirements/srd107-dir.md) [AC1](../software-requirements/srd107-dir.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
