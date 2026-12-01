---
id: srd073-printf
title: "cmd/printf: Format and Print Data"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts use printf to produce formatted output with precise control over field widths,
precision, and escape sequences. Shell built-in printf varies across shells (bash, zsh, dash)
and diverges from GNU printf in escape handling and format directive behavior. The Go
implementation must match the Homebrew GNU reference binary (gprintf, installed by coreutils)
in output and exit codes for all supported format directives, verified by differential
testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Format and print arguments according to a FORMAT string with printf-style directives.
- G2: Support all standard conversion specifiers, escape sequences, and argument recycling.
- G3: Handle numeric argument parsing including leading quotes for character values.
- G4: Verify functional parity against gprintf via differential testing.

<!-- req: R1 -->
## R1 - Format string and conversion specifiers

<!-- req: R1.1 -->
### R1.1

Must interpret FORMAT as a printf-style format string containing literal text and conversion specifiers. Must print the formatted result to stdout with no trailing newline unless the format includes \n.

<!-- req: R1.2 -->
### R1.2

Must support integer conversion specifiers: %d (signed decimal), %i (signed decimal), %o (octal), %u (unsigned decimal), %x (lowercase hex), %X (uppercase hex).

<!-- req: R1.3 -->
### R1.3

Must support floating-point conversion specifiers: %f (decimal notation), %e (scientific notation), %g (shorter of %f and %e), and their uppercase variants %F, %E, %G.

<!-- req: R1.4 -->
### R1.4

Must support string conversion specifier %s and character conversion specifier %c. %b must interpret backslash escapes in the argument string (like echo -e).

<!-- req: R2 -->
## R2 - Width, precision, and flags

<!-- req: R2.1 -->
### R2.1

Must support field width and precision in conversion specifiers (e.g., %10d, %.5f, %10.3f). Width specifies minimum field width; precision specifies digits after decimal for floats or maximum characters for strings.

<!-- req: R2.2 -->
### R2.2

Must support flag characters: '-' (left-align), '+' (always show sign), ' ' (space before positive numbers), '0' (zero-pad), '#' (alternate form).

<!-- req: R2.3 -->
### R2.3

Must support '*' for width and precision, taking the value from the next argument.

<!-- req: R2.4 -->
### R2.4

Must support '%%' as a literal percent character in the format string.

<!-- req: R3 -->
## R3 - Escape sequences and argument handling

<!-- req: R3.1 -->
### R3.1

Must interpret C-style escape sequences in FORMAT: \\, \a, \b, \f, \n, \r, \t, \v, \NNN (octal), \xHH (hex), \uHHHH (Unicode), \UHHHHHHHH (Unicode).

<!-- req: R3.2 -->
### R3.2

When more arguments remain than the format consumes, must reuse the format string for the remaining arguments, repeating until all arguments are consumed.

<!-- req: R3.3 -->
### R3.3

When fewer arguments are provided than the format requires, must use 0 for numeric specifiers and empty string for string specifiers.

<!-- req: R3.4 -->
### R3.4

When a numeric argument starts with a single or double quote (e.g., '"A' or "'A"), must use the numeric value of the character that follows the quote.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when formatting and printing complete successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when an invalid format directive is encountered or a numeric conversion fails. Must still produce partial output before the error.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: %d/%i/%o/%u/%x/%X integer formats, %f/%e/%g float formats, %s string, %c character, %b backslash-interpreted string, width and precision, all flag characters, '*' width/precision, argument recycling, escape sequences (\n, \t, \NNN, \xHH), character value arguments (quote prefix), missing arguments, and error cases (invalid format, non-numeric argument for %d).

<!-- field: non_goals -->
## Non-goals

- cmd/printf does not implement %q (shell-escaped string) which is a bash extension not in GNU coreutils printf.
- cmd/printf does not implement --help and --version as flags; they are handled only when FORMAT is literally "--help" or "--version".

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/printf '%d %s\n' 42 hello produces '42 hello' followed by newline, matching gprintf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.4](#r14)
- [R3.1](#r31)

<!-- ac: AC2 -->
### AC2

go run ./cmd/printf '%010.2f\n' 3.14159 produces '0000003.14', matching gprintf.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

go run ./cmd/printf '%s\n' a b c produces three lines (a, b, c) by recycling the format, matching gprintf.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R3.2](#r32)

<!-- ac: AC4 -->
### AC4

go run ./cmd/printf '%d\n' '"A' produces '65', matching gprintf.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R3.4](#r34)

<!-- ac: AC5 -->
### AC5

Differential test against gprintf passes for all format directives listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/printf compiles with no warnings under golangci-lint.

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
