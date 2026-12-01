---
id: srd081-basenc
title: "cmd/basenc: Encode and Decode with Multiple Alphabets"
---

<!-- field: problem -->
## Problem

GNU basenc is a generalized encoding utility that supports multiple encoding schemes
beyond base32 and base64. macOS does not ship basenc. The Go implementation must match
the Homebrew GNU reference binary (gbasenc, installed by coreutils) byte-for-byte on
all flag combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Encode or decode data using a selectable encoding scheme.
- G2: Support Base64, Base64URL, Base32, Base32hex, Base16, and Z85 encodings.
- G3: Support line wrapping and garbage ignoring like base32/base64.
- G4: Verify functional parity against gbasenc via differential testing.

<!-- req: R1 -->
## R1 - Encoding schemes

<!-- req: R1.1 -->
### R1.1

--base64 must encode/decode using RFC 4648 Base64 (same as base64 utility).

<!-- req: R1.2 -->
### R1.2

--base64url must encode/decode using RFC 4648 Base64 with URL-safe alphabet (+ and / replaced by - and _).

<!-- req: R1.3 -->
### R1.3

--base32 must encode/decode using RFC 4648 Base32 (same as base32 utility).

<!-- req: R1.4 -->
### R1.4

--base32hex must encode/decode using RFC 4648 Base32 with extended hex alphabet.

<!-- req: R2 -->
## R2 - Additional encodings and options

<!-- req: R2.1 -->
### R2.1

--base16 must encode/decode using hexadecimal (Base16). Output is uppercase hex characters.

<!-- req: R2.2 -->
### R2.2

--z85 must encode/decode using ZeroMQ Z85 encoding. Input length must be a multiple of 4 bytes for encoding.

<!-- req: R2.3 -->
### R2.3

-d or --decode must decode the input using the selected encoding scheme.

<!-- req: R2.4 -->
### R2.4

-w COLS or --wrap=COLS must set the wrap column (default 76). -w 0 disables wrapping.

<!-- req: R3 -->
## R3 - Input handling and error cases

<!-- req: R3.1 -->
### R3.1

-i or --ignore-garbage must ignore non-alphabet characters during decoding.

<!-- req: R3.2 -->
### R3.2

Must read from FILE or stdin (when no file or "-" is given).

<!-- req: R3.3 -->
### R3.3

Must exit 1 when no encoding scheme is specified, when the file cannot be opened, or when decode input is invalid.

<!-- req: R3.4 -->
### R3.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/basenc does not implement Base2 (binary) encoding.
- cmd/basenc does not implement custom alphabet specification.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo hello | basenc --base64 produces Base64 encoded output matching gbasenc --base64.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.4](#r24)

<!-- ac: AC2 -->
### AC2

echo hello | basenc --base16 produces hex output matching gbasenc --base16.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

basenc --base64url encodes with URL-safe alphabet, matching gbasenc --base64url.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC4 -->
### AC4

Differential test against gbasenc passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- ac: AC5 -->
### AC5

cmd/basenc compiles with no warnings under golangci-lint.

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

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/encutil
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
