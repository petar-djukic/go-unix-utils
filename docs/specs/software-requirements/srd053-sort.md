---
id: srd053-sort
title: "cmd/sort: Sort Lines of Text Files"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Sort is a foundational text processing utility used in virtually every Unix pipeline
that requires ordered data. The macOS BSD sort differs from GNU sort in collation
behavior, numeric parsing, and key field syntax. The Go implementation must match the
Homebrew GNU reference binary (gsort, installed by coreutils) byte-for-byte on all
flag combinations, verified by differential testing via pkg/testutils. All tests use
LC_ALL=C to eliminate locale-dependent divergence.

<!-- field: goals -->
## Goals

- G1: Sort input lines lexicographically by default, with configurable key fields and ordering.
- G2: Support numeric, human-numeric, month, version, and random sort modes.
- G3: Support field-based sorting with key specifications (-k) and field separators (-t).
- G4: Verify functional parity against gsort via differential testing.

<!-- req: R1 -->
## R1 - Basic sorting and output control

<!-- req: R1.1 -->
### R1.1

When no flags are given, must sort all input lines lexicographically using byte values (LC_ALL=C).

<!-- req: R1.2 -->
### R1.2

Must read from stdin when no file arguments are given or when a file argument is "-".

<!-- req: R1.3 -->
### R1.3

Must accept multiple input files and sort their combined lines as a single stream.

<!-- req: R1.4 -->
### R1.4

-r or --reverse must reverse the sort order.

<!-- req: R1.5 -->
### R1.5

-u or --unique must output only the first of an equal run (based on the active sort key).

<!-- req: R1.6 -->
### R1.6

-o FILE or --output=FILE must write output to FILE. FILE may be the same as an input file.

<!-- req: R1.7 -->
### R1.7

-s or --stable must preserve the input order of lines that compare equal.

<!-- req: R2 -->
## R2 - Sort modes

<!-- req: R2.1 -->
### R2.1

-n or --numeric-sort must sort by numeric value, parsing leading whitespace and optional sign.

<!-- req: R2.2 -->
### R2.2

-h or --human-numeric-sort must sort by numeric value with SI suffixes (K, M, G, T, P, E, Z, Y).

<!-- req: R2.3 -->
### R2.3

-M or --month-sort must sort by month name abbreviation (JAN < FEB < ... < DEC). Unknown strings sort before JAN.

<!-- req: R2.4 -->
### R2.4

-V or --version-sort must sort by version number segments (natural sort).

<!-- req: R3 -->
## R3 - Key fields and delimiters

<!-- req: R3.1 -->
### R3.1

-t CHAR or --field-separator=CHAR must use CHAR as the field delimiter instead of the default blank-to-non-blank transition.

<!-- req: R3.2 -->
### R3.2

-k KEYDEF or --key=KEYDEF must sort by the specified key field. KEYDEF format is F[.C][OPTS][,F[.C][OPTS]] where F is field number, C is character position, and OPTS are modifier letters (n, r, h, M, V, b, d, f, i).

<!-- req: R3.3 -->
### R3.3

Must support multiple -k options. Earlier keys take precedence; later keys break ties.

<!-- req: R3.4 -->
### R3.4

-b or --ignore-leading-blanks must ignore leading blanks when finding sort keys.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when input is sorted successfully.

<!-- req: R4.2 -->
### R4.2

-c or --check must check whether input is sorted. Exit 0 if sorted, exit 1 if not. With -C or --check=quiet, suppress the diagnostic message.

<!-- req: R4.3 -->
### R4.3

Must exit 2 on usage errors (invalid flags, conflicting options).

<!-- req: R4.4 -->
### R4.4

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary via pkg/testutils. Tests must cover: default sort, -r, -n, -h, -M, -V, -u, -s, -k with field specs, -t delimiter, -b, -c check mode, multi-file input, and stdin.

<!-- field: non_goals -->
## Non-goals

- cmd/sort does not implement --parallel (threaded merge sort). Single-threaded sorting is sufficient for correctness verification.
- cmd/sort does not implement --compress-program for external merge with compression.
- cmd/sort does not implement -R (random sort with hash). Random output cannot be verified by differential testing.
- cmd/sort does not implement --files0-from for reading file lists from NUL-delimited input.
- cmd/sort does not implement external merge sort for inputs larger than available memory.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'banana\napple\ncherry\n' | go run ./cmd/sort produces apple, banana, cherry, matching gsort.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)

<!-- ac: AC2 -->
### AC2

printf '10\n2\n1\n' | go run ./cmd/sort -n produces 1, 2, 10, matching gsort.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R4.4](#r44)

<!-- ac: AC3 -->
### AC3

sort -k2,2 -t: on colon-delimited input produces correct field-based ordering, matching gsort.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R4.4](#r44)

<!-- ac: AC4 -->
### AC4

sort -c on unsorted input exits 1, matching gsort.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC5 -->
### AC5

sort -u removes duplicate lines based on the active key, matching gsort.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

Differential test against gsort passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.4](#r44)

<!-- ac: AC7 -->
### AC7

cmd/sort compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)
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
