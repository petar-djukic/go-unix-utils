---
id: srd100-chroot
title: "cmd/chroot: Run a Command with a Different Root Directory"
---

<!-- field: problem -->
## Problem

macOS ships chroot but the GNU version supports --userspec and --groups flags. The Go
implementation must match the Homebrew GNU reference binary (gchroot, installed by
coreutils) byte-for-byte on all flag combinations, verified by differential testing
via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Change the root directory and run a command in the new root.
- G2: Support user and group specification for the chrooted process.
- G3: Verify functional parity against gchroot via differential testing.

<!-- req: R1 -->
## R1 - Chroot execution

<!-- req: R1.1 -->
### R1.1

Must call chroot(2) to change the root directory to NEWROOT, then execute COMMAND with any arguments. If no COMMAND is given, must execute ${SHELL} -i (default /bin/sh -i).

<!-- req: R1.2 -->
### R1.2

--userspec=USER:GROUP must set the UID and GID of the executed process. USER and GROUP may be names or numeric IDs.

<!-- req: R1.3 -->
### R1.3

--groups=G_LIST must set the supplementary groups of the executed process. G_LIST is a comma-separated list of group names or GIDs.

<!-- req: R2 -->
## R2 - Exit codes

<!-- req: R2.1 -->
### R2.1

Must exit with the exit status of COMMAND when COMMAND completes.

<!-- req: R2.2 -->
### R2.2

Must exit 125 when chroot itself fails. Must exit 126 when COMMAND is found but cannot be invoked. Must exit 127 when COMMAND is not found.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/chroot does not set up the chroot filesystem; the caller must prepare NEWROOT.
- cmd/chroot does not implement --skip-chdir.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

chroot /tmp /bin/echo hello runs echo in a chroot, matching gchroot.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

chroot with non-existent root exits 125, matching gchroot.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

Differential test against gchroot passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC4 -->
### AC4

cmd/chroot compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
