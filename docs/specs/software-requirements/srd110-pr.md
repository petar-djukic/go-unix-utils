---
id: srd110-pr
title: "cmd/pr: Paginate or Columnate Files for Printing"
---

<!-- field: problem -->
## Problem

macOS ships a BSD pr that differs from GNU pr in header format, column handling, and
flag syntax. The Go implementation must match the Homebrew GNU reference binary (gpr,
installed by coreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Paginate text files with headers, footers, and page numbers.
- G2: Support multi-column layout and line numbering.
- G3: Verify functional parity against gpr via differential testing.

<!-- req: R1 -->
## R1 - Page layout

<!-- req: R1.1 -->
### R1.1

Must format input into pages of 66 lines by default (header 5 lines, body 56 lines, footer 5 lines). Each page header shows the date, filename, and page number.

<!-- req: R2 -->
## R2 - Page options

<!-- req: R2.1 -->
### R2.1

-l N or --length=N must set the page length to N lines. -h HEADER or --header=HEADER must replace the filename in the header.

<!-- req: R2.2 -->
### R2.2

-t or --omit-header must suppress the 5-line header and 5-line footer. -T or --omit-pagination must suppress header/footer and do not pad page bottom.

<!-- req: R2.3 -->
### R2.3

Must read from FILE arguments or stdin when no file or "-" is given.

<!-- req: R3 -->
## R3 - Multi-column output

<!-- req: R3.1 -->
### R3.1

-COLUMN or --columns=COLUMN must produce multi-column output. Columns are filled down by default. -a or --across fills across instead.

<!-- req: R4 -->
## R4 - Formatting options

<!-- req: R4.1 -->
### R4.1

-n[CHAR[WIDTH]] or --number-lines[=CHAR[WIDTH]] must number output lines. CHAR is the separator (default tab), WIDTH is the number field width (default 5).

<!-- req: R4.2 -->
### R4.2

-o MARGIN or --indent=MARGIN must indent each line by MARGIN spaces. -w WIDTH or --width=WIDTH must set the page width (default 72).

<!-- req: R4.3 -->
### R4.3

-d or --double-space must double-space the output. -s CHAR or --separator=CHAR must use CHAR as the column separator (default tab).

<!-- req: R5 -->
## R5 - Exit codes and SIGPIPE

<!-- req: R5.1 -->
### R5.1

Must exit 0 on success. Must exit 1 on any error.

<!-- req: R5.2 -->
### R5.2

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/pr does not implement -m (merge files side by side) in this release.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

pr on a text file produces paginated output with header, matching gpr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.3](#r23)

<!-- ac: AC2 -->
### AC2

pr -2 produces two-column output, matching gpr -2.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC3 -->
### AC3

Differential test against gpr passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R3.1](#r31)

<!-- ac: AC4 -->
### AC4

cmd/pr compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R5.1](#r51)
- [R5.2](#r52)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
