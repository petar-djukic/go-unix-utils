---
id: srd096-users
title: "cmd/users: Print Login Names of Currently Logged-In Users"
---

<!-- field: problem -->
## Problem

macOS ships users but the GNU version has consistent output formatting. The Go
implementation must match the Homebrew GNU reference binary (gusers, installed by
coreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the login names of currently logged-in users, sorted and space-separated.
- G2: Verify functional parity against gusers via differential testing.

<!-- req: R1 -->
## R1 - User listing

<!-- req: R1.1 -->
### R1.1

Must read the utmpx database (or equivalent on the target platform) and print the login names of all currently logged-in users on a single line, space-separated, sorted alphabetically.

<!-- req: R1.2 -->
### R1.2

When given a FILE argument, must read that file as the utmpx database instead of the system default.

<!-- req: R1.3 -->
### R1.3

Duplicate login names (same user logged in multiple times) must appear once per session, not deduplicated.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 on success.

<!-- req: R2.2 -->
### R2.2

Must exit 1 on any error.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/users does not show idle time, terminal, or remote host information; use who for that.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

users prints logged-in usernames sorted and space-separated, matching gusers.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

Differential test against gusers passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC3 -->
### AC3

cmd/users compiles with no warnings under golangci-lint.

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
