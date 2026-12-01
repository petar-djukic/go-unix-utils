---
id: srd021-tac
title: "cmd/tac: Concatenate and Print Files in Reverse"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

tac is the reverse of cat: it prints lines of its input in reverse order. macOS does not
ship a native tac equivalent; scripts that use tac depend on the Homebrew GNU binary
(gtac, installed by coreutils). The Go implementation must match gtac byte-for-byte on
all flag and input combinations, including custom separators and binary input, verified
by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Read each file (or stdin) and write its records in reverse order, matching GNU tac behavior.
- G2: Support custom record separators via -s, enabling reversal on boundaries other than newlines.
- G3: Support -b to position the separator before the record rather than after it.
- G4: Support -r to interpret the separator as a regular expression.

<!-- req: R1 -->
## R1 - Core reversal behavior

<!-- req: R1.1 -->
### R1.1

Must read the entire input into memory, split it into records on the separator (default newline), and write the records in reverse order to stdout.

<!-- req: R1.2 -->
### R1.2

Must treat a trailing separator at the end of input as the terminator of the last record, not as a separator before an empty record. This matches gtac behavior where "a\nb\n" reversed produces "b\na\n" not "\nb\na".

<!-- req: R1.3 -->
### R1.3

Must read from stdin when no file arguments are given, or when "-" appears as a filename.

<!-- req: R1.4 -->
### R1.4

When multiple files are given, must process each file independently and write them in argument order (each file's records reversed, files not merged before reversal).

<!-- req: R2 -->
## R2 - Separator options (-s, -b, -r)

<!-- req: R2.1 -->
### R2.1

-s SEP must use SEP as the record separator instead of newline. SEP may be any string.

<!-- req: R2.2 -->
### R2.2

By default the separator follows each record. -b must place the separator before each record instead of after it.

<!-- req: R2.3 -->
### R2.3

-r must interpret the -s SEP argument as a regular expression (Go regexp syntax). Each match of the pattern becomes a record boundary.

<!-- req: R2.4 -->
### R2.4

When -s and -r are combined, the separator is a regex; records are the text between consecutive matches.

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when any input file cannot be opened or read, printing the error to stderr. Processing continues for remaining files.

<!-- req: R3.3 -->
### R3.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R3.4 -->
### R3.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare Go tac output against gtac byte-for-byte via pkg/testutils.RunDiffTests.

<!-- req: R4.2 -->
### R4.2

Tests must cover: single-file reversal, stdin reversal, multi-file reversal, -s with a custom separator, -b flag, and a file with no trailing newline.

<!-- req: R4.3 -->
### R4.3

Tests must use LC_ALL=C to eliminate locale-dependent divergence.

<!-- field: non_goals -->
## Non-goals

- cmd/tac does not implement the block-level backward seek optimization from the C source; it buffers the full input in memory.
- cmd/tac does not support files too large to fit in memory; it accumulates all input before producing output.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a\nb\nc\n' | tac produces 'c\nb\na\n', matching gtac byte-for-byte.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

printf 'a\nb\nc' | tac produces 'c\nb\na' (no trailing newline), matching gtac.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC3 -->
### AC3

tac -s : on 'a:b:c:' produces 'c:b:a:', matching gtac -s :.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

tac -b -s : on ':a:b:c' produces ':c:b:a', matching gtac -b -s :.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gtac passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC6 -->
### AC6

cmd/tac compiles with no warnings under golangci-lint.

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
