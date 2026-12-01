---
id: srd114-vidir
title: "cmd/vidir: Edit a Directory in a Text Editor"
---

<!-- field: problem -->
## Problem

vidir (from moreutils) allows batch renaming and deletion of files by editing a
directory listing in a text editor. The Go implementation must match the Homebrew
reference binary (vidir, installed by moreutils) in behavior, verified by differential
testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: List files in a directory, open the listing in an editor, and apply renames/deletions.
- G2: Verify functional parity against the reference vidir binary via differential testing.

<!-- req: R1 -->
## R1 - Directory editing

<!-- req: R1.1 -->
### R1.1

Must list files from the specified directory (or current directory if none given), or from stdin if piped, with each line formatted as "NUMBER\tFILENAME". Must open this listing in the editor specified by $EDITOR (default vi).

<!-- req: R1.2 -->
### R1.2

After the editor exits, must compare the edited listing with the original. Deleted lines cause the corresponding file to be removed. Changed filenames cause the file to be renamed.

<!-- req: R1.3 -->
### R1.3

Must process renames before deletions to avoid conflicts. Must create parent directories for renames that move files to new paths.

<!-- req: R1.4 -->
### R1.4

-v or --verbose must print each action (rename, delete) to stderr.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 on success. Must exit 1 when the editor exits non-zero or a rename/delete fails.

<!-- req: R2.2 -->
### R2.2

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/vidir does not implement recursive directory editing.
- cmd/vidir does not support undo.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

vidir lists files with tab-separated numbers and names, matching reference.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

vidir applies renames and deletions from edited listing, matching reference.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

cmd/vidir compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
