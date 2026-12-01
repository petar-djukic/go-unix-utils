---
id: srd029-comm
title: "cmd/comm: Compare Two Sorted Files Line by Line"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD comm lacks the --nocheck-order and --output-delimiter flags present in GNU
comm. Scripts that compare sorted file pairs for set-intersection or set-difference
operations depend on GNU comm behavior. The Go implementation must match the Homebrew
GNU reference binary (gcomm, installed by coreutils) byte-for-byte on all flag
combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Read two sorted files and produce three-column output showing lines unique to file 1, unique to file 2, and common to both, matching GNU comm behavior.
- G2: Support -1, -2, and -3 flags to suppress individual output columns.
- G3: Support --check-order and --nocheck-order to control whether input ordering is validated.
- G4: Support --output-delimiter to configure the column separator.

<!-- req: R1 -->
## R1 - Three-column comparison output

<!-- req: R1.1 -->
### R1.1

Must read file1 and file2 simultaneously, line by line. Lines present only in file1 are written in column 1 (no indentation). Lines present only in file2 are written in column 2 (one tab indent). Lines present in both are written in column 3 (two tabs indent).

<!-- req: R1.2 -->
### R1.2

Must process files in sorted order; when a line from file1 is lexicographically less than the current file2 line, it is a column-1 line. When file2's line is less, it is a column-2 line. Equal lines go to column 3.

<!-- req: R1.3 -->
### R1.3

When one file is exhausted, all remaining lines from the other file go to the appropriate column (column 1 if file1 has lines left, column 2 if file2 has lines left).

<!-- req: R1.4 -->
### R1.4

Comparison is byte-for-byte with LC_ALL=C (no locale collation). An optional newline at the end of the last line does not affect comparison.

<!-- req: R2 -->
## R2 - Column suppression flags (-1, -2, -3)

<!-- req: R2.1 -->
### R2.1

-1 must suppress column 1 (lines unique to file1). The remaining columns shift left in indentation.

<!-- req: R2.2 -->
### R2.2

-2 must suppress column 2 (lines unique to file2). The remaining columns shift left accordingly.

<!-- req: R2.3 -->
### R2.3

-3 must suppress column 3 (lines common to both files). Combining -1 -2 -3 produces no output.

<!-- req: R2.4 -->
### R2.4

When a column is suppressed, the tab indentation for remaining columns adjusts so that the leftmost output column has no leading tab.

<!-- req: R3 -->
## R3 - Order checking and output delimiter

<!-- req: R3.1 -->
### R3.1

By default, comm checks that input files are sorted. When a line is encountered that is less than the previous line in the same file, comm prints a warning to stderr and continues.

<!-- req: R3.2 -->
### R3.2

--check-order makes the ordering check fatal; comm exits non-zero if input is not sorted.

<!-- req: R3.3 -->
### R3.3

--nocheck-order disables the sorting check entirely; no warning is printed even if input is out of order.

<!-- req: R3.4 -->
### R3.4

--output-delimiter=STRING replaces the default tab character as the column separator. All column indentation levels use STRING instead of a tab.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all inputs are processed successfully and no order violations occur.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input file cannot be opened, printing the error to stderr.

<!-- req: R4.3 -->
### R4.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R4.4 -->
### R4.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/comm does not sort its inputs; both files must already be sorted before invocation.
- cmd/comm does not implement locale-aware collation; comparison is byte-for-byte under LC_ALL=C.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

comm on file1='a\nb\nc\n' and file2='b\nc\nd\n' produces the three-column output with 'a' in col1, 'd' in col2, and 'b','c' in col3, matching gcomm.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

comm -12 on the same files produces only 'b\nc\n' (common lines), matching gcomm -12.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC3 -->
### AC3

comm -3 on the same files produces 'a\n\td\n' (unique lines), matching gcomm -3.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

comm --output-delimiter=| uses | instead of tab for column separation, matching gcomm.

<!-- field: traces -->
#### Traces

- [R3.4](#r34)

<!-- ac: AC5 -->
### AC5

Differential test against gcomm passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

cmd/comm compiles with no warnings under golangci-lint.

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
