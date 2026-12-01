---
id: srd085-sync
title: "cmd/sync: Synchronize Cached Writes to Persistent Storage"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS ships sync but the GNU version supports --data and --file-system flags for
selective synchronization. The Go implementation must match the Homebrew GNU reference
binary (gsync, installed by coreutils) byte-for-byte on all flag combinations, verified
by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Synchronize cached writes to persistent storage.
- G2: Support per-file and filesystem-level sync options.
- G3: Verify functional parity against gsync via differential testing.

<!-- req: R1 -->
## R1 - Synchronization modes

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must call sync(2) to flush all filesystem caches to persistent storage.

<!-- req: R1.2 -->
### R1.2

When given FILE arguments, must open each file and call fsync(2) on each to flush that file's data and metadata to storage.

<!-- req: R1.3 -->
### R1.3

-d or --data must call fdatasync(2) instead of fsync(2) on each FILE, syncing only the file's data (not metadata). Must exit 1 if no FILE is given with -d.

<!-- req: R1.4 -->
### R1.4

-f or --file-system must call sync(2) for the filesystem containing each FILE rather than syncing the individual file. Must exit 1 if no FILE is given with -f.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when all sync operations complete successfully.

<!-- req: R2.2 -->
### R2.2

Must exit 1 when any file cannot be opened or sync fails.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/sync does not implement filesystem-type-specific sync semantics beyond what the OS provides.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

sync with no arguments completes without error, matching gsync.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

sync file flushes the file to storage, matching gsync file.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

Differential test against gsync passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

cmd/sync compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
