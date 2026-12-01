---
id: srd005-wc
title: "cmd/wc: Count Lines, Words, and Bytes"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Scripts and pipelines frequently need line, word, or byte counts from files or stdin.
The macOS BSD wc differs from GNU wc in flag interactions and column alignment, making
it an unreliable reference on macOS. The Go implementation must match the Homebrew GNU
reference binary (gwc, installed by coreutils) byte-for-byte on all flag combinations
and multi-file output, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Count newlines, words, and bytes from one or more files or stdin, matching GNU wc output format.
- G2: Support the -c, -l, -m, -w, and -L flags and their combinations, including the default (no flags) behavior.
- G3: Print a totals line when more than one file is given.
- G4: Produce column-aligned output when counts from multiple files are printed.

<!-- req: R1 -->
## R1 - Default behavior (no flags)

<!-- req: R1.1 -->
### R1.1

When no flags are given, must print line count, word count, and byte count (in that order) for each input, matching the wc.c default (print_lines = print_words = print_bytes = true; set at wc.c:862).

<!-- req: R1.2 -->
### R1.2

Must read from stdin when no file arguments are given. Must read from each named file in order when file arguments are given.

<!-- req: R1.3 -->
### R1.3

Output for each file must be on a single line with counts followed by the filename. For stdin input, no filename is printed.

<!-- req: R1.4 -->
### R1.4

When more than one file is given, must print a final "total" line with the sum of all counts.

<!-- req: R2 -->
## R2 - Flag behavior

<!-- req: R2.1 -->
### R2.1

-l must count newline characters (not logical lines). A file with no trailing newline has a newline count equal to the number of complete lines.

<!-- req: R2.2 -->
### R2.2

-w must count words, where a word is a maximal sequence of non-whitespace characters. Whitespace is determined by the locale-sensitive isspace() equivalent in Go (unicode.IsSpace).

<!-- req: R2.3 -->
### R2.3

-c must count bytes. -c and -m are mutually exclusive in output but may be passed together; -m takes precedence when both are given (matching wc.c behavior where print_chars overrides print_bytes display).

<!-- req: R2.4 -->
### R2.4

-m must count characters (Unicode code points), not bytes. When the input is valid UTF-8, this is the rune count. When the input contains invalid UTF-8, each invalid byte counts as one character.

<!-- req: R2.5 -->
### R2.5

-L must print the length of the longest line in the input, measured in display columns (tab-expanded, treating each tab as advancing to the next multiple of 8). -L is independent of other flags and may be combined with any of them.

<!-- req: R2.6 -->
### R2.6

When flags are combined, must print each requested count in the order: lines (-l), words (-w), chars (-m) or bytes (-c), max-line-length (-L). This is the fixed output column order from wc.c:237-247, not the flag order given by the user.

<!-- req: R3 -->
## R3 - Multi-file output and column alignment

<!-- req: R3.1 -->
### R3.1

When multiple files are given, each line must right-align counts in columns wide enough for the largest count in that column across all files. This matches GNU wc's dynamic column-width behavior.

<!-- req: R3.2 -->
### R3.2

The total line must use the label "total" (not a filename). The counts in the total line must be the arithmetic sum of counts from all files.

<!-- req: R3.3 -->
### R3.3

Must support --total=auto (default), --total=always (print total even for one file), --total=only (print only the total, not per-file lines), and --total=never (never print total, even for multiple files).

<!-- req: R4 -->
## R4 - Stdin and special inputs

<!-- req: R4.1 -->
### R4.1

Must treat "-" as a filename argument meaning stdin, consistent with POSIX convention.

<!-- req: R4.2 -->
### R4.2

Must handle binary input (arbitrary byte sequences) without corrupting output or panicking.

<!-- req: R4.3 -->
### R4.3

Must handle empty input (zero bytes) and produce "0 0 0" (or the selected subset of counts) correctly.

<!-- req: R4.4 -->
### R4.4

Must support --files0-from=FILE which reads NUL-delimited filenames from FILE and processes each. When FILE is "-", filenames are read from stdin.

<!-- req: R5 -->
## R5 - Locale handling

<!-- req: R5.1 -->
### R5.1

Differential tests must set LC_ALL=C to avoid locale-dependent divergence between the Go and reference binary outputs for -m (character count). Document this constraint in the test suite.

<!-- req: R5.2 -->
### R5.2

Under LC_ALL=C, -m and -c must produce identical counts (each byte counts as one character). The Go implementation must produce the same result.

<!-- req: R6 -->
## R6 - Exit codes

<!-- req: R6.1 -->
### R6.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R6.2 -->
### R6.2

Must exit 1 when any input file cannot be opened or read. Must still process and print counts for the files that were successfully read before exiting 1.

<!-- req: R6.3 -->
### R6.3

Must exit 1 when a write error occurs on stdout.

<!-- field: non_goals -->
## Non-goals

- cmd/wc does not implement -c with block-size adjustments (those belong to du).
- cmd/wc does not implement color output.
- cmd/wc does not implement wide-character display-width handling for -L beyond tab expansion; East Asian wide characters are out of scope for the initial implementation.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'foo\nbar baz\n' | go run ./cmd/wc produces '2 3 12', matching gwc on the same input.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/wc -l -w file1 file2 produces right-aligned counts and a correct 'total' line, matching gwc output byte-for-byte.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.6](#r26)

<!-- ac: AC3 -->
### AC3

Differential test against gwc passes on default mode, -l, -w, -c, -m (with LC_ALL=C), -L, multi-file, and stdin modes.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R2.5](#r25)
- [R2.6](#r26)
- [R3.1](#r31)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.4](#r44)
- [R5.1](#r51)
- [R5.2](#r52)

<!-- ac: AC4 -->
### AC4

go run ./cmd/wc on a non-existent file prints an error to stderr, exits 1, and still processes any other files on the command line.

<!-- field: traces -->
#### Traces

- [R6.1](#r61)
- [R6.2](#r62)
- [R6.3](#r63)

<!-- ac: AC5 -->
### AC5

Empty input produces '0 0 0' (default flags), matching gwc.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)

<!-- ac: AC6 -->
### AC6

cmd/wc compiles with no warnings under golangci-lint.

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
- [R2.5](#r25)
- [R2.6](#r26)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
- [R5.1](#r51)
- [R5.2](#r52)
- [R6.1](#r61)
- [R6.2](#r62)
- [R6.3](#r63)
