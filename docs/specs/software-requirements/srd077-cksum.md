---
id: srd077-cksum
title: "cmd/cksum: Print CRC Checksum and Byte Count"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS ships a BSD cksum that differs from GNU cksum in algorithm selection and output
format options. GNU cksum supports CRC-32 (POSIX default), as well as modern hash
algorithms via --algorithm. The Go implementation must match the Homebrew GNU reference
binary (gcksum, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Compute CRC-32 checksums and byte counts for files or stdin in POSIX format.
- G2: Support --algorithm flag for alternate digest algorithms (sm3, blake2b, sha1, sha224, sha256, sha384, sha512).
- G3: Support --untagged and --raw output format control.
- G4: Verify functional parity against gcksum via differential testing.

<!-- req: R1 -->
## R1 - Default CRC checksum

<!-- req: R1.1 -->
### R1.1

Must compute the POSIX CRC-32 checksum of each named file and print one line per file in the format "CHECKSUM BYTES FILENAME".

<!-- req: R1.2 -->
### R1.2

Must read from stdin when no file arguments are given. Stdin output omits the filename.

<!-- req: R1.3 -->
### R1.3

Must process multiple files in argument order, printing one line per file.

<!-- req: R1.4 -->
### R1.4

Must exit 1 when any named file cannot be opened, printing an error to stderr, and continue processing remaining files.

<!-- req: R2 -->
## R2 - Algorithm selection and output format

<!-- req: R2.1 -->
### R2.1

--algorithm=ALG selects the digest algorithm. Supported values: crc (default), sm3, blake2b, sha1, sha224, sha256, sha384, sha512. Non-CRC algorithms produce tagged output by default (e.g., 'SHA256 (file) = HASH').

<!-- req: R2.2 -->
### R2.2

--untagged produces traditional GNU hash output ('HASH  FILENAME') instead of tagged BSD format when used with non-CRC algorithms.

<!-- req: R2.3 -->
### R2.3

--raw outputs the raw binary digest instead of hex-encoded text. Only valid with non-CRC algorithms.

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all files are processed successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when any file cannot be opened or an invalid algorithm is specified.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/cksum does not implement --check mode for CRC verification (GNU cksum supports --check only for non-CRC algorithms).
- cmd/cksum does not implement --base64 encoding.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cksum on a known file produces the correct CRC checksum and byte count, matching gcksum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

cksum --algorithm=sha256 on a file produces tagged SHA-256 output, matching gcksum --algorithm=sha256.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

Differential test against gcksum passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

cmd/cksum compiles with no warnings under golangci-lint.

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
