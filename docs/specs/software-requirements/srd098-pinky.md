---
id: srd098-pinky
title: "cmd/pinky: Lightweight Finger Information Lookup"
---

<!-- field: problem -->
## Problem

macOS does not ship pinky. GNU pinky is a lightweight alternative to finger that shows
user information from the utmpx database and passwd entries. The Go implementation must
match the Homebrew GNU reference binary (gpinky, installed by coreutils) byte-for-byte,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Display logged-in user information in short or long format.
- G2: Show GECOS field information (real name, office, phone) from passwd entries.
- G3: Verify functional parity against gpinky via differential testing.

<!-- req: R1 -->
## R1 - Short format (default)

<!-- req: R1.1 -->
### R1.1

Must display logged-in users in short format by default, showing login name, terminal, idle time, login time, and remote host, one line per user.

<!-- req: R1.2 -->
### R1.2

When given USER arguments, must show information only for those users (from passwd and utmpx).

<!-- req: R1.3 -->
### R1.3

-s must force short format output (default behavior).

<!-- req: R2 -->
## R2 - Long format and field control

<!-- req: R2.1 -->
### R2.1

-l must display long format output showing login name, real name (from GECOS), terminal, idle time, login time, office location, and office phone from the passwd entry.

<!-- req: R2.2 -->
### R2.2

-f must suppress the header line in short format.

<!-- req: R2.3 -->
### R2.3

-b must suppress the home directory and shell in long format. -h must suppress the project file. -p must suppress the plan file.

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 on success.

<!-- req: R3.2 -->
### R3.2

Must exit 1 on any error.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/pinky does not read .plan or .project files from user home directories on macOS (unlike full finger).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

pinky prints logged-in users in short format, matching gpinky.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

pinky -l user prints long format with GECOS info, matching gpinky -l.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

Differential test against gpinky passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

cmd/pinky compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
