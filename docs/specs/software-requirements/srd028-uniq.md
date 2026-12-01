---
id: srd028-uniq
title: "cmd/uniq: Report or Filter Adjacent Duplicate Lines"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD uniq lacks some GNU uniq flags (-D, --group) and has minor output differences
in edge cases. Scripts that deduplicate sorted data or count occurrences of lines depend
on GNU uniq behavior. The Go implementation must match the Homebrew GNU reference binary
(guniq, installed by coreutils) byte-for-byte on all flag combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Remove or report adjacent duplicate lines from input, matching GNU uniq behavior.
- G2: Support output filter flags (-d, -D, -u) to select only duplicate or only unique lines.
- G3: Support -c to prefix each output line with a count of occurrences.
- G4: Support field-skipping and character-skipping flags (-f, -s, -w) and case-insensitive comparison (-i).

<!-- req: R1 -->
## R1 - Default deduplication

<!-- req: R1.1 -->
### R1.1

By default, must read each line and write it once, suppressing all but the first occurrence of any run of identical adjacent lines.

<!-- req: R1.2 -->
### R1.2

Lines that appear only once must be written. Lines that appear multiple times in a run must be written once. Non-adjacent duplicates are unaffected (uniq does not sort input).

<!-- req: R1.3 -->
### R1.3

Must read from stdin when no file argument is given. Must accept an optional output file as a second argument.

<!-- req: R1.4 -->
### R1.4

Comparison is case-sensitive by default. Each line includes the newline terminator in the comparison.

<!-- req: R2 -->
## R2 - Output selection (-d, -D, -u, -c)

<!-- req: R2.1 -->
### R2.1

-d must print only lines that appear more than once in a run (one copy per run). Lines that appear only once are suppressed.

<!-- req: R2.2 -->
### R2.2

-D must print all lines of each run that appears more than once. Every copy of a duplicated run is written, not just the first.

<!-- req: R2.3 -->
### R2.3

-u must print only lines that appear exactly once (runs of one).

<!-- req: R2.4 -->
### R2.4

-c must prefix each output line with the count of occurrences in its run, right-justified in a field wide enough to hold the count, followed by a space and the line.

<!-- req: R3 -->
## R3 - Comparison options (-i, -f, -s, -w)

<!-- req: R3.1 -->
### R3.1

-i must perform case-insensitive comparison. Lines that differ only in case are treated as duplicates.

<!-- req: R3.2 -->
### R3.2

-f N must skip the first N fields (whitespace-separated tokens) of each line before comparing. The skipped fields are still written to output.

<!-- req: R3.3 -->
### R3.3

-s N must skip the first N characters of each line before comparing. The skipped characters are still written to output.

<!-- req: R3.4 -->
### R3.4

-w N must compare only the first N characters of each line (after -f and -s adjustments). Characters beyond N are ignored for comparison purposes but still written.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input file cannot be opened, printing the error to stderr.

<!-- req: R4.3 -->
### R4.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R4.4 -->
### R4.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/uniq does not sort its input; it operates only on adjacent duplicates.
- cmd/uniq does not implement the --group flag available in some GNU versions; the core flags above are sufficient.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a\na\nb\na\n' | uniq produces 'a\nb\na\n', matching guniq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

printf 'a\na\nb\n' | uniq -c produces '      2 a\n      1 b\n', matching guniq -c.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)

<!-- ac: AC3 -->
### AC3

printf 'a\na\nb\n' | uniq -d produces 'a\n', matching guniq -d.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

printf 'a\na\nb\n' | uniq -u produces 'b\n', matching guniq -u.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)

<!-- ac: AC5 -->
### AC5

printf 'A\na\nb\n' | uniq -i produces 'A\nb\n', matching guniq -i.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC6 -->
### AC6

Differential test against guniq passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC7 -->
### AC7

cmd/uniq compiles with no warnings under golangci-lint.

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
