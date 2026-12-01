---
id: srd070-fmt
title: "cmd/fmt: Simple Text Formatter"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and text processing pipelines use fmt to reformat paragraphs of text to a
specified width. The macOS BSD fmt differs from GNU fmt in default width, paragraph
handling, and option names. The Go implementation must match the Homebrew GNU reference
binary (gfmt, installed by coreutils) in output and exit codes for all supported flag
combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Reformat text paragraphs to fit within a specified line width.
- G2: Support configurable width, goal width, and formatting options.
- G3: Preserve paragraph boundaries and indentation.
- G4: Verify functional parity against gfmt via differential testing.

<!-- req: R1 -->
## R1 - Default formatting

<!-- req: R1.1 -->
### R1.1

When invoked with no options, must reformat each paragraph of input text to fit within 75 characters (the GNU default width).

<!-- req: R2 -->
## R2 - Blank line handling

<!-- req: R2.1 -->
### R2.1

Must treat blank lines as paragraph separators. Must not merge text across blank lines.

<!-- req: R3 -->
## R3 - Indentation preservation

<!-- req: R3.1 -->
### R3.1

Must preserve the indentation of the first line of each paragraph. Subsequent lines in the same paragraph are filled to match the second line's indentation (or the first if only one line).

<!-- req: R4 -->
## R4 - File and stdin input

<!-- req: R4.1 -->
### R4.1

When given one or more FILE arguments, must read and format each file in order. When no file is given or "-" is given, must read from stdin.

<!-- req: R5 -->
## R5 - Width control

<!-- req: R5.1 -->
### R5.1

-w WIDTH or --width=WIDTH must set the maximum line width (default 75).

<!-- req: R6 -->
## R6 - Goal width

<!-- req: R6.1 -->
### R6.1

-g GOAL or --goal=GOAL must set the goal line width. Lines are filled to approximately GOAL characters. Default goal is 93% of width.

<!-- req: R7 -->
## R7 - Word boundaries

<!-- req: R7.1 -->
### R7.1

Must break lines at word boundaries (spaces). Must not break in the middle of a word unless the word exceeds the maximum width.

<!-- req: R8 -->
## R8 - Space collapsing

<!-- req: R8.1 -->
### R8.1

Must collapse multiple spaces between words to a single space, except after sentence-ending punctuation (. ! ?) where two spaces are preserved.

<!-- req: R9 -->
## R9 - Split-only mode

<!-- req: R9.1 -->
### R9.1

-s or --split-only must split long lines but not join short lines. Lines shorter than the goal width are left as-is.

<!-- req: R10 -->
## R10 - Uniform spacing

<!-- req: R10.1 -->
### R10.1

-u or --uniform-spacing must use one space between words and two spaces after sentence-ending punctuation uniformly.

<!-- req: R11 -->
## R11 - Prefix mode

<!-- req: R11.1 -->
### R11.1

-p PREFIX or --prefix=PREFIX must only reformat lines beginning with PREFIX (after optional whitespace). Must remove the prefix before formatting and re-add it afterward.

<!-- req: R12 -->
## R12 - Tagged-paragraph mode

<!-- req: R12.1 -->
### R12.1

-t or --tagged-paragraph must treat the first line of each paragraph as having a different indentation from subsequent lines, preserving the tagged-paragraph format.

<!-- req: R13 -->
## R13 - Exit codes and differential testing

<!-- req: R13.1 -->
### R13.1

Must exit 0 when formatting completes successfully.

<!-- req: R13.2 -->
### R13.2

Must exit 1 when an invalid option is given or a file cannot be opened.

<!-- req: R13.3 -->
### R13.3

Differential tests must compare stdout and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R13.4 -->
### R13.4

Tests must cover: default 75-char formatting, -w custom width, -g goal width, -s split-only, -u uniform spacing, -p prefix mode, -t tagged paragraph, multi-file input, stdin input, blank line paragraph boundaries, indentation preservation, and error cases (invalid width, missing file).

<!-- field: non_goals -->
## Non-goals

- cmd/fmt does not implement crown margin mode (-c) beyond the default indentation behavior.
- cmd/fmt does not implement locale-aware line breaking.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo 'short line' | go run ./cmd/fmt produces 'short line' unchanged, matching gfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R4.1](#r41)

<!-- ac: AC2 -->
### AC2

go run ./cmd/fmt -w 20 on a paragraph of text wraps lines at 20 characters, matching gfmt.

<!-- field: traces -->
#### Traces

- [R5.1](#r51)
- [R7.1](#r71)

<!-- ac: AC3 -->
### AC3

go run ./cmd/fmt -s on text with long and short lines splits long lines without joining short ones, matching gfmt.

<!-- field: traces -->
#### Traces

- [R9.1](#r91)

<!-- ac: AC4 -->
### AC4

go run ./cmd/fmt -u on text with inconsistent spacing normalizes to uniform spacing, matching gfmt.

<!-- field: traces -->
#### Traces

- [R10.1](#r101)

<!-- ac: AC5 -->
### AC5

go run ./cmd/fmt -p '>' on text with prefixed and non-prefixed lines reformats only prefixed lines, matching gfmt.

<!-- field: traces -->
#### Traces

- [R11.1](#r111)

<!-- ac: AC6 -->
### AC6

go run ./cmd/fmt -t on text with tagged paragraphs preserves first-line indentation, matching gfmt.

<!-- field: traces -->
#### Traces

- [R12.1](#r121)

<!-- ac: AC7 -->
### AC7

Differential test against gfmt passes for all flag combinations listed in R13.4.

<!-- field: traces -->
#### Traces

- [R13.3](#r133)
- [R13.4](#r134)

<!-- ac: AC8 -->
### AC8

cmd/fmt compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R3.1](#r31)
- [R4.1](#r41)
- [R5.1](#r51)
- [R6.1](#r61)
- [R7.1](#r71)
- [R8.1](#r81)
- [R9.1](#r91)
- [R10.1](#r101)
- [R11.1](#r111)
- [R12.1](#r121)
- [R13.1](#r131)
- [R13.2](#r132)
- [R13.3](#r133)
- [R13.4](#r134)
