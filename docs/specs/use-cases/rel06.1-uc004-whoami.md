---
id: rel06.1-uc004-whoami
title: "Print effective user name via whoami"
test_suite: test-rel06.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go whoami binary to print the effective username of the
current process. whoami takes no arguments and prints a single line. The differential
testing harness runs both the Go binary and the Homebrew reference binary (gwhoami
from coreutils) with the same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd042-whoami.yaml) and invokes do-work to
produce a passing differential test for cmd/whoami.

<!-- field: flow -->
## Flow

- F1: The operator exercises whoami with no arguments (prints effective username) and with extra operands and unknown flags (error cases). whoami is deliberately minimal: it prints one name and exits.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/whoami and gwhoami with the same arguments and environment. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/whoami | effective username output (srd042-whoami R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for normal invocation (effective username),
extra operand error, and unknown flag error, confirming full parity with
gwhoami.

<!-- field: traces -->
#### Traces

- [srd042-whoami](../software-requirements/srd042-whoami.md) [AC1](../software-requirements/srd042-whoami.md#ac1)
- [srd042-whoami](../software-requirements/srd042-whoami.md) [AC2](../software-requirements/srd042-whoami.md#ac2)
- [srd042-whoami](../software-requirements/srd042-whoami.md) [AC3](../software-requirements/srd042-whoami.md#ac3)
- [srd042-whoami](../software-requirements/srd042-whoami.md) [AC4](../software-requirements/srd042-whoami.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- Behavior under setuid or sudo contexts is not tested beyond what the test environment naturally provides.
- Extra arguments are rejected with an error; this is tested for exit code but not for exact error message wording.
