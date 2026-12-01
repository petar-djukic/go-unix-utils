---
id: srd003-format
title: "pkg/format: Output Formatting"
---

<!-- field: problem -->
## Problem

Both ls and du produce human-readable output that requires formatting logic beyond
fmt.Sprintf: ls produces column-aligned tabular output with ANSI color codes for
file types, and both ls and du convert raw byte counts to human-readable sizes
(4.0K, 128M, 1.5G). Without pkg/format each cmd/ package would implement its own
column width computation, ANSI escape handling, and unit conversion, producing
inconsistent behavior across utilities and making differential test normalization
harder.

The formatting logic is driven by C source requirements in ls.c and du.c. Each
capability is listed with its utility context so the API reflects real call sites,
not speculation.

<!-- field: goals -->
## Goals

- G1: Provide a column-width computation and padding function for multi-column tabular output, matching ls column-layout behavior.
- G2: Provide an ANSI color lookup and output function for file-type colorization, with automatic suppression when stdout is not a TTY.
- G3: Provide a human-readable size conversion function matching GNU coreutils human_readable() behavior for both ls -h and du -h.

<!-- req: R1 -->
## R1 - Column alignment

<!-- req: R1.1 -->
### R1.1

Must provide a Columns(entries []string, termWidth int) [][]string function that distributes entries into the maximum number of columns that fit within termWidth, using the longest entry in each column to determine column width.

<!-- req: R1.2 -->
### R1.2

Must provide a PadRight(s string, width int) string and PadLeft(s string, width int) string function for left- and right-aligned field padding within a fixed-width column.

<!-- req: R1.3 -->
### R1.3

Must treat multi-byte Unicode characters correctly: column width must be computed from display width (rune count via utf8.RuneCountInString), not byte count. East-asian full-width character handling is deferred; rune count is sufficient for ASCII-dominant utility output in the current roadmap.

<!-- req: R1.4 -->
### R1.4

Utility context — ls (ls.c multi-column layout): ls default output places filenames in as many columns as fit in the terminal width. Column widths are computed from the longest filename in each column, not the global maximum.

<!-- req: R2 -->
## R2 - ANSI color

<!-- req: R2.1 -->
### R2.1

Must provide a FileTypeColor(mode os.FileMode) string function that returns the ANSI escape sequence for a file's type (directory, symlink, executable, block device, character device, socket, pipe, regular file).

<!-- req: R2.2 -->
### R2.2

Must provide a Reset() string constant or function that returns the ANSI reset sequence ("\033[0m").

<!-- req: R2.3 -->
### R2.3

Must provide a ColorEnabled(w io.Writer) bool function that returns true only when w is a TTY. Implementation: attempt a type assertion to *os.File; if it fails return false; call pkg/sys.IsTerminal(f.Fd()) which returns true when the file descriptor is a terminal (detected via TIOCGWINSZ ioctl), and false for pipes, regular files, and non-terminal descriptors. When ColorEnabled returns false, FileTypeColor must return an empty string and Reset must return an empty string.

<!-- req: R2.4 -->
### R2.4

Must use the same color assignments as GNU ls LS_COLORS defaults: directory=34 (blue), symlink=36 (cyan), executable=32 (green), block device=33;1 (yellow bold), character device=33;1 (yellow bold), socket=35 (magenta), pipe=33 (yellow), regular=0 (reset/default).

<!-- req: R2.5 -->
### R2.5

Utility context — ls (ls.c:103 includes dircolors.h, ls.c:273 get_color_indicator): ls outputs ANSI escapes before and after each filename in colorized mode. Color is suppressed when stdout is not a TTY or when --color=never is set.

<!-- req: R2.6 -->
### R2.6

Must provide func SetColorEnabled(enabled bool) that overrides the automatic TTY
detection from ColorEnabled. When set to true, FileTypeColor and Reset return ANSI
sequences regardless of whether stdout is a TTY. When set to false, they return
empty strings regardless. This supports --color=always and --color=never flags in
utilities like ls. The override is process-global.

<!-- req: R2.7 -->
### R2.7

Must provide func ResetColorEnabled() that clears any override set by
SetColorEnabled, reverting to automatic TTY detection via ColorEnabled. Utilities
must call ResetColorEnabled in deferred cleanup or test teardown to avoid leaking
the override across test cases.

