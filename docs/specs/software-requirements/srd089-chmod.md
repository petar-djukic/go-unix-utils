---
id: srd089-chmod
title: "cmd/chmod: Change File Mode Bits"
---

<!-- field: problem -->
## Problem

macOS ships a BSD chmod that differs from GNU chmod in recursive behavior, verbose
output, and symbolic mode parsing edge cases. The Go implementation must match the
Homebrew GNU reference binary (gchmod, installed by coreutils) byte-for-byte on all
flag combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Change file permission bits using octal or symbolic mode specifications.
- G2: Support recursive mode changes with -R.
- G3: Support verbose, changes-only, and silent output modes.
- G4: Verify functional parity against gchmod via differential testing.

<!-- req: R1 -->
## R1 - Mode specification

<!-- req: R1.1 -->
### R1.1

Must accept an octal mode (e.g., 755, 0644) and set the file's permission bits to that value.

<!-- req: R1.2 -->
### R1.2

Must accept symbolic mode specifications: [ugoa][+-=][rwxXst] with comma-separated clauses (e.g., u+x, go-w, a=rw). Must support multiple comma-separated clauses (e.g., u=rwx,go=rx).

<!-- req: R1.3 -->
### R1.3

Must process multiple FILE arguments, applying the mode change to each.

<!-- req: R1.4 -->
### R1.4

Must exit 1 when any file cannot be accessed, printing an error to stderr, and continue processing remaining files.

<!-- req: R2 -->
## R2 - Recursive and output control

<!-- req: R2.1 -->
### R2.1

-R or --recursive must change modes recursively for directories and their contents.

<!-- req: R2.2 -->
### R2.2

-v or --verbose must print a diagnostic for every file processed.

<!-- req: R2.3 -->
### R2.3

-c or --changes must print a diagnostic only for files whose mode actually changed.

<!-- req: R2.4 -->
### R2.4

-f or --silent or --quiet must suppress most error messages.

<!-- req: R3 -->
## R3 - Special mode bits and reference

<!-- req: R3.1 -->
### R3.1

Must support setuid (u+s), setgid (g+s), and sticky bit (o+t) in symbolic mode.

<!-- req: R3.2 -->
### R3.2

--reference=RFILE must set each FILE's mode to match RFILE's mode.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all files are processed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any file cannot be accessed or the mode specification is invalid.

<!-- req: R4.3 -->
### R4.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/chmod does not implement SELinux context changes.
- cmd/chmod does not implement --preserve-root (not applicable on macOS).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

chmod 755 file sets permissions to rwxr-xr-x, matching gchmod.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

chmod u+x,go-w file applies symbolic mode correctly, matching gchmod.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

chmod -R 644 dir recursively changes all files, matching gchmod -R.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

Differential test against gchmod passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)

<!-- ac: AC5 -->
### AC5

cmd/chmod compiles with no warnings under golangci-lint.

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
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
