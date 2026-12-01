---
id: srd090-chgrp
title: "cmd/chgrp: Change Group Ownership"
---

<!-- field: problem -->
## Problem

macOS ships a BSD chgrp that differs from GNU chgrp in recursive traversal flags
and symlink handling options. The Go implementation must match the Homebrew GNU
reference binary (gchgrp, installed by coreutils) byte-for-byte on all flag
combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Change the group ownership of files.
- G2: Support recursive ownership changes with -R and symlink traversal control.
- G3: Verify functional parity against gchgrp via differential testing.

<!-- req: R1 -->
## R1 - Group ownership change

<!-- req: R1.1 -->
### R1.1

Must accept a GROUP argument (name or numeric GID) and one or more FILE arguments, changing each file's group to GROUP.

<!-- req: R1.2 -->
### R1.2

--reference=RFILE must set each FILE's group to match RFILE's group.

<!-- req: R1.3 -->
### R1.3

Must process multiple FILE arguments, applying the group change to each.

<!-- req: R1.4 -->
### R1.4

Must exit 1 when any file cannot be accessed or the group is invalid, printing an error to stderr, and continue processing remaining files.

<!-- req: R2 -->
## R2 - Recursive and symlink handling

<!-- req: R2.1 -->
### R2.1

-R or --recursive must change group ownership recursively for directories and their contents.

<!-- req: R2.2 -->
### R2.2

-h or --no-dereference must change the symlink itself rather than the target. Without -h, must change the target.

<!-- req: R2.3 -->
### R2.3

-H must follow symlinks given on the command line but not in recursive traversal. -L must follow all symlinks. -P must never follow symlinks (default with -R).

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

- cmd/chgrp does not implement --preserve-root.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

chgrp staff file changes group to staff, matching gchgrp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

chgrp -R staff dir recursively changes group, matching gchgrp -R.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

Differential test against gchgrp passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

cmd/chgrp compiles with no warnings under golangci-lint.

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
