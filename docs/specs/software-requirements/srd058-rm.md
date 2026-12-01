---
id: srd058-rm
title: "cmd/rm: Remove Files or Directories"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

rm removes files and directories from the filesystem. The macOS BSD rm differs from
GNU rm in interactive prompt formatting, --one-file-system behavior, and verbose output.
The Go implementation must match the Homebrew GNU reference binary (grm, installed by
coreutils) on exit codes and observable file system state for all supported flag
combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Remove files and directories with configurable safety controls.
- G2: Support recursive directory removal and interactive confirmation modes.
- G3: Support force mode to suppress errors on non-existent files.
- G4: Verify functional parity against grm via differential testing.

<!-- req: R1 -->
## R1 - Basic file removal

<!-- req: R1.1 -->
### R1.1

When given one or more FILE arguments, must remove each file using unlink(2).

<!-- req: R1.2 -->
### R1.2

Without -r, must refuse to remove a directory and print an error to stderr.

<!-- req: R1.3 -->
### R1.3

Must not remove '.' or '..' to prevent accidental directory tree destruction. Must print an error if either is specified.

<!-- req: R1.4 -->
### R1.4

When a file cannot be removed (permission denied, in use), must print an error to stderr and continue with remaining files.

<!-- req: R2 -->
## R2 - Recursive removal and force mode

<!-- req: R2.1 -->
### R2.1

-r or -R or --recursive must remove directories and their contents recursively.

<!-- req: R2.2 -->
### R2.2

-f or --force must ignore non-existent files and never prompt. Overrides -i and -I.

<!-- req: R2.3 -->
### R2.3

When -r and -f are combined, must silently remove directory trees without prompting.

<!-- req: R2.4 -->
### R2.4

-d or --dir must remove empty directories. Without -d or -r, directory removal fails.

<!-- req: R3 -->
## R3 - Interactive modes and verbose output

<!-- req: R3.1 -->
### R3.1

-i must prompt before every removal.

<!-- req: R3.2 -->
### R3.2

-I must prompt once before removing more than three files or when removing recursively.

<!-- req: R3.3 -->
### R3.3

-v or --verbose must print the name of each file as it is removed.

<!-- req: R3.4 -->
### R3.4

--interactive=WHEN must control prompting. WHEN is 'never' (like -f), 'once' (like -I), or 'always' (like -i).

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all files are removed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any removal fails. Must continue removing remaining files.

<!-- req: R4.3 -->
### R4.3

With -f, must exit 0 even when specified files do not exist.

<!-- req: R4.4 -->
### R4.4

Differential tests must compare exit codes and resulting file system state between the Go binary and the reference binary via pkg/testutils. Tests must cover: single file removal, multi-file removal, -r recursive, -f force on non-existent, -d empty directory, -v verbose, error on directory without -r, error on permission denied, and refusing to remove '.' or '..'.

<!-- field: non_goals -->
## Non-goals

- cmd/rm does not implement --one-file-system (skip directories on different filesystems during recursive removal).
- cmd/rm does not implement --preserve-root and --no-preserve-root. The default behavior refuses to remove root.
- cmd/rm does not implement shred-on-delete or secure deletion.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

touch f && go run ./cmd/rm f removes the file, matching grm.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

mkdir -p d/sub && go run ./cmd/rm -r d removes the directory tree, matching grm.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R2.1](#r21)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.4](#r44)

<!-- ac: AC3 -->
### AC3

go run ./cmd/rm -f nonexistent exits 0 silently, matching grm.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R2.3](#r23)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC4 -->
### AC4

go run ./cmd/rm -v f prints the removal, matching grm.

<!-- field: traces -->
#### Traces

- [R3.3](#r33)
- [R4.4](#r44)

<!-- ac: AC5 -->
### AC5

go run ./cmd/rm dir without -r exits 1 with error, matching grm.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

Differential test against grm passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.4](#r44)

<!-- ac: AC7 -->
### AC7

cmd/rm compiles with no warnings under golangci-lint.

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
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
