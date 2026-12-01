---
id: srd065-factor
title: "cmd/factor: Prime Factorization"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and mathematical workflows use factor to decompose integers into their prime
factors. The macOS BSD system has a factor command but it differs from GNU factor in output
formatting (spacing after the colon) and input handling (stdin vs arguments). The Go
implementation must match the Homebrew GNU reference binary (gfactor, installed by
coreutils) in output format and exit codes, verified by differential testing via
pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the prime factorization of each integer argument.
- G2: Read integers from stdin when no arguments are given.
- G3: Match GNU factor output format exactly (NUMBER: FACTOR FACTOR ...).

<!-- req: R1 -->
## R1 - Core factorization behavior

<!-- req: R1.1 -->
### R1.1

For each integer argument, must print a line in the format 'NUMBER: FACTOR FACTOR ...' where factors are in ascending order with repetition for multiplicity (e.g., '12: 2 2 3').

<!-- req: R1.2 -->
### R1.2

For the number 1, must print '1:' with no factors.

<!-- req: R1.3 -->
### R1.3

Must handle prime numbers by printing the number itself as the sole factor.

<!-- req: R1.4 -->
### R1.4

Must process multiple arguments in order, printing one factorization line per argument.

<!-- req: R2 -->
## R2 - Stdin mode and input handling

<!-- req: R2.1 -->
### R2.1

When no arguments are given, must read integers from stdin, one per line, and factorize each.

<!-- req: R2.2 -->
### R2.2

Must accept integers up to at least 2^63-1 (the Go int64 maximum).

<!-- req: R2.3 -->
### R2.3

Must skip blank lines in stdin mode without producing output or error.

<!-- req: R2.4 -->
### R2.4

When a non-integer or negative input is encountered, must print an error to stderr and continue processing remaining inputs.

<!-- req: R3 -->
## R3 - Help, version, and output

<!-- req: R3.1 -->
### R3.1

When --help is the first argument, must print a usage message to stdout and exit 0.

<!-- req: R3.2 -->
### R3.2

When --version is the first argument, must print version information to stdout and exit 0.

<!-- req: R3.3 -->
### R3.3

Must write factorization output to stdout, one line per integer.

<!-- req: R3.4 -->
### R3.4

Must write error messages to stderr without stopping processing of remaining inputs.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all inputs are valid and factorized successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input is invalid (non-integer, negative, overflow).

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: single number, multiple numbers, primes, composites, 1, large numbers, stdin mode, error on non-integer, and error on negative number.

<!-- field: non_goals -->
## Non-goals

- cmd/factor does not implement arbitrary-precision factorization beyond int64 range.
- cmd/factor does not implement advanced factorization algorithms (Pollard rho, quadratic sieve). Trial division suffices for the int64 range.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/factor 12 prints '12: 2 2 3', matching gfactor.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/factor 1 prints '1:', matching gfactor.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

go run ./cmd/factor 97 prints '97: 97', matching gfactor.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

echo '15' | go run ./cmd/factor prints '15: 3 5', matching gfactor stdin mode.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.4](#r24)

<!-- ac: AC5 -->
### AC5

Differential test against gfactor passes for all cases listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/factor compiles with no warnings under golangci-lint.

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
