---
id: rel02.0-uc002-false
title: "Exit unsuccessfully via false"
test_suite: test-rel02.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go false binary, which exits with status 1 unconditionally. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gfalse from coreutils) with the same arguments and compares exit codes. false ignores
all arguments and produces no output under normal operation.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd014-false.yaml) and invokes do-work to produce
a passing differential test for cmd/false.

<!-- field: flow -->
## Flow

- F1: The operator invokes ./bin/false with no arguments and with arbitrary arguments. The binary exits 1 unconditionally regardless of arguments.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/false and gfalse with the same arguments. Only exit codes are compared (no stdout/stderr output). Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/false | unconditional exit 1, argument ignoring (srd014-false R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for no-args and arbitrary-args cases, confirming
exit code 1 parity with gfalse across all invocation patterns.

<!-- field: traces -->
#### Traces

- [srd014-false](../software-requirements/srd014-false.md) [AC1](../software-requirements/srd014-false.md#ac1)
- [srd014-false](../software-requirements/srd014-false.md) [AC2](../software-requirements/srd014-false.md#ac2)
- [srd014-false](../software-requirements/srd014-false.md) [AC4](../software-requirements/srd014-false.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- --help and --version output formatting is verified manually, not via differential testing.
- Write-error exit code (R2.3) is not tested in the differential harness.
