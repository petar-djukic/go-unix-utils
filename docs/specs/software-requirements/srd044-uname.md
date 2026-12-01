---
id: srd044-uname
title: "cmd/uname: Print System Information"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Scripts use uname to detect the operating system, kernel version, and hardware architecture
at runtime. The utility supports individual flags for each information field and a combined
flag (-a) that prints all fields. The Go implementation must match the Homebrew GNU reference
binary (guname, installed by coreutils) byte-for-byte on stdout and exit code, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print system information fields matching guname output for all supported flags.
- G2: Support the -a flag to print all fields in the canonical order.

<!-- req: R1 -->
## R1 - Individual information flags

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must print the kernel name (equivalent to -s) followed by a newline and exit 0.

<!-- req: R1.2 -->
### R1.2

-s must print the kernel name (e.g., Darwin, Linux).

<!-- req: R1.3 -->
### R1.3

-n must print the network node hostname.

<!-- req: R1.4 -->
### R1.4

-r must print the kernel release string.

<!-- req: R1.5 -->
### R1.5

-v must print the kernel version string.

<!-- req: R1.6 -->
### R1.6

-m must print the machine hardware name (e.g., x86_64, arm64).

<!-- req: R1.7 -->
### R1.7

-p must print the processor type, or "unknown" if not determinable.

<!-- req: R1.8 -->
### R1.8

-i must print the hardware platform, or "unknown" if not determinable.

<!-- req: R1.9 -->
### R1.9

-o must print the operating system name.

<!-- req: R2 -->
## R2 - Combined output

<!-- req: R2.1 -->
### R2.1

-a must print all fields in the order: kernel name, node name, kernel release, kernel version, machine, processor, hardware platform, operating system, separated by single spaces.

<!-- req: R2.2 -->
### R2.2

When multiple individual flags are specified (e.g., -sn), must print only the requested fields in the canonical order, space-separated, followed by a newline.

<!-- req: R3 -->
## R3 - Error handling

<!-- req: R3.1 -->
### R3.1

Must not accept any positional operands. If an operand is provided, must print an error message to stderr and exit 1.

<!-- req: R3.2 -->
### R3.2

Unknown flags must produce an error message to stderr and exit 1.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (guname) via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: default (no flags), each individual flag (-s, -n, -r, -v, -m, -p, -i, -o), -a, combinations of flags, and error cases.

<!-- req: R4.3 -->
### R4.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/uname does not set the hostname or any system information; it is read-only.
- cmd/uname does not support long-form flag names beyond --help and --version.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/uname prints the kernel name, matching guname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)
- [R1.8](#r18)
- [R1.9](#r19)

<!-- ac: AC2 -->
### AC2

go run ./cmd/uname -a prints all fields in canonical order, matching guname.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R4.2](#r42)

<!-- ac: AC3 -->
### AC3

Each individual flag (-s, -n, -r, -v, -m, -p, -i, -o) produces output matching guname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)
- [R1.8](#r18)
- [R1.9](#r19)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

Differential test against guname passes for all flag combinations and error cases.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC5 -->
### AC5

cmd/uname compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)
- [R1.8](#r18)
- [R1.9](#r19)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
