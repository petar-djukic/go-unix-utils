---
id: srd018-head
title: "cmd/head: Print the First Lines or Bytes of Files"
---

<!-- field: problem -->
## Problem

Scripts and interactive users use head to preview the beginning of files or to extract
a fixed number of lines from pipeline output. The macOS BSD head differs from GNU head
in byte-mode support, negative counts, and multi-file header formatting. The Go
implementation must match the Homebrew GNU reference binary (ghead, installed by
coreutils) byte-for-byte on all flag combinations and multi-file output, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the first N lines of each input file, defaulting to 10 lines.
- G2: Support byte-count mode (-c) as an alternative to line-count mode (-n).
- G3: Support negative counts that print all content except the last N lines or bytes.
- G4: Print filename headers when processing multiple files, with -q and -v to control header display.

<!-- req: R1 -->
## R1 - Line-count mode (default and -n)

<!-- req: R1.1 -->
### R1.1

When no flags are given, must print the first 10 lines of each input file.

<!-- req: R1.2 -->
### R1.2

-n NUM or --lines=NUM must print the first NUM lines. NUM must be a positive integer or a negative integer prefixed with '-'.

<!-- req: R1.3 -->
### R1.3

When NUM is prefixed with '-' (e.g., -n -5), must print all lines except the last NUM lines. This requires buffering the entire input to determine where to stop.

<!-- req: R1.4 -->
### R1.4

Must read from stdin when no file arguments are given or when a file argument is "-".

<!-- req: R1.5 -->
### R1.5

A line is terminated by a newline character. The last line of a file that does not end with a newline is still counted as a line.

<!-- req: R2 -->
## R2 - Byte-count mode (-c)

<!-- req: R2.1 -->
### R2.1

-c NUM or --bytes=NUM must print the first NUM bytes of each input. -c and -n are mutually exclusive; the last one given takes precedence.

<!-- req: R2.2 -->
### R2.2

When NUM is prefixed with '-' (e.g., -c -100), must print all bytes except the last NUM bytes.

<!-- req: R2.3 -->
### R2.3

NUM may use multiplier suffixes as defined by GNU coreutils. At minimum, must support b (512), K or KiB (1024), M or MiB (1048576), and G or GiB (1073741824).

<!-- req: R3 -->
## R3 - Multi-file output and headers

<!-- req: R3.1 -->
### R3.1

When multiple files are given, must precede each file's output with a header in the format '==> FILENAME <==' followed by a newline. A blank line separates each file's header from the previous file's output.

<!-- req: R3.2 -->
### R3.2

When a single file is given, must not print a header by default.

<!-- req: R3.3 -->
### R3.3

-q or --quiet or --silent must suppress all headers, even for multiple files.

<!-- req: R3.4 -->
### R3.4

-v or --verbose must print headers even for a single file.

<!-- req: R3.5 -->
### R3.5

When a named file cannot be opened, must print an error message to stderr and continue processing remaining files.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all input files are processed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input file cannot be opened or read. Must still process and output content for the files that were successfully read.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: default 10 lines, explicit -n count, -c byte count, negative counts (-n -5, -c -100), multi-file headers, -q (suppress headers), -v (force headers), stdin input, and error on non-existent file.

<!-- field: non_goals -->
## Non-goals

- cmd/head does not implement -z (zero-terminated lines using NUL delimiter). This flag adds complexity to the line-counting logic and is rarely used.
- cmd/head does not implement the full range of GNU multiplier suffixes (kB, MB, GB decimal variants). Only binary suffixes (K/KiB, M/MiB, G/GiB, b) are supported.
- cmd/head does not follow files or re-read on change; it reads each input once.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

seq 1 20 | go run ./cmd/head produces lines 1 through 10, matching ghead.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

seq 1 20 | go run ./cmd/head -n 5 produces lines 1 through 5, matching ghead.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R4.4](#r44)

<!-- ac: AC3 -->
### AC3

seq 1 20 | go run ./cmd/head -n -5 produces lines 1 through 15 (all but last 5), matching ghead.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R4.4](#r44)

<!-- ac: AC4 -->
### AC4

printf 'abcdefghij' | go run ./cmd/head -c 5 produces 'abcde', matching ghead.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R4.4](#r44)

<!-- ac: AC5 -->
### AC5

go run ./cmd/head file1.txt file2.txt prints headers '==> file1.txt <==' and '==> file2.txt <==' with correct content, matching ghead.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC6 -->
### AC6

Differential test against ghead passes for default, -n, -c, negative counts, multi-file, -q, -v, stdin, and error cases.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.3](#r33)
- [R3.4](#r34)
- [R3.5](#r35)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC7 -->
### AC7

cmd/head compiles with no warnings under golangci-lint.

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
- [R3.5](#r35)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sizeparse
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
