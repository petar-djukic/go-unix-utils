---
id: srd105-stty
title: "cmd/stty: Change and Print Terminal Line Settings"
---

<!-- field: problem -->
## Problem

macOS ships a BSD stty that differs from GNU stty in output format and flag naming.
The Go implementation must match the Homebrew GNU reference binary (gstty, installed
by coreutils) byte-for-byte on all flag combinations, verified by differential testing
via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print and change terminal line settings.
- G2: Support all standard control characters, input/output/local/control mode flags.
- G3: Verify functional parity against gstty via differential testing.

<!-- req: R1 -->
## R1 - Default display

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must print a summary of current terminal settings (speed, line discipline, changed-from-default settings) matching GNU stty output format.

<!-- req: R2 -->
## R2 - All settings display

<!-- req: R2.1 -->
### R2.1

-a or --all must print all current terminal settings in a human-readable format.

<!-- req: R3 -->
## R3 - Save/restore and device

<!-- req: R3.1 -->
### R3.1

-g or --save must print all current terminal settings in a machine-readable format (stty-readable) that can be passed back as arguments to restore settings.

<!-- req: R3.2 -->
### R3.2

-F DEVICE or --file=DEVICE must operate on the specified terminal device instead of stdin.

<!-- req: R4 -->
## R4 - Change settings

<!-- req: R4.1 -->
### R4.1

Must accept setting names as arguments to enable them, and names prefixed with - to disable them (e.g., stty -echo disables echo, stty echo enables it).

<!-- req: R5 -->
## R5 - Special characters

<!-- req: R5.1 -->
### R5.1

Must support special characters: intr, quit, erase, kill, eof, eol, eol2, swtch, start, stop, susp, rprnt, werase, lnext, discard, min, time.

<!-- req: R6 -->
## R6 - Combination and speed settings

<!-- req: R6.1 -->
### R6.1

Must support combination settings: sane (reset to reasonable defaults), cooked (same as -raw), raw (set raw mode), evenp/parity (set even parity), oddp (set odd parity).

<!-- req: R6.2 -->
### R6.2

Must support speed setting: ispeed N, ospeed N, or N alone to set both input and output speed.

<!-- req: R7 -->
## R7 - Exit codes and SIGPIPE

<!-- req: R7.1 -->
### R7.1

Must exit 0 on success.

<!-- req: R7.2 -->
### R7.2

Must exit 1 on any error (invalid setting, cannot open device).

<!-- req: R7.3 -->
### R7.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/stty does not implement all obscure termios flags; it covers the commonly used set matching GNU stty output.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

stty with no arguments prints terminal settings summary, matching gstty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

stty -a prints all settings, matching gstty -a.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

stty -g prints machine-readable settings, matching gstty -g.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC4 -->
### AC4

Differential test against gstty passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R3.1](#r31)

<!-- ac: AC5 -->
### AC5

cmd/stty compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R5.1](#r51)
- [R6.1](#r61)
- [R6.2](#r62)
- [R7.1](#r71)
- [R7.2](#r72)
- [R7.3](#r73)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
