---
id: srd072-od
title: "cmd/od: Octal and Other Format Dump"
---

<!-- field: problem -->
## Problem

Shell scripts and debugging workflows use od to display file contents in octal, hexadecimal,
decimal, or character formats. The macOS BSD od differs from GNU od in default output format,
address radix options, and type specification syntax. The Go implementation must match the
Homebrew GNU reference binary (god, installed by coreutils) in output and exit codes for
all supported flag combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Dump file contents in configurable numeric and character formats.
- G2: Support address radix control, byte range selection, and multiple type specifiers.
- G3: Support traditional and POSIX-style invocations.
- G4: Verify functional parity against god via differential testing.

<!-- req: R1 -->
## R1 - Default behavior and type specifiers

<!-- req: R1.1 -->
### R1.1

When invoked with no type options, must display input in the default format: octal 2-byte words (equivalent to -t o2), with an octal address offset in the left column.

<!-- req: R1.2 -->
### R1.2

-t TYPE or --format=TYPE must display input in the given format. TYPE consists of a format letter (a for named characters, c for C-style characters, d for signed decimal, f for floating point, o for octal, u for unsigned decimal, x for hexadecimal) optionally followed by a size in bytes.

<!-- req: R1.3 -->
### R1.3

Multiple -t options may be given; each produces an additional line of output per input block.

<!-- req: R1.4 -->
### R1.4

Must read from FILE arguments in order, or from stdin when no file is given or "-" is specified.

<!-- req: R2 -->
## R2 - Address format and byte range

<!-- req: R2.1 -->
### R2.1

-A RADIX or --address-radix=RADIX must set the address offset format. RADIX is d (decimal), o (octal), x (hexadecimal), or n (no addresses).

<!-- req: R2.2 -->
### R2.2

-j BYTES or --skip-bytes=BYTES must skip BYTES input bytes before formatting. BYTES may have a multiplier suffix (b for 512, k for 1024, m for 1048576).

<!-- req: R2.3 -->
### R2.3

-N BYTES or --read-bytes=BYTES must format at most BYTES input bytes.

<!-- req: R2.4 -->
### R2.4

Must display a final line containing only the address of the byte past the last byte read (the file size offset).

<!-- req: R3 -->
## R3 - Output width and traditional options

<!-- req: R3.1 -->
### R3.1

-w[N] or --width[=N] must set the number of input bytes per output line (default 16). When -w is given without a value, must use 32.

<!-- req: R3.2 -->
### R3.2

Must support traditional short options as aliases for type specifiers. -b is equivalent to -t o1, -c is -t c, -d is -t u2, -o is -t o2, -s is -t d2, -x is -t x2.

<!-- req: R3.3 -->
### R3.3

Duplicate bytes in multi-line output must be replaced with '*' on a line by itself to indicate repetition, matching GNU od behavior.

<!-- req: R3.4 -->
### R3.4

-v or --output-duplicates must print all input data, disabling the '*' duplicate suppression.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when the dump completes successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when an invalid option is given or a file cannot be opened.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: default octal dump, -t with each format letter (a, c, d, f, o, u, x) and size variants, -A address radix modes, -j skip bytes, -N read bytes, -w output width, -v output duplicates, traditional short options (-b, -c, -d, -o, -s, -x), multiple -t options, duplicate suppression with '*', stdin input, multi-file input, and error cases (invalid type, missing file).

<!-- field: non_goals -->
## Non-goals

- cmd/od does not implement --strings (-S) string extraction mode.
- cmd/od does not implement --endian for byte-order control beyond native order.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf '\x01\x02\x03\x04' | go run ./cmd/od produces octal dump output matching god.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.4](#r14)
- [R2.4](#r24)

<!-- ac: AC2 -->
### AC2

printf 'hello' | go run ./cmd/od -A x -t x1 produces hex dump with hex addresses, matching god.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

printf 'hello world' | go run ./cmd/od -j 6 -N 5 -t c dumps only 'world', matching god.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- ac: AC4 -->
### AC4

go run ./cmd/od -t x1 -t c testfile produces two format lines per block, matching god.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC5 -->
### AC5

Differential test against god passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/od compiles with no warnings under golangci-lint.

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

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sizeparse
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
