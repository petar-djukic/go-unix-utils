---
id: srd016-dirname
title: "cmd/dirname: Strip Last Component from File Paths"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts extract directory components from paths using dirname. The macOS BSD
dirname processes only a single argument, while GNU dirname accepts multiple arguments
and supports NUL-delimited output. The Go implementation must match the Homebrew GNU
reference binary (gdirname, installed by coreutils) byte-for-byte on all argument
combinations and edge cases, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Strip the last component from one or more file paths, outputting the directory portion.
- G2: Handle edge cases (root, trailing slashes, no directory component) per POSIX and GNU behavior.
- G3: Support NUL-delimited output (-z) for safe handling of directory names containing newlines.

<!-- req: R1 -->
## R1 - Core path stripping behavior

<!-- req: R1.1 -->
### R1.1

Must strip trailing slashes from NAME, then remove the last component (everything after the final '/') and print the result.

<!-- req: R1.2 -->
### R1.2

When NAME contains no '/' after trailing-slash removal, must output '.' (the current directory).

<!-- req: R1.3 -->
### R1.3

When NAME is '/' or consists entirely of slashes, must output '/'.

<!-- req: R1.4 -->
### R1.4

Must strip trailing slashes from the result. If the result after stripping would be empty, output the root slash instead.

<!-- req: R1.5 -->
### R1.5

Must process multiple NAME arguments, printing one result per argument.

<!-- req: R2 -->
## R2 - Output formatting

<!-- req: R2.1 -->
### R2.1

Each result must be followed by a newline character, or by a NUL byte (0x00) if -z or --zero is given.

<!-- req: R2.2 -->
### R2.2

Results must be printed in the order the arguments are given, one per line.

<!-- req: R3 -->
## R3 - Exit codes and error handling

<!-- req: R3.1 -->
### R3.1

Must exit 0 on success.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when called with no arguments. Must print an error message to stderr.

<!-- req: R3.3 -->
### R3.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: simple path (dir/file), nested path (a/b/c), trailing slashes, root path (/), relative path with no directory (file.txt -> '.'), dot path (.), double-dot path (..), multiple arguments, and NUL-delimited output (-z).

<!-- req: R4.3 -->
### R4.3

Tests must verify error output and exit code when no arguments are given.

<!-- field: non_goals -->
## Non-goals

- cmd/dirname does not resolve symlinks or canonicalize paths; it operates on the string representation only.
- cmd/dirname does not read from stdin; all input comes from command-line arguments.
- cmd/dirname does not handle encoding; paths are treated as byte sequences with '/' as the separator.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/dirname /usr/bin/sort produces '/usr/bin', matching gdirname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

go run ./cmd/dirname stdio.h produces '.', matching gdirname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC3 -->
### AC3

go run ./cmd/dirname /usr/bin/ produces '/usr', matching gdirname (trailing slash stripped).

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC4 -->
### AC4

go run ./cmd/dirname / produces '/', matching gdirname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC5 -->
### AC5

go run ./cmd/dirname dir1/file dir2/file produces 'dir1' and 'dir2' on separate lines, matching gdirname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC6 -->
### AC6

Differential test against gdirname passes for simple paths, nested paths, trailing slashes, root, relative paths, dots, multiple arguments, and -z mode.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC7 -->
### AC7

cmd/dirname compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
