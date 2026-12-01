---
id: srd027-paste
title: "cmd/paste: Merge Lines of Files Side by Side"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD paste is functionally equivalent to GNU paste for common usage, but there are
edge-case differences in delimiter cycling behavior and the treatment of exhausted files.
Scripts that merge columnar data from multiple files depend on byte-exact output. The Go
implementation must match the Homebrew GNU reference binary (gpaste, installed by
coreutils) byte-for-byte on all flag combinations, verified by differential testing via
pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Read one line from each file in turn and write them as a single output line separated by a delimiter, matching GNU paste behavior.
- G2: Support -d to configure the delimiter or delimiter list used between fields.
- G3: Support -s to paste one file at a time in serial mode (all lines of one file on one output line).

<!-- req: R1 -->
## R1 - Default parallel merge

<!-- req: R1.1 -->
### R1.1

Must open all named files simultaneously and read one line from each per output line. Lines from files are joined with the delimiter and written to stdout, followed by a newline.

<!-- req: R1.2 -->
### R1.2

When files have unequal line counts, the shorter files contribute empty fields (the delimiter is still written) until all files are exhausted. The final output line ends with a newline.

<!-- req: R1.3 -->
### R1.3

stdin is used as an input when "-" is given as a filename. Multiple "-" arguments each refer to stdin read sequentially.

<!-- req: R1.4 -->
### R1.4

When no files are given, must read from stdin and write each line followed by a newline (passthrough behavior matching gpaste with a single stdin source).

<!-- req: R2 -->
## R2 - Delimiter configuration (-d)

<!-- req: R2.1 -->
### R2.1

-d DELIM must use DELIM as the separator between fields. DELIM may be a single character or a list; if a list is given, the delimiters are cycled in order across the fields of each output line.

<!-- req: R2.2 -->
### R2.2

The escape sequences \\n (newline), \\t (tab), \\\\ (backslash), and \\0 (empty string, no delimiter) are recognized in DELIM.

<!-- req: R2.3 -->
### R2.3

When DELIM cycles back to the start for a new output line, cycling resets from the first delimiter in the list.

<!-- req: R3 -->
## R3 - Serial mode (-s)

<!-- req: R3.1 -->
### R3.1

-s must process files one at a time. All lines of the first file are joined with the delimiter and written as a single output line. Then all lines of the second file are written as a single output line, and so on.

<!-- req: R3.2 -->
### R3.2

In serial mode, the delimiter list cycles across fields within the single output line for each file. The trailing newline is always written.

<!-- req: R3.3 -->
### R3.3

-s and the default parallel mode are mutually exclusive; -s overrides parallel mode.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input file cannot be opened, printing the error to stderr. Processing halts on the first error.

<!-- req: R4.3 -->
### R4.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R4.4 -->
### R4.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/paste does not buffer entire files in memory; it reads one line per file per output line in parallel mode.
- cmd/paste does not implement Unicode multi-byte delimiter expansion beyond the recognized escape sequences.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

paste with two files containing 'a\nb\n' and '1\n2\n' produces 'a\t1\nb\t2\n', matching gpaste.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

paste -d: with the same files produces 'a:1\nb:2\n', matching gpaste -d:.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

paste -s with a file containing 'a\nb\nc\n' produces 'a\tb\tc\n', matching gpaste -s.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.3](#r33)

<!-- ac: AC4 -->
### AC4

paste with files of unequal length produces correct output with empty fields for exhausted files, matching gpaste.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R2.2](#r22)

<!-- ac: AC5 -->
### AC5

Differential test against gpaste passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

cmd/paste compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
