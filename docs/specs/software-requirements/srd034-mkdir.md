---
id: srd034-mkdir
title: "cmd/mkdir: Create Directories"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Build scripts, installers, and deployment pipelines create directory trees as a prerequisite
for writing files. The macOS BSD mkdir differs from GNU mkdir in long-option names and
fine-grained mode handling with -p. The Go implementation must match the Homebrew GNU
reference binary (gmkdir, installed by coreutils) byte-for-byte on all flag combinations
and edge cases, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Create one or more directories specified as command-line arguments.
- G2: Support recursive creation of intermediate parent directories with -p.
- G3: Support explicit permission mode setting with -m.

<!-- req: R1 -->
## R1 - Basic directory creation

<!-- req: R1.1 -->
### R1.1

Must create a single directory when invoked as 'mkdir DIR'.

<!-- req: R1.2 -->
### R1.2

Must create multiple directories when invoked with multiple DIR arguments, processing each independently.

<!-- req: R1.3 -->
### R1.3

Must exit with a non-zero status and print an error to stderr when a target directory already exists and -p is not given.

<!-- req: R1.4 -->
### R1.4

Must exit with a non-zero status and print an error to stderr when the parent of the target does not exist and -p is not given.

<!-- req: R2 -->
## R2 - Parent directory creation (-p, --parents)

<!-- req: R2.1 -->
### R2.1

-p or --parents must create intermediate parent directories as needed, similar to 'mkdir -p a/b/c' creating a, a/b, and a/b/c.

<!-- req: R2.2 -->
### R2.2

Must not report an error when the target directory already exists and -p is given.

<!-- req: R2.3 -->
### R2.3

Must not report an error when intermediate directories already exist and -p is given.

<!-- req: R3 -->
## R3 - Mode setting (-m, --mode)

<!-- req: R3.1 -->
### R3.1

-m MODE or --mode=MODE must set the file permission bits of the created directory to MODE, where MODE is an octal value or symbolic mode string.

<!-- req: R3.2 -->
### R3.2

When -m is not given, must create directories with default permissions (0777 modified by the process umask).

<!-- req: R3.3 -->
### R3.3

When -p is combined with -m, must apply the specified mode only to the final target directory; intermediate directories must be created with default permissions modified by umask.

<!-- req: R3.4 -->
### R3.4

-v or --verbose must print a message to stdout for each directory created.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout, stderr, and exit codes between the Go binary and gmkdir via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: single directory creation, multiple directory creation, -p with nested paths, -p on existing directory, -m with octal mode, -v verbose output, and error cases for missing parents and existing targets.

<!-- req: R4.3 -->
### R4.3

Tests must verify that permission bits match between the Go implementation and gmkdir for all -m and -p combinations.

<!-- field: non_goals -->
## Non-goals

- cmd/mkdir does not implement SELinux context options (-Z, --context).
- cmd/mkdir does not read directory names from stdin; all input comes from command-line arguments.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/mkdir testdir creates a directory named 'testdir', matching gmkdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/mkdir -p a/b/c creates the full directory chain a/b/c, matching gmkdir -p.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.3](#r33)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC3 -->
### AC3

go run ./cmd/mkdir -m 0755 testdir creates a directory with mode 0755, matching gmkdir -m 0755.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC4 -->
### AC4

go run ./cmd/mkdir existing_dir exits non-zero with an error message when existing_dir already exists, matching gmkdir.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R1.4](#r14)
- [R2.2](#r22)
- [R2.3](#r23)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gmkdir passes for single creation, multiple creation, -p, -m, -v, and error cases.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC6 -->
### AC6

cmd/mkdir compiles with no warnings under golangci-lint.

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
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
