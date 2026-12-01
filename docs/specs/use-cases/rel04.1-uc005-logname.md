---
id: rel04.1-uc005-logname
title: "Print login name via logname"
test_suite: test-rel04.1
---

<!-- field: summary -->
## Summary

The operator invokes the Go logname binary to print the login name of the current
user as recorded by the system login process. Unlike whoami, logname reports the
original login identity rather than the effective username. The differential testing
harness runs both the Go binary and the Homebrew reference binary (glogname from
coreutils) with the same arguments and compares stdout byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd053-logname.yaml) and invokes do-work to
produce a passing differential test for cmd/logname.

<!-- field: flow -->
## Flow

- F1: Build cmd/logname via mage build. Requires no prior steps.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/logname and glogname with identical arguments and environment, comparing stdout byte-for-byte and exit codes. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/logname | login name output (srd053-logname R1, R2) |
| T2 | pkg/testutils | RunDiffTests, stdout comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for normal invocation and error cases (extra
operand, unknown flag), confirming full parity with glogname.

<!-- field: traces -->
#### Traces

- [srd053-logname](../software-requirements/srd053-logname.md) [AC1](../software-requirements/srd053-logname.md#ac1)
- [srd053-logname](../software-requirements/srd053-logname.md) [AC2](../software-requirements/srd053-logname.md#ac2)
- [srd053-logname](../software-requirements/srd053-logname.md) [AC3](../software-requirements/srd053-logname.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- Behavior after su or sudo is not tested beyond what the test environment naturally provides.
- The distinction between logname and whoami output depends on the login session and is not artificially tested.
