---
id: srd113-pee
title: "cmd/pee: Tee Standard Input to Pipes"
---

<!-- field: problem -->
## Problem

pee (from moreutils) reads stdin and writes it to multiple commands simultaneously,
like tee but for pipe commands instead of files. The Go implementation must match the
Homebrew reference binary (pee, installed by moreutils) byte-for-byte, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Read stdin and pipe it to multiple commands simultaneously.
- G2: Verify functional parity against the reference pee binary via differential testing.

<!-- req: R1 -->
## R1 - Pipe teeing

<!-- req: R1.1 -->
### R1.1

Must accept one or more COMMAND arguments. Must read stdin and write the input to the stdin of each COMMAND in parallel. Each COMMAND is executed via the shell (sh -c COMMAND).

<!-- req: R1.2 -->
### R1.2

Must wait for all commands to complete before exiting.

<!-- req: R1.3 -->
### R1.3

Stdout of each COMMAND goes to stdout, interleaved.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when all commands exit 0. Must exit 1 when any command exits non-zero.

<!-- req: R2.2 -->
### R2.2

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/pee does not implement output ordering or serialization of command outputs.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo hello | pee 'cat' 'wc -c' writes hello and byte count, matching reference.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

Differential test against reference pee passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC3 -->
### AC3

cmd/pee compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
