---
id: rel06.1-uc002-printenv
title: "Print environment variables via printenv"
test_suite: test-rel06.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go printenv binary to display environment variables. With
no arguments it prints all variables; with a named variable it prints only that
value. A missing variable causes exit code 1. The -0 flag separates output with NUL
bytes instead of newlines. The differential testing harness runs both the Go binary
and the Homebrew reference binary (gprintenv from coreutils) with the same arguments
and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd040-printenv.yaml) and invokes do-work to
produce a passing differential test for cmd/printenv.

<!-- field: flow -->
## Flow

- F1: The operator exercises printenv with no arguments (full dump), single and multiple named variables, missing variables (exit 1), and -0 NUL-delimited output. Named-variable mode prints only values (no NAME= prefix) and uses the exit code to signal whether all requested variables exist.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/printenv and gprintenv with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/printenv | print all variables, print specific variable, NUL-delimited output (srd040-printenv R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for full environment dump, single named
variable, multiple named variables, missing variable (exit 1), mixed
existing and missing variables, and -0 NUL-delimited output, confirming
full parity with gprintenv.

<!-- field: traces -->
#### Traces

- [srd040-printenv](../software-requirements/srd040-printenv.md) [AC1](../software-requirements/srd040-printenv.md#ac1)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [AC2](../software-requirements/srd040-printenv.md#ac2)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [AC3](../software-requirements/srd040-printenv.md#ac3)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [AC4](../software-requirements/srd040-printenv.md#ac4)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [AC5](../software-requirements/srd040-printenv.md#ac5)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [AC6](../software-requirements/srd040-printenv.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- NUL-delimited output (-0) is tested for byte correctness but not for consumption by downstream tools (xargs -0).
- Multiple variable arguments on a single invocation are tested only if gprintenv supports them.
