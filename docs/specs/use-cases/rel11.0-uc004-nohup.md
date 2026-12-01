---
id: rel11.0-uc004-nohup
title: "Run commands immune to hangups via nohup"
test_suite: test-rel11.0
---

<!-- field: summary -->
## Summary

The operator runs the Go nohup binary to execute a command immune to SIGHUP with
automatic stdout/stderr redirection to nohup.out. The differential testing harness
runs both the Go binary and the Homebrew reference binary (gnohup from coreutils)
with identical inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd095-nohup.yaml) and invokes do-work to produce
a passing differential test for cmd/nohup.

<!-- field: flow -->
## Flow

- F1: The operator exercises nohup with a simple command, verifying SIGHUP immunity, nohup.out creation, and stderr redirection.
- F2: The operator tests error cases: missing command (exit 127), non-executable command (exit 126).
- F3: The differential testing harness (pkg/testutils) executes both ./bin/nohup and gnohup with the same inputs and compares exit codes and stderr messages.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/nohup | SIGHUP immunity, output redirection, command execution (srd095-nohup R1, R2) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for basic nohup execution, nohup.out creation,
stderr redirection, and error cases, confirming full parity with gnohup.

<!-- field: traces -->
#### Traces

- [srd095-nohup](../software-requirements/srd095-nohup.md) [AC1](../software-requirements/srd095-nohup.md#ac1)
- [srd095-nohup](../software-requirements/srd095-nohup.md) [AC2](../software-requirements/srd095-nohup.md#ac2)
- [srd095-nohup](../software-requirements/srd095-nohup.md) [AC3](../software-requirements/srd095-nohup.md#ac3)
- [srd095-nohup](../software-requirements/srd095-nohup.md) [AC4](../software-requirements/srd095-nohup.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- --help and --version beyond usage on error.
