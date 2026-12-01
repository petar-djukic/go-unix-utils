---
id: srd064-shuf
title: "cmd/shuf: Shuffle Lines Randomly"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and data pipelines use shuf to randomly permute input lines, select random
samples, or generate random numbers within a range. The macOS BSD system has no built-in
shuf command. GNU shuf from coreutils supports input from files or stdin, range generation,
head count limiting, and repeat mode. The Go implementation must match the Homebrew GNU
reference binary (gshuf, installed by coreutils) in output format and exit codes, verified
by differential testing via pkg/testutils. Because shuf output is non-deterministic,
differential tests verify structural properties (line count, value ranges, uniqueness)
rather than exact byte equality.

<!-- field: goals -->
## Goals

- G1: Randomly permute input lines from files or stdin.
- G2: Support integer range generation via -i LO-HI.
- G3: Support output count limiting via -n COUNT and repeat mode via -r.

<!-- req: R1 -->
## R1 - Default shuffle behavior

<!-- req: R1.1 -->
### R1.1

When given one or more FILE arguments, must read all lines from each file, randomly permute them, and write the result to stdout.

<!-- req: R1.2 -->
### R1.2

When no file arguments are given or when "-" is given as a filename, must read from stdin.

<!-- req: R1.3 -->
### R1.3

Must output each input line exactly once in a random order (a permutation, not sampling with replacement) unless -r is given.

<!-- req: R1.4 -->
### R1.4

Must treat each line as terminated by a newline. The last line need not end with a newline, but must be included in the shuffle.

<!-- req: R2 -->
## R2 - Range mode and output control

<!-- req: R2.1 -->
### R2.1

-i LO-HI or --input-range=LO-HI must generate and shuffle integers from LO to HI inclusive, one per line. Must not be combined with file arguments.

<!-- req: R2.2 -->
### R2.2

-n COUNT or --head-count=COUNT must output at most COUNT lines.

<!-- req: R2.3 -->
### R2.3

-r or --repeat must allow output lines to repeat (sampling with replacement). Without -n, runs indefinitely.

<!-- req: R2.4 -->
### R2.4

-o FILE or --output=FILE must write output to FILE instead of stdout.

<!-- req: R3 -->
## R3 - Random source and zero-delimiter

<!-- req: R3.1 -->
### R3.1

--random-source=FILE must read random bytes from FILE instead of the system random source.

<!-- req: R3.2 -->
### R3.2

-z or --zero-terminated must use NUL (\0) as the line delimiter instead of newline, for both input and output.

<!-- req: R3.3 -->
### R3.3

-e or --echo must treat each ARG as an input line instead of reading from files.

<!-- req: R3.4 -->
### R3.4

Must handle empty input (zero lines) by producing no output and exiting 0.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 on successful operation.

<!-- req: R4.2 -->
### R4.2

Must exit 1 on error (invalid range, conflicting options, write error).

<!-- req: R4.3 -->
### R4.3

Differential tests must verify structural properties rather than exact output: correct line count, values within range for -i, no duplicates without -r, duplicates allowed with -r.

<!-- req: R4.4 -->
### R4.4

Tests must cover: shuffle stdin lines, shuffle file lines, -i range mode, -n head count, -r repeat mode, -e echo mode, -z zero-terminated, empty input, and error cases (invalid range, -i with files).

<!-- field: non_goals -->
## Non-goals

- cmd/shuf does not guarantee a specific PRNG algorithm or reproducible output for a given random seed.
- cmd/shuf does not implement --random-source with /dev/urandom compatibility testing (the random source changes output).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a\nb\nc\n' | go run ./cmd/shuf produces exactly 3 lines containing a, b, c in some order.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/shuf -i 1-5 -n 3 produces exactly 3 distinct integers from 1 to 5.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

go run ./cmd/shuf -e alpha beta gamma produces exactly 3 lines containing alpha, beta, gamma in some order.

<!-- field: traces -->
#### Traces

- [R3.3](#r33)
- [R4.1](#r41)

<!-- ac: AC4 -->
### AC4

go run ./cmd/shuf -i 1-5 -r -n 10 produces exactly 10 integers each between 1 and 5 (duplicates allowed).

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- ac: AC5 -->
### AC5

Differential test against gshuf passes for all structural checks listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/shuf compiles with no warnings under golangci-lint.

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
