---
id: srd026-cut
title: "cmd/cut: Remove Sections from Lines"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD cut lacks the --complement and --output-delimiter flags present in GNU cut.
Scripts that invert field selections or use a different output delimiter depend on GNU
behavior. The Go implementation must match the Homebrew GNU reference binary (gcut,
installed by coreutils) byte-for-byte on all flag combinations, verified by differential
testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Extract selected byte ranges, character ranges, or delimited fields from each line of input, matching GNU cut behavior.
- G2: Support -b (bytes), -c (characters), and -f (fields) selection modes with range lists.
- G3: Support -d to configure the field delimiter and --output-delimiter to control the separator in the output.
- G4: Support --complement to invert the selection (output what was not selected).

<!-- req: R1 -->
## R1 - Byte and character selection (-b, -c)

<!-- req: R1.1 -->
### R1.1

-b LIST must extract the specified byte positions from each line. LIST is a comma-separated list of ranges; each range is N, N-M, N- (from N to end), or -M (from start to M). Bytes are 1-indexed.

<!-- req: R1.2 -->
### R1.2

-c LIST must extract the specified character positions. Under LC_ALL=C, -c and -b are equivalent (one byte per character). The flag is provided for compatibility.

<!-- req: R1.3 -->
### R1.3

With -b or -c, newline characters are not counted as part of the line; they are passed through to terminate each output line.

<!-- req: R1.4 -->
### R1.4

Lines shorter than the selected range produce no bytes for the out-of-range positions; only the bytes that exist are output.

<!-- req: R2 -->
## R2 - Field selection (-f, -d, -s)

<!-- req: R2.1 -->
### R2.1

-f LIST must extract the specified fields from each line, where fields are delimited by the character given with -d (default tab). LIST uses the same range syntax as -b.

<!-- req: R2.2 -->
### R2.2

-d DELIM must set the input field delimiter to the single character DELIM. The delimiter must be exactly one byte. When the output delimiter is not explicitly set with --output-delimiter, the input delimiter is also used as the output delimiter.

<!-- req: R2.3 -->
### R2.3

-s must suppress lines that do not contain the delimiter. Without -s, lines with no delimiter are printed unchanged.

<!-- req: R2.4 -->
### R2.4

--output-delimiter STRING must use STRING as the separator between selected output fields, replacing the default (which is the input delimiter).

<!-- req: R3 -->
## R3 - Complement mode (--complement)

<!-- req: R3.1 -->
### R3.1

--complement must invert the selection; the output contains the bytes, characters, or fields NOT specified by the range list.

<!-- req: R3.2 -->
### R3.2

--complement is compatible with -b, -c, and -f. It is not compatible with -s.

<!-- req: R3.3 -->
### R3.3

With --complement and -f, fields not in the list are output in their original order, separated by the output delimiter.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input file cannot be opened, printing the error to stderr. Processing continues for remaining files.

<!-- req: R4.3 -->
### R4.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R4.4 -->
### R4.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/cut does not support multi-byte delimiters; -d accepts exactly one byte.
- cmd/cut does not implement locale-aware multi-byte character cutting for -c; LC_ALL=C is assumed.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a:b:c\n' | cut -d: -f2 produces 'b\n', matching gcut -d: -f2.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC2 -->
### AC2

printf 'abcdef\n' | cut -b2-4 produces 'bcd\n', matching gcut -b2-4.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC3 -->
### AC3

printf 'a:b:c\n' | cut -d: -f1,3 produces 'a:c\n', matching gcut -d: -f1,3.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC4 -->
### AC4

printf 'a:b:c\n' | cut -d: -f2 --complement produces 'a:c\n', matching gcut --complement.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- ac: AC5 -->
### AC5

printf 'no-delimiter\n' | cut -d: -f2 -s produces empty output, matching gcut -s.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.2](#r32)

<!-- ac: AC6 -->
### AC6

Differential test against gcut passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC7 -->
### AC7

cmd/cut compiles with no warnings under golangci-lint.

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
