---
id: rel06.1-uc001-env
title: "Run a command in a modified environment via env"
test_suite: test-rel06.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go env binary to print the current environment, run a
command with additional or modified variables, clear the environment with -i, or
unset specific variables with -u. The differential testing harness runs both the
Go binary and the Homebrew reference binary (genv from coreutils) with the same
arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd039-env.yaml) and invokes do-work to
produce a passing differential test for cmd/env.

<!-- field: flow -->
## Flow

- F1: The operator exercises env with no arguments (environment dump), NAME=VALUE pairs, -i clean environment, -u variable unsetting, -0 NUL-delimited output, and command execution with exit code passthrough. The -i flag changes the processing model from inherit-and-modify to start-from-empty, giving full control over what the child process sees.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/env and genv with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/env | print environment, set variables, clean environment, unset variables (srd039-env R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for bare environment dump, NAME=VALUE pairs,
-i clean environment, -u variable unsetting, -0 NUL-delimited output,
command execution, and exit code passthrough, confirming full parity with
genv.

<!-- field: traces -->
#### Traces

- [srd039-env](../software-requirements/srd039-env.md) [AC1](../software-requirements/srd039-env.md#ac1)
- [srd039-env](../software-requirements/srd039-env.md) [AC2](../software-requirements/srd039-env.md#ac2)
- [srd039-env](../software-requirements/srd039-env.md) [AC3](../software-requirements/srd039-env.md#ac3)
- [srd039-env](../software-requirements/srd039-env.md) [AC4](../software-requirements/srd039-env.md#ac4)
- [srd039-env](../software-requirements/srd039-env.md) [AC5](../software-requirements/srd039-env.md#ac5)
- [srd039-env](../software-requirements/srd039-env.md) [AC6](../software-requirements/srd039-env.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Signal handling and the -S (split string) option are not tested.
- Interaction with login shells or shell-specific environment inheritance is not tested.
