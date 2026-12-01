---
id: srd076-b2sum
title: "cmd/b2sum: Compute and Check BLAKE2 Message Digests"
---

<!-- field: problem -->
## Problem

macOS does not ship b2sum. Scripts that generate or verify BLAKE2 checksums using
the GNU b2sum format must use the Homebrew reference binary. The Go implementation
must match the Homebrew GNU reference binary (gb2sum, installed by coreutils)
byte-for-byte on all flag combinations, using golang.org/x/crypto/blake2b, verified
by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Compute BLAKE2b digests for one or more files or stdin and print them in GNU format, matching gb2sum behavior.
- G2: Support --check (-c) to verify a checksum file and report mismatches.
- G3: Support --binary (-b), --text (-t), --tag output format, and --length for variable digest length.

<!-- req: R1 -->
## R1 - Digest computation

<!-- req: R1.1 -->
### R1.1

Must compute the BLAKE2b-512 digest of each named file and write one line per file in the format "HASH  FILENAME" (text mode) or "HASH *FILENAME" (binary mode). The default is text mode.

<!-- req: R1.2 -->
### R1.2

Must read from stdin and print "HASH  -" when no file arguments are given or when "-" is provided as a filename.

<!-- req: R1.3 -->
### R1.3

--tag must use BSD-style output format "BLAKE2b (FILENAME) = HASH". When --length is specified, the tag name must include the bit length (e.g., "BLAKE2b-256").

<!-- req: R1.4 -->
### R1.4

Must exit 1 when any named file cannot be opened, printing an error to stderr, and continue processing remaining files.

<!-- req: R2 -->
## R2 - Checksum verification (--check, -c)

<!-- req: R2.1 -->
### R2.1

--check FILE must read FILE, parse each line (GNU or BSD tag format), recompute the BLAKE2b digest, and compare to the stored hash.

<!-- req: R2.2 -->
### R2.2

Must print "FILENAME: OK" or "FILENAME: FAILED" for each entry. Must exit 1 if any check fails.

<!-- req: R2.3 -->
### R2.3

--warn prints a warning for each malformed line. --quiet suppresses OK lines. --status suppresses all output.

<!-- req: R3 -->
## R3 - Output format and digest length

<!-- req: R3.1 -->
### R3.1

-b marks input as binary; output uses "HASH *FILENAME". -t (default) uses "HASH  FILENAME".

<!-- req: R3.2 -->
### R3.2

--tag produces BSD tag format regardless of -b/-t.

<!-- req: R3.3 -->
### R3.3

--length=N sets the digest length in bits. N must be a positive multiple of 8 and at most 512. Default is 512. Must exit 1 with an error message if N is invalid.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all files are processed and all verified digests match.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any file cannot be opened, any digest fails, or the checksum file is unreadable.

<!-- req: R4.3 -->
### R4.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/b2sum does not implement BLAKE2s; it computes BLAKE2b only.
- cmd/b2sum does not implement keyed hashing or BLAKE2 MAC mode.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

b2sum on a known file produces the correct BLAKE2b-512 hash in GNU format, matching gb2sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

b2sum --check on a valid checksum file exits 0 and prints 'FILENAME: OK' for each entry.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC3 -->
### AC3

b2sum --check on a file with a mismatch exits 1 and prints 'FILENAME: FAILED'.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC4 -->
### AC4

b2sum --length=256 produces a 64-character hex digest, matching gb2sum --length=256.

<!-- field: traces -->
#### Traces

- [R3.3](#r33)

<!-- ac: AC5 -->
### AC5

Differential test against gb2sum passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

cmd/b2sum compiles with no warnings under golangci-lint.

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
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/hashutil
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
