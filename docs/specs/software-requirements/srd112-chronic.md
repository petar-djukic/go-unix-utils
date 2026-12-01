---
id: srd112-chronic
title: "cmd/chronic: Run a Command Quietly Unless It Fails"
---

<!-- field: problem -->
## Problem

chronic (from moreutils) runs a command and suppresses its output unless the command
fails. This is useful in cron jobs where output triggers email only on errors. The Go
implementation must match the Homebrew reference binary (chronic, installed by
moreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Run a command, capturing stdout and stderr, and display them only if the command fails.
- G2: Verify functional parity against the reference chronic binary via differential testing.

<!-- req: R1 -->
## R1 - Command execution and output suppression

<!-- req: R1.1 -->
### R1.1

Must execute COMMAND with any arguments, capturing stdout and stderr. If COMMAND exits 0, suppress all output. If COMMAND exits non-zero, write the captured stdout to stdout and captured stderr to stderr.

<!-- req: R1.2 -->
### R1.2

-e or --stderr must also trigger output display when the command writes to stderr, even if it exits 0.

<!-- req: R1.3 -->
### R1.3

-v or --verbose must print the command being run to stderr before execution.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit with the exit status of COMMAND.

<!-- req: R2.2 -->
### R2.2

Must exit 100 when COMMAND cannot be found or executed.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/chronic does not implement timeout or resource limits on the executed command.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

chronic echo hello produces no output (exit 0 suppresses), matching reference.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

chronic false produces no stdout but the exit code is 1, matching reference.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

Differential test against reference chronic passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC4 -->
### AC4

cmd/chronic compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
