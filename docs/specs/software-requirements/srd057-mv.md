---
id: srd057-mv
title: "cmd/mv: Move or Rename Files"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

mv renames files within the same filesystem or copies and deletes across filesystems.
The macOS BSD mv differs from GNU mv in cross-device fallback behavior and verbose
output formatting. The Go implementation must match the Homebrew GNU reference binary
(gmv, installed by coreutils) on exit codes and observable file system state for all
supported flag combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Move or rename files and directories within and across filesystems.
- G2: Support interactive, force, and no-clobber modes for destination conflict resolution.
- G3: Support verbose output and target directory specification.
- G4: Verify functional parity against gmv via differential testing.

<!-- req: R1 -->
## R1 - Basic move and rename

<!-- req: R1.1 -->
### R1.1

When given SOURCE DEST, must rename SOURCE to DEST if on the same filesystem, or copy and delete if on different filesystems.

<!-- req: R1.2 -->
### R1.2

When given multiple SOURCE arguments and a DEST directory, must move each SOURCE into DEST.

<!-- req: R1.3 -->
### R1.3

Must move directories without requiring a recursive flag (unlike cp).

<!-- req: R1.4 -->
### R1.4

When DEST exists and is a directory, must move SOURCE into DEST as DEST/SOURCE.

<!-- req: R2 -->
## R2 - Overwrite control

<!-- req: R2.1 -->
### R2.1

-i or --interactive must prompt before overwriting an existing destination file.

<!-- req: R2.2 -->
### R2.2

-f or --force must not prompt before overwriting. When combined with -i, the last flag given takes precedence.

<!-- req: R2.3 -->
### R2.3

-n or --no-clobber must not overwrite an existing destination file.

<!-- req: R2.4 -->
### R2.4

When the destination cannot be overwritten due to permissions, must print an error to stderr.

<!-- req: R3 -->
## R3 - Output control and target directory

<!-- req: R3.1 -->
### R3.1

-v or --verbose must print the name of each file as it is moved, in the format 'SOURCE -> DEST' or 'renamed SOURCE -> DEST'.

<!-- req: R3.2 -->
### R3.2

-t DIRECTORY or --target-directory=DIRECTORY must move all SOURCE arguments into DIRECTORY.

<!-- req: R3.3 -->
### R3.3

-T or --no-target-directory must treat DEST as a normal file, not a directory.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all files are moved successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any move operation fails (permission denied, source not found).

<!-- req: R4.3 -->
### R4.3

When moving multiple files and one fails, must continue moving remaining files and exit 1.

<!-- req: R4.4 -->
### R4.4

Differential tests must compare exit codes and resulting file system state between the Go binary and the reference binary via pkg/testutils. Tests must cover: single file rename, move into directory, multi-file move, -i interactive, -f force, -n no-clobber, -v verbose, -t target directory, directory move, and error cases.

<!-- field: non_goals -->
## Non-goals

- cmd/mv does not implement --backup (make backups of existing destination files).
- cmd/mv does not implement --suffix (override backup suffix).
- cmd/mv does not implement -u (move only when source is newer).
- cmd/mv does not implement SELinux context preservation (--context).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/mv file1.txt file2.txt renames the file, matching gmv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/mv file1.txt dir/ moves file into directory, matching gmv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC3 -->
### AC3

go run ./cmd/mv -n existing.txt target.txt does not overwrite target, matching gmv.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)
- [R4.4](#r44)

<!-- ac: AC4 -->
### AC4

go run ./cmd/mv -v file1.txt file2.txt prints the move operation, matching gmv.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R4.4](#r44)

<!-- ac: AC5 -->
### AC5

go run ./cmd/mv nonexistent.txt target.txt exits 1 with error on stderr, matching gmv.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

Differential test against gmv passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.4](#r44)

<!-- ac: AC7 -->
### AC7

cmd/mv compiles with no warnings under golangci-lint.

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
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
