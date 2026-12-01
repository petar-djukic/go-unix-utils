---
id: srd061-sleep
title: "cmd/sleep: Pause for a Specified Duration"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts use sleep to introduce delays between commands, in retry loops, and in
polling intervals. The macOS BSD sleep accepts only integer seconds, while GNU sleep
supports fractional seconds and multiple arguments (summed). The Go implementation must
match the Homebrew GNU reference binary (gsleep, installed by coreutils) in argument
parsing and exit code behavior, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Pause execution for the specified duration.
- G2: Support fractional seconds and duration suffixes (s, m, h, d).
- G3: Support multiple arguments whose durations are summed.

<!-- req: R1 -->
## R1 - Core sleep behavior

<!-- req: R1.1 -->
### R1.1

Must pause for NUMBER seconds when given a single numeric argument, then exit 0.

<!-- req: R1.2 -->
### R1.2

Must support fractional seconds (e.g., sleep 0.5 pauses for 500 milliseconds).

<!-- req: R1.3 -->
### R1.3

Must support suffix multipliers s (seconds, default), m (minutes, x60), h (hours, x3600), d (days, x86400). The suffix is case-sensitive and lowercase only.

<!-- req: R1.4 -->
### R1.4

When multiple arguments are given, must sum all durations and sleep for the total.

<!-- req: R2 -->
## R2 - Input validation and error handling

<!-- req: R2.1 -->
### R2.1

Must accept zero as a valid duration and return immediately with exit 0.

<!-- req: R2.2 -->
### R2.2

When no arguments are given, must print a usage error to stderr and exit 1.

<!-- req: R2.3 -->
### R2.3

When a non-numeric or negative argument is given, must print an error to stderr and exit 1.

<!-- req: R2.4 -->
### R2.4

Must support infinity (or inf) as a duration, sleeping indefinitely until interrupted.

<!-- req: R3 -->
## R3 - Signal handling and output

<!-- req: R3.1 -->
### R3.1

Must not produce any output to stdout or stderr under normal operation.

<!-- req: R3.2 -->
### R3.2

Must not read from stdin.

<!-- req: R3.3 -->
### R3.3

When --help is the first argument, must print a usage message to stdout and exit 0.

<!-- req: R3.4 -->
### R3.4

When --version is the first argument, must print version information to stdout and exit 0.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 after sleeping for the requested duration.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when given invalid arguments (no args, non-numeric, negative).

<!-- req: R4.3 -->
### R4.3

Differential tests must compare exit codes between the Go binary and the reference binary via pkg/testutils. Tests must use short durations (0 or 0.01) to avoid slow test execution.

<!-- req: R4.4 -->
### R4.4

Tests must cover: zero duration, fractional seconds, suffix multipliers (s, m, h, d), multiple arguments summed, error on no args, error on invalid arg, and error on negative arg.

<!-- field: non_goals -->
## Non-goals

- cmd/sleep does not implement signal-based early wake (SIGALRM or similar).
- cmd/sleep does not report remaining time on interruption.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/sleep 0; echo $? prints 0 immediately, matching gsleep.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R4.1](#r41)

<!-- ac: AC2 -->
### AC2

go run ./cmd/sleep 0.01 completes in roughly 10ms and exits 0, matching gsleep.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R4.1](#r41)

<!-- ac: AC3 -->
### AC3

go run ./cmd/sleep exits 1 with error when given no arguments, matching gsleep.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

go run ./cmd/sleep abc exits 1 with error on stderr, matching gsleep.

<!-- field: traces -->
#### Traces

- [R2.3](#r23)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gsleep passes for all cases listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/sleep compiles with no warnings under golangci-lint.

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
