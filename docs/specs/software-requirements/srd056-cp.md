---
id: srd056-cp
title: "cmd/cp: Copy Files and Directories"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

cp is a fundamental file operation utility used for duplicating files and directory
trees. The macOS BSD cp differs from GNU cp in attribute preservation semantics,
reflink support, and sparse file handling. The Go implementation must match the
Homebrew GNU reference binary (gcp, installed by coreutils) on exit codes and
observable file system state for all supported flag combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Copy files and directories with configurable attribute preservation.
- G2: Support recursive directory copying with symlink and special file handling.
- G3: Support interactive, force, and no-clobber modes for destination conflict resolution.
- G4: Verify functional parity against gcp via differential testing.

<!-- req: R1 -->
## R1 - Basic file copying

<!-- req: R1.1 -->
### R1.1

When given SOURCE DEST, must copy SOURCE to DEST. When given multiple SOURCE arguments and a DEST directory, must copy each SOURCE into DEST.

<!-- req: R1.2 -->
### R1.2

-i or --interactive must prompt before overwriting an existing destination file.

<!-- req: R1.3 -->
### R1.3

-f or --force must remove an existing destination file if it cannot be opened for writing, then retry the copy.

<!-- req: R1.4 -->
### R1.4

-n or --no-clobber must not overwrite an existing destination file. When combined with -i, -n takes precedence.

<!-- req: R2 -->
## R2 - Recursive copying and symlinks

<!-- req: R2.1 -->
### R2.1

-r or -R or --recursive must copy directories recursively, preserving the directory structure.

<!-- req: R2.2 -->
### R2.2

Without -r, must refuse to copy a directory and print an error to stderr.

<!-- req: R2.3 -->
### R2.3

-L or --dereference must follow symlinks in SOURCE, copying the file they point to.

<!-- req: R2.4 -->
### R2.4

-P or --no-dereference must preserve symlinks, copying them as symlinks rather than following them. This is the default with -r.

<!-- req: R3 -->
## R3 - Attribute preservation

<!-- req: R3.1 -->
### R3.1

-p or --preserve=mode,ownership,timestamps must preserve file mode, ownership, and modification timestamps on the copy.

<!-- req: R3.2 -->
### R3.2

-a or --archive is equivalent to -dR --preserve=all. It preserves all attributes and copies recursively without following symlinks.

<!-- req: R3.3 -->
### R3.3

--preserve=ATTR_LIST must accept a comma-separated list of attributes to preserve. Supported attributes are mode, ownership, timestamps, and links.

<!-- req: R3.4 -->
### R3.4

-v or --verbose must print the name of each file as it is copied.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all files are copied successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any copy operation fails (permission denied, source not found, destination is a directory without -r).

<!-- req: R4.3 -->
### R4.3

-t DIRECTORY or --target-directory=DIRECTORY must copy all SOURCE arguments into DIRECTORY.

<!-- req: R4.4 -->
### R4.4

Differential tests must compare exit codes and resulting file system state between the Go binary and the reference binary via pkg/testutils. Tests must cover: single file copy, multi-file copy into directory, -r recursive, -i interactive (via stdin), -f force, -n no-clobber, -p preserve, -a archive, -v verbose, symlink handling, and error cases.

<!-- field: non_goals -->
## Non-goals

- cmd/cp does not implement --reflink (copy-on-write clones). Reflink support is filesystem-dependent and not available on all platforms.
- cmd/cp does not implement --sparse (sparse file detection and reproduction).
- cmd/cp does not implement -u (copy only when source is newer).
- cmd/cp does not implement --backup (make backups of existing destination files).
- cmd/cp does not implement SELinux context preservation (--context).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/cp file1.txt file2.txt creates an identical copy, matching gcp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/cp -r dir1/ dir2/ recursively copies the directory tree, matching gcp.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.4](#r24)
- [R4.2](#r42)
- [R4.4](#r44)

<!-- ac: AC3 -->
### AC3

go run ./cmd/cp -p file1.txt file2.txt preserves mode and timestamps, matching gcp.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R4.4](#r44)

<!-- ac: AC4 -->
### AC4

go run ./cmd/cp -n existing.txt target.txt does not overwrite target, matching gcp.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R4.4](#r44)

<!-- ac: AC5 -->
### AC5

go run ./cmd/cp nonexistent.txt target.txt exits 1 with error on stderr, matching gcp.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

Differential test against gcp passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.4](#r44)

<!-- ac: AC7 -->
### AC7

cmd/cp compiles with no warnings under golangci-lint.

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
