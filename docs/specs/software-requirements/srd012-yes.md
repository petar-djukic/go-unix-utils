---
id: srd012-yes
title: "cmd/yes: Repeatedly Output a String"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Scripts and automation tools use yes to feed affirmative input to interactive programs
or to generate large volumes of repeated output for benchmarking. The macOS BSD yes
differs from GNU yes in argument handling and output buffering. The Go implementation
must match the Homebrew GNU reference binary (gyes, installed by coreutils) byte-for-byte
on all argument combinations and write-error behavior, verified by differential testing
via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Output a string repeatedly until killed or a write error occurs, matching GNU yes behavior.
- G2: Support zero or more string arguments, joining them with spaces when multiple are given.
- G3: Achieve high throughput by buffering output, avoiding per-line syscall overhead.

<!-- req: R1 -->
## R1 - Core output behavior

<!-- req: R1.1 -->
### R1.1

When no arguments are given, must output "y" followed by a newline, repeatedly, until the process is killed or a write error occurs on stdout.

<!-- req: R1.2 -->
### R1.2

When one or more arguments are given, must join them with a single space character and output the resulting string followed by a newline, repeatedly.

<!-- req: R1.3 -->
### R1.3

Arguments beginning with "-" must be passable using the "--" separator to prevent misinterpretation as flags (e.g., "yes -- --help" outputs "--help" repeatedly).

<!-- req: R1.4 -->
### R1.4

Must not read from stdin. All output goes to stdout.

<!-- req: R2 -->
## R2 - Output buffering and performance

<!-- req: R2.1 -->
### R2.1

Must buffer output to avoid per-line write syscalls. Use a bufio.Writer with a buffer of at least 8192 bytes or write in fixed-size blocks, matching the GNU implementation's approach of filling a large output buffer before calling write().

<!-- req: R2.2 -->
### R2.2

Must flush the output buffer before exiting on a write error so that the last partial buffer is delivered to the pipe reader.

<!-- req: R3 -->
## R3 - Exit codes and signal handling

<!-- req: R3.1 -->
### R3.1

Must exit 0 when terminated by SIGPIPE (the normal case when piped to a program that closes its stdin).

<!-- req: R3.2 -->
### R3.2

Must exit 1 when a write error other than EPIPE occurs on stdout.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully without printing an error message to stderr. The default Go SIGPIPE behavior (exit silently) is acceptable if it matches the reference binary's exit code.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must pipe the output of both the Go binary and the reference binary through "head -n N" and compare the captured output byte-for-byte via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: no arguments (default 'y'), single argument, multiple arguments joined with spaces, arguments after '--' separator, and empty string argument.

<!-- req: R4.3 -->
### R4.3

Tests must verify exit code behavior when stdout is closed early (SIGPIPE case).

<!-- field: non_goals -->
## Non-goals

- cmd/yes does not implement any flags beyond --help and --version.
- cmd/yes does not read from stdin or accept input from any source other than command-line arguments.
- cmd/yes does not implement a line-count limit; it runs until killed or a write error occurs.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

yes | head -n 5 produces five lines of 'y', matching gyes | head -n 5 byte-for-byte.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC2 -->
### AC2

yes hello world | head -n 3 produces three lines of 'hello world', matching gyes.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC3 -->
### AC3

yes -- --help | head -n 1 produces '--help', matching gyes.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R4.1](#r41)

<!-- ac: AC4 -->
### AC4

Differential test against gyes passes for default, single-arg, multi-arg, and '--' separator cases.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC5 -->
### AC5

cmd/yes compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
