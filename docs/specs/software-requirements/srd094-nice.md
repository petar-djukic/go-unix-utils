---
id: srd094-nice
title: "cmd/nice: Run a Program with Modified Scheduling Priority"
---

<!-- field: problem -->
## Problem

macOS ships nice but the GNU version supports the --adjustment (-n) flag syntax.
The Go implementation must match the Homebrew GNU reference binary (gnice, installed
by coreutils) byte-for-byte on all flag combinations, verified by differential
testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Run a command with an adjusted scheduling priority (nice value).
- G2: Print the current nice value when invoked without a command.
- G3: Verify functional parity against gnice via differential testing.

<!-- req: R1 -->
## R1 - Priority adjustment

<!-- req: R1.1 -->
### R1.1

Must run COMMAND with its scheduling priority adjusted by the given increment. Default increment is 10 (lower priority).

<!-- req: R1.2 -->
### R1.2

-n ADJUST or --adjustment=ADJUST must set the priority increment. ADJUST may be negative (requires privileges) or positive.

<!-- req: R1.3 -->
### R1.3

When invoked with no COMMAND, must print the current nice value to stdout and exit 0.

<!-- req: R1.4 -->
### R1.4

Must pass all remaining arguments after COMMAND as arguments to the executed command.

<!-- req: R2 -->
## R2 - Exit codes

<!-- req: R2.1 -->
### R2.1

Must exit with the exit status of COMMAND when COMMAND completes.

<!-- req: R2.2 -->
### R2.2

Must exit 125 when the adjustment is invalid or nice(2) fails. Must exit 126 when COMMAND is found but cannot be invoked. Must exit 127 when COMMAND is not found.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/nice does not implement real-time scheduling priorities.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

nice echo hello runs echo with default +10 priority, matching gnice.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

nice -n 5 echo hello adjusts priority by 5, matching gnice.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

Differential test against gnice passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

cmd/nice compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
