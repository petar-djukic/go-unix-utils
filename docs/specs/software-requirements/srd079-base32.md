---
id: srd079-base32
title: "cmd/base32: Base32 Encode and Decode"
---

<!-- field: problem -->
## Problem

macOS does not ship base32. Scripts that encode or decode Base32 data using the GNU
base32 format must use the Homebrew reference binary. The Go implementation must match
the Homebrew GNU reference binary (gbase32, installed by coreutils) byte-for-byte on
all flag combinations, using encoding/base32 from the Go standard library, verified
by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Encode stdin or file contents to Base32 and write to stdout.
- G2: Decode Base32-encoded input back to binary with --decode (-d).
- G3: Support line wrapping control with --wrap (-w).
- G4: Verify functional parity against gbase32 via differential testing.

<!-- req: R1 -->
## R1 - Encoding

<!-- req: R1.1 -->
### R1.1

Must read from FILE or stdin (when no file or "-" is given) and encode the input using RFC 4648 Base32, writing the result to stdout.

<!-- req: R1.2 -->
### R1.2

Must wrap encoded output at 76 characters per line by default.

<!-- req: R1.3 -->
### R1.3

-w COLS or --wrap=COLS must set the wrap column. -w 0 disables wrapping (single line output).

<!-- req: R1.4 -->
### R1.4

Must exit 1 when a named file cannot be opened, printing an error to stderr.

<!-- req: R2 -->
## R2 - Decoding

<!-- req: R2.1 -->
### R2.1

-d or --decode must decode Base32 input from FILE or stdin and write the binary result to stdout.

<!-- req: R2.2 -->
### R2.2

Must ignore whitespace (newlines, spaces) in the input during decoding.

<!-- req: R2.3 -->
### R2.3

-i or --ignore-garbage must ignore non-alphabet characters in the input during decoding.

<!-- req: R2.4 -->
### R2.4

Must exit 1 with an error to stderr when the input contains invalid Base32 characters (without --ignore-garbage).

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 on successful encoding or decoding.

<!-- req: R3.2 -->
### R3.2

Must exit 1 on any error (invalid input, missing file, invalid option).

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/base32 does not implement Base32hex (extended hex alphabet).
- cmd/base32 does not implement Base64; use base64 for that.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo hello | base32 produces Base32 encoded output matching gbase32.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

echo NBSWY3DP | base32 -d produces 'hello', matching gbase32 -d.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

Differential test against gbase32 passes for all required test cases.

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

<!-- ac: AC4 -->
### AC4

cmd/base32 compiles with no warnings under golangci-lint.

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

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/encutil
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
