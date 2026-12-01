---
id: srd019-seq
title: "cmd/seq: Print a Sequence of Numbers"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and pipelines use seq to generate number sequences for loop iteration,
test data generation, and formatted output. The macOS BSD system does not include seq
(it is a GNU extension). The Go implementation must match the Homebrew GNU reference
binary (gseq, installed by coreutils) byte-for-byte on all argument forms and formatting
options, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print a sequence of numbers from FIRST to LAST with a configurable STEP, one per line.
- G2: Support printf-style format strings (-f) for controlling number output format.
- G3: Support equal-width padding (-w) that zero-pads numbers to the width of the widest endpoint.
- G4: Support custom separators (-s) between numbers.

<!-- req: R1 -->
## R1 - Argument forms and sequence generation

<!-- req: R1.1 -->
### R1.1

Must support three argument forms: 'seq LAST' (FIRST=1, STEP=1), 'seq FIRST LAST' (STEP=1), and 'seq FIRST STEP LAST'. All three arguments are interpreted as floating-point numbers.

<!-- req: R1.2 -->
### R1.2

Must generate numbers starting at FIRST, incrementing by STEP, and stopping when the next number would exceed LAST (for positive STEP) or fall below LAST (for negative STEP).

<!-- req: R1.3 -->
### R1.3

When FIRST equals LAST, must print exactly one number (FIRST).

<!-- req: R1.4 -->
### R1.4

When STEP is positive and FIRST is greater than LAST, must produce no output and exit 0. When STEP is negative and FIRST is less than LAST, must produce no output and exit 0.

<!-- req: R1.5 -->
### R1.5

STEP must not be zero. Must exit 1 with an error message when STEP is zero.

<!-- req: R2 -->
## R2 - Output formatting

<!-- req: R2.1 -->
### R2.1

By default, must separate each number with a newline character. The last number must also be followed by a newline.

<!-- req: R2.2 -->
### R2.2

-s STRING or --separator=STRING must use STRING as the separator between numbers instead of newline. A trailing newline is still printed after the last number.

<!-- req: R2.3 -->
### R2.3

The default format for integer sequences (all arguments are integers with no decimal point) must produce integers with no decimal point. The default format for floating-point sequences must use the minimum precision needed to represent the values exactly, matching the precision of the input arguments.

<!-- req: R2.4 -->
### R2.4

Must handle large integers exactly up to 2^53. Beyond that range, floating-point approximation is acceptable.

<!-- req: R3 -->
## R3 - Format string (-f) and equal-width (-w)

<!-- req: R3.1 -->
### R3.1

-f FORMAT or --format=FORMAT must apply a printf-style format string to each number. FORMAT must contain exactly one floating-point conversion specifier from the set: %a, %e, %f, %g, %A, %E, %F, %G. The specifier may include flags (-+#0 and space), width, and precision fields.

<!-- req: R3.2 -->
### R3.2

Must exit 1 with an error message when the format string contains no conversion specifier, contains more than one conversion specifier, or contains an invalid specifier (not in the allowed set).

<!-- req: R3.3 -->
### R3.3

-w or --equal-width must pad each number with leading zeros so that all numbers in the sequence have the same width. The width is determined by the widest of FIRST and LAST (formatted with the default format).

<!-- req: R3.4 -->
### R3.4

-f and -w are mutually exclusive in effect. When -f is given, -w is ignored (the format string controls the output width). When only -w is given, the default format is used with zero-padding.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 on success, including when the sequence is empty (FIRST > LAST with positive STEP).

<!-- req: R4.2 -->
### R4.2

Must exit 1 on error: zero STEP, invalid format string, non-numeric arguments, or NaN arguments.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: single argument (seq 5), two arguments (seq 2 5), three arguments (seq 1 2 10), descending sequence (seq 5 -1 1), floating-point sequence (seq 0.1 0.1 0.5), equal-width (seq -w 8 12), custom separator (seq -s ', ' 1 5), format string (seq -f '%.2f' 1 3), empty sequence, zero step error, and invalid format error.

<!-- field: non_goals -->
## Non-goals

- cmd/seq does not implement hexadecimal integer output; use -f '%a' for hex floating-point.
- cmd/seq does not implement infinity (inf) as an endpoint; the sequence must be bounded.
- cmd/seq does not read from stdin; all input comes from command-line arguments.
- cmd/seq does not implement locale-aware decimal separators; output always uses '.' as the decimal point.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/seq 5 produces lines 1 through 5, matching gseq 5.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

go run ./cmd/seq 2 5 produces lines 2 through 5, matching gseq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC3 -->
### AC3

go run ./cmd/seq 1 2 10 produces 1, 3, 5, 7, 9, matching gseq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC4 -->
### AC4

go run ./cmd/seq 5 -1 1 produces 5, 4, 3, 2, 1 (descending), matching gseq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC5 -->
### AC5

go run ./cmd/seq -w 8 12 produces 08, 09, 10, 11, 12 (zero-padded), matching gseq.

<!-- field: traces -->
#### Traces

- [R3.3](#r33)
- [R3.4](#r34)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

go run ./cmd/seq -f '%.2f' 1 3 produces 1.00, 2.00, 3.00, matching gseq.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.4](#r34)
- [R4.4](#r44)

<!-- ac: AC7 -->
### AC7

go run ./cmd/seq -s ', ' 1 3 produces '1, 2, 3' on a single line followed by a newline, matching gseq.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R4.4](#r44)

<!-- ac: AC8 -->
### AC8

Differential test against gseq passes for all argument forms, -w, -f, -s, descending, floating-point, and error cases.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC9 -->
### AC9

cmd/seq compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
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
