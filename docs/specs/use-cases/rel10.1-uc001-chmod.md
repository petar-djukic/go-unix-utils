---
id: rel10.1-uc001-chmod
title: "Change file permission bits via chmod"
test_suite: test-rel10.1
---

<!-- field: summary -->
## Summary

The operator runs the Go chmod binary to change file permission bits using octal or
symbolic mode specifications. The differential testing harness runs both the Go binary
and the Homebrew reference binary (gchmod from coreutils) with identical inputs and
confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd089-chmod.yaml) and invokes do-work to produce
a passing differential test for cmd/chmod.

<!-- field: flow -->
## Flow

- F1: The operator exercises chmod with octal modes (755, 644), symbolic modes (u+x, go-w, a=rw), recursive mode (-R), and output control (-v, -c).
- F2: The operator tests setuid/setgid/sticky bits, --reference mode, and error cases.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/chmod and gchmod with the same inputs and compares exit codes and stderr.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/chmod | mode parsing, recursive traversal, output control (srd089-chmod R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for octal modes, symbolic modes, recursive changes,
setuid/setgid/sticky, reference mode, and error cases, confirming full parity
with gchmod.

<!-- field: traces -->
#### Traces

- [srd089-chmod](../software-requirements/srd089-chmod.md) [AC1](../software-requirements/srd089-chmod.md#ac1)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [AC2](../software-requirements/srd089-chmod.md#ac2)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [AC3](../software-requirements/srd089-chmod.md#ac3)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [AC4](../software-requirements/srd089-chmod.md#ac4)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [AC5](../software-requirements/srd089-chmod.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- SELinux context changes.
