---
id: srd022-nl
title: "cmd/nl: Number Lines of Files"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD nl differs from GNU nl in section delimiter handling and default formatting.
Scripts that use nl for line numbering in structured documents rely on GNU nl's section
delimiters and numbering style flags. The Go implementation must match the Homebrew GNU
reference binary (gnl, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Number lines of each file with configurable style, format, and numbering range, matching GNU nl behavior.
- G2: Support per-section numbering styles (body, header, footer) via -b, -h, and -f flags.
- G3: Support numbering format options (-n ln/rn/rz), field width (-w), separator (-s), start value (-v), and increment (-i).
- G4: Support logical page sections delimited by special lines (\:\:\: header, \:\: body, \: footer) and page delimiter (-d).

<!-- req: R1 -->
## R1 - Default line numbering

<!-- req: R1.1 -->
### R1.1

By default, must number non-empty lines in the body section only, using right-justified numbers in a field of width 6, with a tab character separating the number from the line content.

<!-- req: R1.2 -->
### R1.2

Empty lines (containing only a newline) in the body section must not be numbered by default. They must be passed through with no number and no separator.

<!-- req: R1.3 -->
### R1.3

Must read from stdin when no file arguments are given. Must read each named file in argument order.

<!-- req: R1.4 -->
### R1.4

Line numbering must be continuous across files when multiple files are given (the counter does not reset between files unless a page delimiter is encountered).

<!-- req: R2 -->
## R2 - Numbering style flags (-b, -h, -f)

<!-- req: R2.1 -->
### R2.1

-b STYLE must set the body section numbering style. Styles: a (number all lines), t (number non-empty lines, default), n (number no lines), p RE (number lines matching regular expression RE).

<!-- req: R2.2 -->
### R2.2

-h STYLE must set the header section numbering style (default n). Same style values as -b.

<!-- req: R2.3 -->
### R2.3

-f STYLE must set the footer section numbering style (default n). Same style values as -b.

<!-- req: R2.4 -->
### R2.4

When the style is n for a section, lines in that section must pass through with no number and no separator character.

<!-- req: R3 -->
## R3 - Format and numbering options (-n, -w, -s, -v, -i, -l)

<!-- req: R3.1 -->
### R3.1

-n FORMAT must set the line number format. Formats: ln (left-justified, no leading zeros), rn (right-justified, no leading zeros, default), rz (right-justified, leading zeros).

<!-- req: R3.2 -->
### R3.2

-w N must set the line number field width to N characters (default 6).

<!-- req: R3.3 -->
### R3.3

-s SEP must use SEP as the separator between the line number and the line content (default tab). SEP may be any string.

<!-- req: R3.4 -->
### R3.4

-v N must set the initial line number to N (default 1). -i N must set the line number increment to N (default 1).

<!-- req: R4 -->
## R4 - Section delimiters and page reset (-d, -p, -l)

<!-- req: R4.1 -->
### R4.1

A line containing only the two-character sequence \:\:\: (the section delimiter repeated three times) marks the start of a header section. \:\: marks the start of a body section. \: marks the start of a footer section. These delimiter lines are not written to output.

<!-- req: R4.2 -->
### R4.2

Each new logical page (triggered by a header delimiter) resets the line counter to the value of -v unless -p is given.

<!-- req: R4.3 -->
### R4.3

-p must suppress line counter reset at the start of each logical page; numbering continues from the previous page's last line number.

<!-- req: R4.4 -->
### R4.4

-l N must treat N consecutive empty lines as a single empty line for the purpose of numbering with -b t. The default is 1 (each empty line counted separately). With -l 2, two or fewer consecutive empty lines are treated as one unnumbered block.

<!-- field: non_goals -->
## Non-goals

- cmd/nl does not implement regex-based separator matching beyond the -p RE style argument.
- cmd/nl does not implement locale-aware collation for -b p regex matching; Go regexp is used directly.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a\n\nb\n' | nl produces '     1\ta\n\n     2\tb\n', matching gnl byte-for-byte.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

printf 'a\nb\n' | nl -b a -n ln -w 3 -s ': ' produces '1  : a\n2  : b\n', matching gnl.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.4](#r44)

<!-- ac: AC3 -->
### AC3

printf '\\:\\:\\:\nheader\n\\:\\:\nbody line\n\\:\nbottom\n' | nl -h a produces correct section-aware numbering, matching gnl.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)

<!-- ac: AC4 -->
### AC4

printf 'a\nb\n' | nl -v 10 -i 5 produces '    10\ta\n    15\tb\n', matching gnl.

<!-- field: traces -->
#### Traces

- [R3.4](#r34)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gnl passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

cmd/nl compiles with no warnings under golangci-lint.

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
