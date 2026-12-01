---
id: srd097-who
title: "cmd/who: Show Who Is Logged On"
---

<!-- field: problem -->
## Problem

macOS ships a BSD who that differs from GNU who in output format, flag support, and
header display. The Go implementation must match the Homebrew GNU reference binary
(gwho, installed by coreutils) byte-for-byte on all flag combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Show information about currently logged-in users.
- G2: Support header display, idle time, and boot time options.
- G3: Verify functional parity against gwho via differential testing.

<!-- req: R1 -->
## R1 - Default user listing

<!-- req: R1.1 -->
### R1.1

Must read the utmpx database and print one line per logged-in user showing login name, terminal line, login time, and remote hostname (if available), matching GNU who output format.

<!-- req: R1.2 -->
### R1.2

When given a FILE argument, must read that file as the utmpx database instead of the system default.

<!-- req: R1.3 -->
### R1.3

who am i (or who am I) must print only the entry for the current terminal.

<!-- req: R1.4 -->
### R1.4

Must exit 1 when the utmpx database cannot be read.

<!-- req: R2 -->
## R2 - Display options

<!-- req: R2.1 -->
### R2.1

-H or --heading must print a header line above the output.

<!-- req: R2.2 -->
### R2.2

-u or --users must show idle time for each user. Idle time is displayed as HH:MM, '.' for active (< 1 minute), or 'old' for > 24 hours.

<!-- req: R2.3 -->
### R2.3

-b or --boot must show the time of the last system boot.

<!-- req: R2.4 -->
### R2.4

-q or --count must print login names and a count of logged-in users, one name per column.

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

- cmd/who does not implement -r (runlevel) or -d (dead processes) on macOS.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

who prints logged-in users with terminal and time, matching gwho.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

who -H prints a header line, matching gwho -H.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

who -b prints boot time, matching gwho -b.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)

<!-- ac: AC4 -->
### AC4

Differential test against gwho passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.3](#r23)

<!-- ac: AC5 -->
### AC5

cmd/who compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
