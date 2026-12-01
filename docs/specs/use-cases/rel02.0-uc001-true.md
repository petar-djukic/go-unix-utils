---
id: rel02.0-uc001-true
title: "Exit successfully via true"
test_suite: test-rel02.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go true binary, which exits with status 0 unconditionally. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gtrue from coreutils) with the same arguments and compares exit codes. true ignores all
arguments and produces no output under normal operation.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd013-true.yaml) and invokes do-work to produce
a passing differential test for cmd/true.

<!-- field: flow -->
## Flow

- F1: The operator invokes ./bin/true with no arguments and with arbitrary arguments. The binary exits 0 unconditionally regardless of arguments.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/true and gtrue with the same arguments. Only exit codes are compared (no stdout/stderr output). Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/true | unconditional exit 0, argument ignoring (srd013-true R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for no-args and arbitrary-args cases, confirming
exit code 0 parity with gtrue across all invocation patterns.

<!-- field: traces -->
#### Traces

- [srd013-true](../software-requirements/srd013-true.md) [AC1](../software-requirements/srd013-true.md#ac1)
- [srd013-true](../software-requirements/srd013-true.md) [AC2](../software-requirements/srd013-true.md#ac2)
- [srd013-true](../software-requirements/srd013-true.md) [AC4](../software-requirements/srd013-true.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- --help and --version output formatting is verified manually, not via differential testing, because the Go binary prints different version strings than the GNU binary.
- Write-error exit code (R2.3) is not tested in the differential harness; it requires closing stdout before invocation, which is platform-specific.
