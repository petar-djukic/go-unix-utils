---
id: srd015-basename
title: "cmd/basename: Strip Directory and Suffix from Filenames"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts extract filename components from paths using basename. The macOS BSD
basename differs from GNU basename in multi-argument support (-a flag) and NUL-delimited
output (-z flag). The Go implementation must match the Homebrew GNU reference binary
(gbasename, installed by coreutils) byte-for-byte on all flag combinations and edge
cases, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Strip the directory component from one or more file paths, outputting only the final path component.
- G2: Support optional suffix removal from the result.
- G3: Support multi-argument mode (-a) for processing multiple paths in a single invocation.
- G4: Support NUL-delimited output (-z) for safe handling of filenames containing newlines.

<!-- req: R1 -->
## R1 - Single-argument mode (default)

<!-- req: R1.1 -->
### R1.1

When invoked as 'basename NAME', must strip the longest prefix ending in '/' from NAME and print the result followed by a newline.

<!-- req: R1.2 -->
### R1.2

When invoked as 'basename NAME SUFFIX', must strip the directory prefix and then remove SUFFIX from the end of the result if it matches. SUFFIX is a literal string match, not a pattern.

<!-- req: R1.3 -->
### R1.3

Must strip trailing slashes from NAME before processing. Multiple consecutive trailing slashes are all removed.

<!-- req: R1.4 -->
### R1.4

When NAME consists entirely of slashes, must output '/'.

<!-- req: R1.5 -->
### R1.5

When NAME is an empty string, must output an empty line (newline only).

<!-- req: R2 -->
## R2 - Multi-argument mode (-a, --multiple)

<!-- req: R2.1 -->
### R2.1

-a or --multiple must enable processing of multiple NAME arguments. Each NAME is processed independently and the result is printed on a separate line.

<!-- req: R2.2 -->
### R2.2

-s SUFFIX or --suffix=SUFFIX must remove SUFFIX from each result and implies -a. When -s is given, the second positional argument is treated as a NAME, not a SUFFIX.

<!-- req: R2.3 -->
### R2.3

In multi-argument mode without -s, no suffix removal is performed on any argument.

<!-- req: R3 -->
## R3 - Output formatting and exit codes

<!-- req: R3.1 -->
### R3.1

Each result must be followed by a newline character, or by a NUL byte (0x00) if -z or --zero is given.

<!-- req: R3.2 -->
### R3.2

Must exit 0 on success.

<!-- req: R3.3 -->
### R3.3

Must exit 1 when called with an incorrect number of arguments in single-argument mode (zero arguments or more than two without -a).

<!-- req: R3.4 -->
### R3.4

Must print an error message to stderr when argument validation fails.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: simple path (dir/file), trailing slashes, root path (/), empty string, suffix removal, multi-argument mode (-a), suffix mode (-s), and NUL-delimited output (-z).

<!-- req: R4.3 -->
### R4.3

Tests must verify error output and exit code for invalid argument counts.

<!-- field: non_goals -->
## Non-goals

- cmd/basename does not implement pattern-based suffix removal (glob or regex); suffix is a literal string match.
- cmd/basename does not read from stdin; all input comes from command-line arguments.
- cmd/basename does not handle encoding; paths are treated as byte sequences with '/' as the separator.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/basename /usr/bin/sort produces 'sort', matching gbasename.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

go run ./cmd/basename include/stdio.h .h produces 'stdio', matching gbasename.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC3 -->
### AC3

go run ./cmd/basename -a /usr/bin/sort /usr/bin/cat produces 'sort' and 'cat' on separate lines, matching gbasename -a.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R3.3](#r33)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

go run ./cmd/basename -s .h include/stdio.h include/stdlib.h produces 'stdio' and 'stdlib' on separate lines.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R2.3](#r23)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gbasename passes for simple paths, trailing slashes, root, empty string, suffix removal, -a, -s, and -z modes.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC6 -->
### AC6

cmd/basename compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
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
