---
id: srd037-ln
title: "cmd/ln: Create Links Between Files"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Build systems, package managers, and configuration tools create hard links and symbolic links
to share files without duplication. The macOS BSD ln differs from GNU ln in backup semantics,
--no-dereference behavior on symlink targets, and verbose output format. The Go implementation
must match the Homebrew GNU reference binary (gln, installed by coreutils) byte-for-byte on
all flag combinations and edge cases, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Create hard links and symbolic links between files and directories.
- G2: Support force-overwrite, interactive, and backup modes for safe link replacement.
- G3: Support linking multiple targets into a directory in a single invocation.

<!-- req: R1 -->
## R1 - Hard link creation (default)

<!-- req: R1.1 -->
### R1.1

Must create a hard link from TARGET to LINK_NAME when invoked as 'ln TARGET LINK_NAME'.

<!-- req: R1.2 -->
### R1.2

Must create hard links for multiple TARGETs in DIRECTORY when invoked as 'ln TARGET... DIRECTORY', placing each link in DIRECTORY with the same basename as the target.

<!-- req: R1.3 -->
### R1.3

Must exit with a non-zero status and print an error to stderr when attempting to create a hard link to a directory.

<!-- req: R1.4 -->
### R1.4

Must exit with a non-zero status and print an error to stderr when LINK_NAME already exists and neither -f nor -i is given.

<!-- req: R2 -->
## R2 - Symbolic link creation (-s, --symbolic)

<!-- req: R2.1 -->
### R2.1

-s or --symbolic must create a symbolic link instead of a hard link.

<!-- req: R2.2 -->
### R2.2

Must allow symbolic links to directories, unlike hard links.

<!-- req: R2.3 -->
### R2.3

Must store the TARGET string as-is in the symlink, whether it is relative or absolute.

<!-- req: R2.4 -->
### R2.4

-r or --relative must create a symbolic link with a relative path from the link location to the target, computing the relative path automatically.

<!-- req: R3 -->
## R3 - Force, safety, and verbosity flags

<!-- req: R3.1 -->
### R3.1

-f or --force must remove existing destination files before creating the link.

<!-- req: R3.2 -->
### R3.2

-n or --no-dereference must treat a destination that is a symlink to a directory as a regular file, rather than following it.

<!-- req: R3.3 -->
### R3.3

-i or --interactive must prompt the user on stderr before removing an existing
destination. Prompt format: 'ln: replace 'DEST'? ' where DEST is the destination
path. Read one line from stdin. If the response starts with 'y' or 'Y', proceed
with removal and link creation. Any other response (including empty) means decline;
do not remove the destination and do not create the link. Do not retry on invalid
input. When stdin is not a terminal (detected via os.Stdin.Fd() isatty check),
treat as decline (do not prompt, do not remove). When -f and -i are both given,
the last flag on the command line wins, matching GNU ln behavior.

<!-- req: R3.4 -->
### R3.4

-v or --verbose must print the name of each link created to stdout.

<!-- req: R3.5 -->
### R3.5

-b must create a backup of each existing destination file before removal, using the default backup suffix '~'. --backup=METHOD must accept numbered, existing, simple, and none as backup methods.

<!-- req: R3.6 -->
### R3.6

-S SUFFIX or --suffix=SUFFIX must use SUFFIX instead of '~' for backup file names.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout, stderr, exit codes, and resulting filesystem state between the Go binary and gln via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: hard link creation, symbolic link creation (-s), force overwrite (-f), no-dereference (-n), verbose output (-v), backup creation (-b), multiple targets into a directory, relative symlinks (-r), and error cases for hard linking directories and existing destinations.

<!-- req: R4.3 -->
### R4.3

Tests must verify that created links point to the correct target and have the correct link type (hard or symbolic), matching gln behavior.

<!-- field: non_goals -->
## Non-goals

- cmd/ln does not implement -L or -P (logical/physical) dereference modes for following symlink chains on the target.
- cmd/ln does not implement -t DIRECTORY or -T (--no-target-directory) flags.
- cmd/ln does not read target names from stdin; all input comes from command-line arguments.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/ln file1 file2 creates a hard link, and both files share the same inode, matching gln.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/ln -s target linkname creates a symbolic link pointing to target, matching gln -s.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R4.2](#r42)

<!-- ac: AC3 -->
### AC3

go run ./cmd/ln -sf newtarget existing_link replaces the existing link, matching gln -sf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

go run ./cmd/ln -s -r /usr/bin/sort ./sort_link creates a relative symlink, matching gln -s -r.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gln passes for hard links, symlinks, -f, -n, -v, -b, multiple targets, -r, and error cases.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R1.4](#r14)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R3.5](#r35)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC6 -->
### AC6

cmd/ln compiles with no warnings under golangci-lint.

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
- [R3.5](#r35)
- [R3.6](#r36)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
