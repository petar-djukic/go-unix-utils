---
id: srd091-chown
title: "cmd/chown: Change File Owner and Group"
---

<!-- field: problem -->
## Problem

macOS ships a BSD chown that differs from GNU chown in recursive traversal flags,
symlink handling, and OWNER:GROUP parsing. The Go implementation must match the
Homebrew GNU reference binary (gchown, installed by coreutils) byte-for-byte on all
flag combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Change the owner and/or group of files using OWNER, OWNER:GROUP, OWNER:, :GROUP, or numeric UID:GID syntax.
- G2: Support recursive ownership changes with -R and symlink traversal control.
- G3: Verify functional parity against gchown via differential testing.

<!-- req: R1 -->
## R1 - Ownership specification

<!-- req: R1.1 -->
### R1.1

Must accept OWNER[:GROUP] syntax: OWNER changes only owner, OWNER:GROUP changes both, OWNER: changes owner and sets group to OWNER's login group, :GROUP changes only group.

<!-- req: R1.2 -->
### R1.2

OWNER and GROUP may be names or numeric IDs. Must resolve names to IDs via the system user/group database.

<!-- req: R1.3 -->
### R1.3

--reference=RFILE must set each FILE's owner and group to match RFILE's.

<!-- req: R1.4 -->
### R1.4

Must exit 1 when any file cannot be accessed or the owner/group is invalid, printing an error to stderr, and continue processing remaining files.

<!-- req: R2 -->
## R2 - Recursive and symlink handling

<!-- req: R2.1 -->
### R2.1

-R or --recursive must change ownership recursively for directories and their contents.

<!-- req: R2.2 -->
### R2.2

-h or --no-dereference must change the symlink itself rather than the target.

<!-- req: R2.3 -->
### R2.3

-H must follow symlinks on the command line only. -L must follow all symlinks. -P must never follow symlinks (default with -R).

<!-- req: R3 -->
## R3 - Output control and exit codes

<!-- req: R3.1 -->
### R3.1

-v or --verbose must print a diagnostic for every file processed. -c or --changes must print only when changes are made. -f or --silent must suppress most errors.

<!-- req: R3.2 -->
### R3.2

Must exit 0 when all files are processed successfully. Must exit 1 on any error.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/chown does not implement --preserve-root.
- cmd/chown does not implement --from=CURRENT_OWNER:CURRENT_GROUP conditional change.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

chown user:staff file changes owner and group, matching gchown.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

chown -R user dir recursively changes owner, matching gchown -R.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

chown :staff file changes only group, matching gchown.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC4 -->
### AC4

Differential test against gchown passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)

<!-- ac: AC5 -->
### AC5

cmd/chown compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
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
