---
id: srd104-test
title: "cmd/test: Evaluate Conditional Expressions"
---

<!-- field: problem -->
## Problem

macOS ships test (and [) but the GNU version has specific behavior for multi-argument
expressions and parenthesized groups. The Go implementation must match the Homebrew GNU
reference binary (gtest, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Evaluate conditional expressions and exit with status 0 (true) or 1 (false).
- G2: Support file tests, string tests, and integer comparisons.
- G3: Support logical operators (-a, -o, !) and parenthesized groups.
- G4: Verify functional parity against gtest via differential testing.

<!-- req: R1 -->
## R1 - File tests

<!-- req: R1.1 -->
### R1.1

Must support file test operators: -e (exists), -f (regular file), -d (directory), -s (non-empty), -r (readable), -w (writable), -x (executable), -L or -h (symlink), -b (block special), -c (character special), -p (named pipe), -S (socket), -g (setgid), -u (setuid), -k (sticky), -G (owned by effective GID), -O (owned by effective UID), -t FD (terminal).

<!-- req: R1.2 -->
### R1.2

Must support file comparison operators: FILE1 -nt FILE2 (newer than), FILE1 -ot FILE2 (older than), FILE1 -ef FILE2 (same device and inode).

<!-- req: R2 -->
## R2 - String and integer tests

<!-- req: R2.1 -->
### R2.1

Must support string operators: -z STRING (zero length), -n STRING (non-zero length), STRING1 = STRING2 (equal), STRING1 != STRING2 (not equal), STRING (non-empty).

<!-- req: R2.2 -->
### R2.2

Must support integer comparison operators: INT1 -eq INT2, -ne, -lt, -le, -gt, -ge.

<!-- req: R3 -->
## R3 - Logical operators

<!-- req: R3.1 -->
### R3.1

Must support logical operators: ! EXPR (not), EXPR1 -a EXPR2 (and), EXPR1 -o EXPR2 (or), ( EXPR ) (grouping). Parentheses must be escaped or quoted by the shell.

<!-- req: R3.2 -->
### R3.2

Must exit 0 when the expression evaluates to true, 1 when false, and 2 on syntax errors.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 (true), 1 (false), or 2 (error).

<!-- req: R4.2 -->
### R4.2

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/test does not implement == (use = for string equality, matching POSIX).
- cmd/test does not implement regex matching (=~).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

test -f /etc/passwd exits 0, matching gtest.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

test 1 -eq 1 exits 0, test 1 -eq 2 exits 1, matching gtest.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

test ! -d /nonexistent exits 0, matching gtest.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC4 -->
### AC4

Differential test against gtest passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)

<!-- ac: AC5 -->
### AC5

cmd/test compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
