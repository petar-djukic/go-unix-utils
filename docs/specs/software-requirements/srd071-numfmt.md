---
id: srd071-numfmt
title: "cmd/numfmt: Convert Numbers from/to Human-Readable Strings"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and data pipelines use numfmt to convert numbers between raw numeric values
and human-readable formats with SI or IEC suffixes (e.g., 1K, 1Ki, 1M). macOS has no
built-in numfmt command. GNU numfmt from coreutils supports input and output format
conversion, field selection, padding, and header skipping. The Go implementation must
match the Homebrew GNU reference binary (gnumfmt, installed by coreutils) in output and
exit codes for all supported flag combinations, verified by differential testing via
pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Convert numbers between raw numeric and human-readable formats.
- G2: Support SI and IEC suffix conventions for both input and output.
- G3: Support field selection, padding, and header skipping for tabular data.
- G4: Verify functional parity against gnumfmt via differential testing.

<!-- req: R1 -->
## R1 - Default behavior and output conversion

<!-- req: R1.1 -->
### R1.1

When given --to=UNIT, must convert each input number to a human-readable string with the appropriate suffix. UNIT is one of: si (powers of 1000), iec (powers of 1024), iec-i (powers of 1024 with 'i' suffix), or none.

<!-- req: R1.2 -->
### R1.2

When given --from=UNIT, must interpret each input number as a human-readable string with suffixes and convert to a raw number. UNIT values are the same as --to.

<!-- req: R1.3 -->
### R1.3

When neither --from nor --to is given, must pass numbers through unchanged.

<!-- req: R1.4 -->
### R1.4

Must read numbers from stdin (one per line) when no operands are given, or process command-line operands directly.

<!-- req: R2 -->
## R2 - Format control

<!-- req: R2.1 -->
### R2.1

--format=FORMAT must use a printf-style format string for output (e.g., '%10f', '%.2f'). Must support width, precision, and left-alignment.

<!-- req: R2.2 -->
### R2.2

--padding=N must pad the output to N characters. Positive N right-aligns; negative N left-aligns.

<!-- req: R2.3 -->
### R2.3

--round=METHOD must control rounding: up (ceiling), down (floor), from-zero (away from zero), towards-zero (truncation), or nearest (default).

<!-- req: R2.4 -->
### R2.4

--suffix=SUFFIX must append SUFFIX to the output after the numeric value and any unit suffix.

<!-- req: R3 -->
## R3 - Field selection and header

<!-- req: R3.1 -->
### R3.1

--field=FIELDS must convert only the specified fields (1-indexed, comma-separated ranges like cut). Other fields are passed through unchanged.

<!-- req: R3.2 -->
### R3.2

-d DELIM or --delimiter=DELIM must use DELIM as the field delimiter for --field processing.

<!-- req: R3.3 -->
### R3.3

--header[=N] must pass through the first N lines (default 1) without conversion, treating them as headers.

<!-- req: R3.4 -->
### R3.4

--to-unit=N must scale the output by dividing by N before applying --to conversion. --from-unit=N must scale the input by multiplying by N before applying --from conversion.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all conversions complete successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 2 when an invalid number is encountered (unless --invalid=ignore or --invalid=warn is set).

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: --to si/iec/iec-i, --from si/iec, --format with width and precision, --padding, --round modes, --suffix, --field selection, --delimiter, --header, --to-unit/--from-unit, stdin and operand input, and error cases (invalid number, unknown suffix).

<!-- field: non_goals -->
## Non-goals

- cmd/numfmt does not implement locale-aware digit grouping (e.g., thousands separators).
- cmd/numfmt does not implement --grouping.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo 1048576 | go run ./cmd/numfmt --to=iec produces '1.0M', matching gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

echo 1K | go run ./cmd/numfmt --from=si produces '1000', matching gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

echo 1500000 | go run ./cmd/numfmt --to=si --format='%10.2f' produces a right-aligned formatted value, matching gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

printf 'name size\nfoo 1048576\n' | go run ./cmd/numfmt --to=iec --header --field=2 converts only the second field of data lines, matching gnumfmt.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.3](#r33)

<!-- ac: AC5 -->
### AC5

Differential test against gnumfmt passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/numfmt compiles with no warnings under golangci-lint.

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
