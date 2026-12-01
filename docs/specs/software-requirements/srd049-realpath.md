---
id: srd049-realpath
title: "cmd/realpath: Print Resolved Absolute Paths"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Build systems and deployment scripts resolve symbolic links and relative path components
to obtain canonical absolute paths. realpath handles symlink chains, . and .. components,
and missing path segments depending on mode flags. The Go implementation must match the
Homebrew GNU reference binary (grealpath, installed by coreutils) byte-for-byte on stdout
and exit code, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the resolved absolute pathname for each argument, one per line.
- G2: Support existence modes (-e, -m) and symlink resolution control (-s).
- G3: Support relative path output via --relative-to and --relative-base.

<!-- req: R1 -->
## R1 - Default behavior and existence modes

<!-- req: R1.1 -->
### R1.1

When invoked with one or more path arguments and no flags, must resolve each path to its canonical absolute form (all symlinks resolved, no . or .. components) and print one per line, exiting 0.

<!-- req: R1.2 -->
### R1.2

If the resolved path does not exist by default, must print an error to stderr and exit 1 for that operand.

<!-- req: R1.3 -->
### R1.3

-e (--canonicalize-existing) requires that every component of the path exists. If any component is missing, must print an error to stderr and exit 1.

<!-- req: R1.4 -->
### R1.4

-m (--canonicalize-missing) requires no component to exist. Must resolve as far as possible and construct the remainder without checking existence.

<!-- req: R1.5 -->
### R1.5

-s (--strip, --no-symlinks) must not resolve symlinks; only clean . and .. components and prepend the working directory for relative paths.

<!-- req: R2 -->
## R2 - Relative path output

<!-- req: R2.1 -->
### R2.1

--relative-to=DIR must print each resolved path relative to DIR instead of as an absolute path.

<!-- req: R2.2 -->
### R2.2

--relative-base=DIR must print paths relative to DIR when the resolved path starts with DIR; otherwise print the absolute path.

<!-- req: R2.3 -->
### R2.3

When both --relative-to and --relative-base are specified, --relative-to is applied only if the path starts with --relative-base.

<!-- req: R3 -->
## R3 - Error handling

<!-- req: R3.1 -->
### R3.1

If no operand is provided, must print a usage error to stderr and exit 1.

<!-- req: R3.2 -->
### R3.2

Unknown flags must produce an error message to stderr and exit 1.

<!-- req: R3.3 -->
### R3.3

When multiple paths are given and some fail, must print errors for the failing paths and exit 1 (but still print successful resolutions).

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (grealpath) via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: default resolution, -e with existing and missing paths, -m with missing paths, -s without symlink resolution, --relative-to, --relative-base, multiple operands with mixed success, and error cases.

<!-- req: R4.3 -->
### R4.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/realpath does not create files or directories.
- cmd/realpath does not modify symbolic links.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/realpath /tmp prints the canonical path, matching grealpath.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

go run ./cmd/realpath -e /nonexistent exits 1 with an error, matching grealpath.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC3 -->
### AC3

go run ./cmd/realpath -m /nonexistent/foo prints the constructed path, matching grealpath.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

Differential test against grealpath passes for all flag combinations and error cases.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC5 -->
### AC5

cmd/realpath compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
