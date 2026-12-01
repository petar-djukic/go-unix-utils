---
id: srd063-timeout
title: "cmd/timeout: Run a Command with a Time Limit"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Build scripts, CI pipelines, and system administration tools use timeout to run a command
with a time limit and kill it if it does not complete. The macOS BSD system has no built-in
timeout command. GNU timeout from coreutils provides duration parsing, signal selection,
and kill-after escalation. The Go implementation must match the Homebrew GNU reference
binary (gtimeout, installed by coreutils) in exit codes and signal behavior, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Run a command and kill it if it exceeds a specified duration.
- G2: Support configurable signal selection and kill-after escalation.
- G3: Support duration suffixes (s, m, h, d) and fractional values.

<!-- req: R1 -->
## R1 - Core timeout behavior

<!-- req: R1.1 -->
### R1.1

Must run COMMAND with optional ARGS and kill it with SIGTERM if it does not exit within DURATION seconds.

<!-- req: R1.2 -->
### R1.2

Must support fractional durations (e.g., timeout 0.5 command).

<!-- req: R1.3 -->
### R1.3

Must support suffix multipliers s (seconds, default), m (minutes), h (hours), d (days).

<!-- req: R1.4 -->
### R1.4

When DURATION is 0, must not impose a time limit (the command runs indefinitely).

<!-- req: R2 -->
## R2 - Signal selection and kill-after

<!-- req: R2.1 -->
### R2.1

-s SIGNAL or --signal=SIGNAL must send the specified signal instead of SIGTERM. Must accept signal names (e.g., KILL, HUP) and numeric signal values.

<!-- req: R2.2 -->
### R2.2

-k DURATION or --kill-after=DURATION must send SIGKILL if the command is still running DURATION seconds after the initial signal.

<!-- req: R2.3 -->
### R2.3

--foreground must not create a separate process group, allowing the command to use the terminal.

<!-- req: R2.4 -->
### R2.4

--preserve-status must exit with the same status as the command, even on timeout, instead of the timeout-specific exit code 124.

<!-- req: R3 -->
## R3 - Exit codes

<!-- req: R3.1 -->
### R3.1

When the command exits before the timeout, must exit with the command's exit status.

<!-- req: R3.2 -->
### R3.2

When the command is killed due to timeout, must exit 124 (unless --preserve-status is given).

<!-- req: R3.3 -->
### R3.3

When the command is killed by a signal not sent by timeout, must exit 128+signum.

<!-- req: R3.4 -->
### R3.4

When the timeout command itself fails (invalid arguments, command not found), must exit 125 for internal error or 126/127 for command execution failure.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: command completes before timeout (exit with command status), command exceeds timeout (exit 124), duration 0 (no limit), -s with named and numeric signals, -k kill-after escalation, --preserve-status, and error cases (no args, invalid duration, command not found).

<!-- req: R4.3 -->
### R4.3

Tests must use fast commands (true, false, sleep 0) and short durations to avoid slow test execution.

<!-- req: R4.4 -->
### R4.4

Tests must verify that the timed-out process is actually killed and does not remain as an orphan.

<!-- field: non_goals -->
## Non-goals

- cmd/timeout does not implement --verbose or any diagnostic output beyond error messages.
- cmd/timeout does not implement platform-specific process group management beyond what Go's os/exec provides with SysProcAttr.Setpgid.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/timeout 10 true exits 0, matching gtimeout.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R3.1](#r31)

<!-- ac: AC2 -->
### AC2

go run ./cmd/timeout 0.01 sleep 10 exits 124, matching gtimeout.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R3.2](#r32)

<!-- ac: AC3 -->
### AC3

go run ./cmd/timeout 0 sleep 0 exits 0 (no time limit), matching gtimeout.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R3.1](#r31)

<!-- ac: AC4 -->
### AC4

go run ./cmd/timeout -s KILL 0.01 sleep 10 sends SIGKILL and exits 137, matching gtimeout.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R3.3](#r33)

<!-- ac: AC5 -->
### AC5

Differential test against gtimeout passes for all cases listed in R4.2.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/timeout compiles with no warnings under golangci-lint.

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
