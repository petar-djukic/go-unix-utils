---
id: srd101-install
title: "cmd/install: Copy Files and Set Attributes"
---

<!-- field: problem -->
## Problem

macOS ships a BSD install that differs from GNU install in flag names and behavior.
GNU install copies files while setting ownership, permissions, and optionally creating
directories. The Go implementation must match the Homebrew GNU reference binary
(ginstall, installed by coreutils) byte-for-byte on all flag combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Copy files while setting ownership and permissions.
- G2: Support directory creation mode.
- G3: Support backup and stripping options.
- G4: Verify functional parity against ginstall via differential testing.

<!-- req: R1 -->
## R1 - File installation

<!-- req: R1.1 -->
### R1.1

Must copy SOURCE to DEST, setting permissions to 755 by default (or as specified by -m).

<!-- req: R1.2 -->
### R1.2

-m MODE or --mode=MODE must set the permission mode on the installed file (octal or symbolic).

<!-- req: R1.3 -->
### R1.3

-o OWNER or --owner=OWNER must set the owner of the installed file.

<!-- req: R1.4 -->
### R1.4

-g GROUP or --group=GROUP must set the group of the installed file.

<!-- req: R2 -->
## R2 - Directory creation and backup

<!-- req: R2.1 -->
### R2.1

-d or --directory must create each given directory and any missing parent directories, like mkdir -p. No file copying is performed in this mode.

<!-- req: R2.2 -->
### R2.2

-D must create all leading destination directory components, then copy SOURCE to DEST.

<!-- req: R2.3 -->
### R2.3

-b or --backup must make a backup of each existing destination file. --suffix=SUFFIX sets the backup suffix (default ~).

<!-- req: R2.4 -->
### R2.4

-v or --verbose must print the name of each file as it is installed.

<!-- req: R3 -->
## R3 - Comparison and exit codes

<!-- req: R3.1 -->
### R3.1

-C or --compare must not install if the source and destination are identical (same content and permissions). This avoids updating timestamps unnecessarily.

<!-- req: R3.2 -->
### R3.2

Must exit 0 when all files are installed successfully. Must exit 1 on any error.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/install does not implement --strip (binary stripping requires external strip tool).
- cmd/install does not implement SELinux context setting.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

install src dest copies src to dest with mode 755, matching ginstall.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

install -d dir1/dir2 creates directories, matching ginstall -d.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC3 -->
### AC3

install -m 644 src dest sets mode 644, matching ginstall.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC4 -->
### AC4

Differential test against ginstall passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)

<!-- ac: AC5 -->
### AC5

cmd/install compiles with no warnings under golangci-lint.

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

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
