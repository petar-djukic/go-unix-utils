---
id: srd020-echo
title: "cmd/echo: Display a Line of Text"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

The macOS BSD echo differs from GNU echo in escape sequence handling and flag interpretation.
Scripts that rely on GNU echo's -e flag for escape sequences or the -n flag to suppress
the trailing newline behave differently on macOS. The Go implementation must match the
Homebrew GNU reference binary (gecho, installed by coreutils) byte-for-byte on all flag
and argument combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Output the given arguments to stdout, joined by spaces and followed by a newline, matching GNU echo behavior.
- G2: Support -n to suppress the trailing newline.
- G3: Support -e to interpret backslash escape sequences in the output string.
- G4: Support -E to disable escape interpretation (the default; provided for explicit override of -e).

<!-- req: R1 -->
## R1 - Core output behavior

<!-- req: R1.1 -->
### R1.1

Must write each argument to stdout, separated by single space characters, followed by a newline character.

<!-- req: R1.2 -->
### R1.2

When given no arguments, must write only a newline character to stdout.

<!-- req: R1.3 -->
### R1.3

-n must suppress the trailing newline. Output ends at the last argument character with no newline appended.

<!-- req: R1.4 -->
### R1.4

Arguments beginning with "-" must be passed through as literal text when they are not recognized flags (-n, -e, -E). Unrecognized flags are treated as positional arguments.

<!-- req: R2 -->
## R2 - Escape sequence interpretation (-e, -E)

<!-- req: R2.1 -->
### R2.1

-e must enable interpretation of the following backslash sequences: \\  (backslash), \a (alert/BEL, 0x07), \b (backspace, 0x08), \c (suppress all further output including the trailing newline), \e (escape, 0x1B), \f (form feed, 0x0C), \n (newline, 0x0A), \r (carriage return, 0x0D), \t (horizontal tab, 0x09), \v (vertical tab, 0x0B), \0NNN (octal value NNN, 1-3 digits), \xHH (hex value HH, 1-2 digits).

<!-- req: R2.2 -->
### R2.2

\c with -e terminates output immediately: no further characters, no trailing newline, regardless of remaining arguments.

<!-- req: R2.3 -->
### R2.3

-E must disable escape interpretation. When -E is active, backslash sequences are written literally. -E is the default; specifying -E explicitly is a no-op when -e has not been given.

<!-- req: R2.4 -->
### R2.4

When both -e and -E are given, the last one on the command line takes precedence.

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 on successful output.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when a write error occurs on stdout.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) when stdout is closed by a downstream consumer, using pkg/sys.InstallSIGPIPEHandler.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare Go echo output against gecho byte-for-byte via pkg/testutils.RunDiffTests.

<!-- req: R4.2 -->
### R4.2

Tests must cover: no arguments, single argument, multiple arguments, -n flag, -e with each supported escape sequence, -E flag, combined -n -e, and arguments starting with '-'.

<!-- req: R4.3 -->
### R4.3

Tests must use LC_ALL=C to eliminate locale-dependent divergence.

<!-- field: non_goals -->
## Non-goals

- cmd/echo does not implement --help or --version (GNU echo does not process these as flags either; they are printed as literals).
- cmd/echo does not implement XSI-compliant echo behavior (no -n suppression of escape warning).
- cmd/echo does not read from stdin.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo hello world produces 'hello world\n', matching gecho hello world byte-for-byte.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

echo -n hello produces 'hello' with no trailing newline, matching gecho -n hello.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R1.4](#r14)
- [R4.2](#r42)

<!-- ac: AC3 -->
### AC3

echo -e 'a\tb\nc' produces a tab between a and b and a newline between b and c, matching gecho -e.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

echo -e 'before\cafter' produces 'before' only with no trailing newline, matching gecho -e.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gecho passes for all flag combinations on the required test cases.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC6 -->
### AC6

cmd/echo compiles with no warnings under golangci-lint.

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
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