<!-- req: R3 -->
## R3 - Human-readable size conversion

<!-- req: R3.1 -->
### R3.1

Must provide func HumanSize(bytes int64, opts HumanSizeOpts) string that converts a byte count to a human-readable string. HumanSizeOpts is defined as:

  type HumanSizeOpts struct {
      Binary bool // true = 1024-based with suffixes K/M/G/T/P/E (default); false = SI 1000-based with suffixes kB/MB/GB/TB
  }

<!-- req: R3.2 -->
### R3.2

When opts.Binary is true (the default zero value), use base 1024 and suffixes []string{"", "K", "M", "G", "T", "P", "E"}. When opts.Binary is false, use base 1000 and suffixes []string{"", "kB", "MB", "GB", "TB"}.

<!-- req: R3.3 -->
### R3.3

Must format the output to at most one decimal place when the value is not an integer at the chosen unit (e.g., 1536 bytes must produce "1.5K", not "2K").

<!-- req: R3.4 -->
### R3.4

Must return "0" for a zero byte count regardless of the unit mode.

<!-- req: R3.5 -->
### R3.5

Utility context — ls (ls.c -h flag, human_output_opts): ls -h shows file sizes in human-readable form in -l output. The same conversion applies to ls -s (block counts).

<!-- req: R3.6 -->
### R3.6

Utility context — du (du.c:153 human_output_opts, du.c:442 human_readable()): du -h outputs directory sizes as human-readable strings. du uses the same binary/SI distinction as ls -h.

<!-- field: non_goals -->
## Non-goals

- pkg/format does not read or parse LS_COLORS environment variables; it uses GNU ls defaults only.
- pkg/format does not implement terminal hyperlinks (ls.c:210 mentions them as a feature but they are not in scope).
- pkg/format does not provide a full table library; it provides only the column-alignment primitives needed by ls and du.
- pkg/format does not handle color themes beyond the GNU ls defaults.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Columns(entries, termWidth) with a list of 20 filenames and termWidth=80 produces the same column layout as gls --format=across for the same input.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

FileTypeColor returns the correct ANSI code for each of the eight file types listed in R2.4.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)

<!-- ac: AC3 -->
### AC3

ColorEnabled returns false when passed an io.Writer backed by an os.Pipe (not a TTY), and true when passed os.Stdout in a TTY test.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

HumanSize(1536, binary) returns "1.5K". HumanSize(1000000, SI) returns "1.0MB". HumanSize(0, binary) returns "0".

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC5 -->
### AC5

SetColorEnabled(true) causes FileTypeColor to return ANSI codes even when stdout is a pipe. SetColorEnabled(false) causes FileTypeColor to return empty strings even when stdout is a TTY. ResetColorEnabled reverts to automatic detection.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)
- [R2.6](#r26)

<!-- ac: AC6 -->
### AC6

All pkg/format code compiles with no warnings under golangci-lint.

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
- [R2.7](#r27)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R3.5](#r35)
- [R3.6](#r36)

<!-- field: depends_on_note | form: "typed table" -->
## Depends on note

| srd_id | symbols_used |
| --- | --- |
| srd002-sys | [IsTerminal] |

<!-- field: external_contracts | form: "tree" -->
## External contracts

- exports:
  1. - name: HumanSizeOpts
     - signature: type HumanSizeOpts struct { Binary bool }
  1. - name: HumanSize
     - signature: func HumanSize(bytes int64, opts HumanSizeOpts) string
  1. - name: FileTypeColor
     - signature: func FileTypeColor(mode os.FileMode) string
  1. - name: Reset
     - signature: func Reset() string
  1. - name: ColorEnabled
     - signature: func ColorEnabled(w io.Writer) bool
  1. - name: SetColorEnabled
     - signature: func SetColorEnabled(enabled bool)
  1. - name: ResetColorEnabled
     - signature: func ResetColorEnabled()
  1. - name: PadRight
     - signature: func PadRight(s string, width int) string
  1. - name: PadLeft
     - signature: func PadLeft(s string, width int) string
  1. - name: Columns
     - signature: func Columns(entries []string, termWidth int) [][]string
- imports:
  1. io
  1. os
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
- import_constraints:
  1. Must not import any cmd/ package.
