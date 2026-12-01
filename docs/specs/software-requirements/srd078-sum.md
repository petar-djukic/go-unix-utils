---
id: srd078-sum
title: "cmd/sum: Checksum and Count Blocks in a File"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS ships a BSD sum that differs from GNU sum in default algorithm and output format.
GNU sum supports two algorithms: BSD (default, -r) and System V (-s). The Go
implementation must match the Homebrew GNU reference binary (gsum, installed by
coreutils) byte-for-byte on all flag combinations, verified by differential testing
via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Compute a checksum and block count for files or stdin.
- G2: Support BSD (-r, default) and System V (-s) checksum algorithms.
- G3: Verify functional parity against gsum via differential testing.

<!-- req: R1 -->
## R1 - Default checksum computation

<!-- req: R1.1 -->
### R1.1

Must compute the BSD checksum (16-bit rotating checksum) of each named file by default and print "CHECKSUM BLOCKS FILENAME". Block size is 1024 bytes.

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
## R2 - Algorithm selection

<!-- req: R2.1 -->
### R2.1

-r selects the BSD checksum algorithm (default). The checksum is a 16-bit rotating checksum, block size 1024 bytes.

<!-- req: R2.2 -->
### R2.2

-s selects the System V checksum algorithm. The checksum is a 16-bit sum of all bytes, block size 512 bytes. Output format is "CHECKSUM BLOCKS FILENAME".

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all files are processed successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when any file cannot be opened.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/sum does not implement any modern hash algorithms; use sha256sum or cksum --algorithm for that.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

sum on a known file produces the correct BSD checksum and block count, matching gsum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

sum -s on a file produces the System V checksum and block count, matching gsum -s.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

Differential test against gsum passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC4 -->
### AC4

cmd/sum compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
