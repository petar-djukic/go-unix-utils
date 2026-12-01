---
id: srd067-split
title: "cmd/split: Split a File into Pieces"
---

<!-- field: problem -->
## Problem

Shell scripts and data pipelines use split to divide large files into smaller pieces by
line count, byte count, or number of chunks. The macOS BSD split differs from GNU split
in suffix handling, numeric suffixes, and additional splitting modes. The Go implementation
must match the Homebrew GNU reference binary (gsplit, installed by coreutils) in output
and exit codes for all supported flag combinations, verified by differential testing via
pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Split a file into pieces by line count (default mode).
- G2: Split a file by byte count or into a fixed number of chunks.
- G3: Support configurable output prefix and suffix options.
- G4: Verify functional parity against gsplit via differential testing.

<!-- req: R1 -->
## R1 - Default behavior and line-based splitting

<!-- req: R1.1 -->
### R1.1

When invoked with no options, must split the input into pieces of 1000 lines each, writing to files named xaa, xab, xac, etc.

<!-- req: R1.2 -->
### R1.2

When a PREFIX argument is given, must use PREFIX instead of 'x' as the output filename prefix.

<!-- req: R1.3 -->
### R1.3

-l N or --lines=N must split the input into pieces of N lines each.

<!-- req: R1.4 -->
### R1.4

When reading from stdin or when FILE is "-", must read from stdin.

<!-- req: R2 -->
## R2 - Byte-based and chunk-based splitting

<!-- req: R2.1 -->
### R2.1

-b N or --bytes=N must split the input into pieces of N bytes each. N may have a suffix (K, M, G, T, P, E, Z, Y for powers of 1024, or KB, MB, etc. for powers of 1000).

<!-- req: R2.2 -->
### R2.2

-C N or --line-bytes=N must split the input into pieces of at most N bytes each, breaking only at line boundaries. Lines longer than N bytes are written to their own piece.

<!-- req: R2.3 -->
### R2.3

-n CHUNKS or --number=CHUNKS must split the input into CHUNKS pieces of roughly equal size. Must support N (by bytes), l/N (by lines), and r/N (round-robin by lines) forms.

<!-- req: R2.4 -->
### R2.4

Must not split in more than one mode simultaneously; conflicting split options must produce an error and exit 1.

<!-- req: R3 -->
## R3 - Suffix control and additional options

<!-- req: R3.1 -->
### R3.1

-a N or --suffix-length=N must use suffixes of length N (default 2).

<!-- req: R3.2 -->
### R3.2

-d or --numeric-suffixes must use numeric suffixes (00, 01, 02, ...) instead of alphabetic.

<!-- req: R3.3 -->
### R3.3

--additional-suffix=SUFFIX must append SUFFIX to each output filename after the alphabetic or numeric suffix.

<!-- req: R3.4 -->
### R3.4

--filter=COMMAND must write each piece to the given shell COMMAND via a pipe, with the output filename available as $FILE in the command.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when the input is split successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when an invalid option, conflicting options, or write error occurs.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare output file contents and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: default 1000-line split, -l with custom line count, -b byte split with and without suffixes, -C line-bytes, -n chunk modes, -a suffix length, -d numeric suffixes, --additional-suffix, stdin input, custom prefix, and error cases (conflicting options, invalid counts).

<!-- field: non_goals -->
## Non-goals

- cmd/split does not implement --verbose output mode.
- cmd/split does not implement --elide-empty-files beyond what -n provides natively.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

seq 1 3000 | go run ./cmd/split produces xaa (lines 1-1000), xab (lines 1001-2000), xac (lines 2001-3000), matching gsplit.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/split -b 100 testfile produces pieces of 100 bytes each, matching gsplit.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R4.1](#r41)

<!-- ac: AC3 -->
### AC3

go run ./cmd/split -d -a 3 testfile chunk_ produces chunk_000, chunk_001, etc., matching gsplit.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC4 -->
### AC4

go run ./cmd/split -n 3 testfile produces 3 roughly equal pieces, matching gsplit.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)

<!-- ac: AC5 -->
### AC5

Differential test against gsplit passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/split compiles with no warnings under golangci-lint.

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
