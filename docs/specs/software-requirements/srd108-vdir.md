---
id: srd108-vdir
title: "cmd/vdir: List Directory Contents Verbosely"
---

<!-- field: problem -->
## Problem

vdir is a GNU coreutils utility equivalent to "ls -l -b". It lists directory contents in
long format with non-printable characters escaped using C-style backslash sequences.
macOS does not ship a vdir command; the Go implementation must match the Homebrew GNU
reference binary (gvdir, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

vdir shares the bulk of its logic with cmd/ls (srd008-ls). The implementation must invoke
the same listing engine with hardcoded defaults for long format (-l) and C-style escaping
(-b). vdir requires pkg/sys for SIGPIPE handling and extended file metadata.

<!-- field: goals -->
## Goals

- G1: List directory contents in long format with C-style escaping of non-printable characters, matching GNU vdir (ls -l -b) output.
- G2: Accept the same arguments as ls, with the only difference being the default format and quoting style.

<!-- req: R1 -->
## R1 - Default behavior and output format

<!-- req: R1.1 -->
### R1.1

Must list directory contents in long format (-l) by default, regardless of
whether stdout is a TTY. This matches GNU vdir behavior where -l is the default
format. Long format fields are: permissions (10 chars), nlink, owner, group, size,
mtime, name — matching the layout specified in srd008-ls R1.6 through R1.10.

<!-- req: R1.2 -->
### R1.2

Must escape non-printable characters in filenames using C-style backslash
sequences by default. This matches the -b (--escape) behavior of ls. Backslash,
newline, tab, and other control characters are printed as \\, \n, \t, and \NNN
(octal) respectively. Spaces in filenames are printed as \  (backslash space).

<!-- req: R1.3 -->
### R1.3

Must print a "total N" block count line before the directory listing, where
N = sum(fi.Blocks for all listed entries) / 2. This matches the long-format
total line behavior specified in srd008-ls R1.10.

<!-- req: R1.4 -->
### R1.4

Must sort entries in the C locale order (LC_COLLATE=C) by default. Entries whose
names start with "." are excluded unless -a or -A is given.

<!-- req: R1.5 -->
### R1.5

When no directory arguments are given, must default to the current directory (".").

<!-- req: R1.6 -->
### R1.6

Must accept all flags that ls accepts. vdir is identical to ls except for the default format (-l) and default quoting style (-b). All other behavior is inherited from ls.

<!-- req: R2 -->
## R2 - Exit codes and signal handling

<!-- req: R2.1 -->
### R2.1

Must exit 0 when all listed paths are accessed and output is written successfully.

<!-- req: R2.2 -->
### R2.2

Must exit 1 when a minor problem occurs (permission denied, file not found). Must print a diagnostic to stderr and continue processing remaining entries.

<!-- req: R2.3 -->
### R2.3

Must exit 2 when a serious problem occurs such as an invalid command-line option, matching GNU vdir (and ls) exit-code contract.

<!-- req: R2.4 -->
### R2.4

Must install a SIGPIPE handler at startup by calling pkg/sys.InstallSIGPIPEHandler() so that piping vdir output to head or other truncating consumers does not produce a broken-pipe error message.

<!-- field: non_goals -->
## Non-goals

- vdir does not add any flags beyond what ls provides; it is strictly ls with different defaults.
- Color output (--color) is not enabled by default in vdir; it must be explicitly requested.
- Multi-column format (-C) is not the default; -l is the default.
- Recursive listing (-R) is supported but not default behavior.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Default mode comparison -- gvdir and go run ./cmd/vdir on a test directory produce identical long-format output with escaped filenames. Differential tests must set LC_ALL=C.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)

<!-- ac: AC2 -->
### AC2

Total line -- gvdir and go run ./cmd/vdir produce identical 'total N' block count lines.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

Escaping -- filenames containing spaces, backslashes, newlines, and control characters are escaped identically by gvdir and the Go binary.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC4 -->
### AC4

Exit codes -- the Go binary exits 1 when given a non-existent path and exits 2 for an invalid option, matching gvdir behavior.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)

<!-- ac: AC5 -->
### AC5

cmd/vdir compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/format
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
