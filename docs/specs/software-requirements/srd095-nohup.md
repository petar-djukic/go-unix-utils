---
id: srd095-nohup
title: "cmd/nohup: Run a Command Immune to Hangups"
---

<!-- field: problem -->
## Problem

macOS ships nohup but the GNU version has specific behavior for stdout/stderr
redirection to nohup.out. The Go implementation must match the Homebrew GNU reference
binary (gnohup, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Run a command immune to SIGHUP, with stdout/stderr redirection when not a terminal.
- G2: Verify functional parity against gnohup via differential testing.

<!-- req: R1 -->
## R1 - SIGHUP immunity and output redirection

<!-- req: R1.1 -->
### R1.1

Must ignore SIGHUP (signal.Ignore(syscall.SIGHUP)) before executing COMMAND.

<!-- req: R1.2 -->
### R1.2

If stdout is a terminal, must redirect stdout to nohup.out in the current directory. If that fails, must redirect to $HOME/nohup.out. Must print a message to stderr indicating where output is redirected.

<!-- req: R1.3 -->
### R1.3

If stderr is a terminal and stdout has been redirected, must redirect stderr to stdout (i.e., both go to nohup.out).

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

Must exit 125 when nohup itself fails. Must exit 126 when COMMAND is found but cannot be invoked. Must exit 127 when COMMAND is not found.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/nohup does not implement --help or --version beyond usage on error.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

nohup echo hello redirects output to nohup.out when stdout is a terminal, matching gnohup.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

nohup missing-cmd exits 127, matching gnohup.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

Differential test against gnohup passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

cmd/nohup compiles with no warnings under golangci-lint.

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
