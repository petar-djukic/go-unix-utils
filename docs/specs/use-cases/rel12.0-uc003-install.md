---
id: rel12.0-uc003-install
title: "Copy files and set attributes via install"
test_suite: test-rel12.0
---

<!-- field: summary -->
## Summary

The operator runs the Go install binary. The differential testing harness runs both
the Go binary and the Homebrew reference binary (ginstall from coreutils) with identical
inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd101-install.yaml) and invokes do-work to produce
a passing differential test for cmd/install.

<!-- field: flow -->
## Flow

- F1: The operator exercises install with standard flag combinations and inputs.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/install and ginstall with the same inputs and compares stdout, stderr, and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/install | install copies files with permissions (srd101-install R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all standard flag combinations, confirming
full parity with ginstall.

<!-- field: traces -->
#### Traces

- [srd101-install](../software-requirements/srd101-install.md) [AC1](../software-requirements/srd101-install.md#ac1)

<!-- field: out_of_scope -->
## Out of scope

- Platform-specific features not available on macOS.
