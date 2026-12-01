---
id: srd036-mktemp
title: "cmd/mktemp: Create Temporary Files or Directories"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts need unique temporary files and directories for safe intermediate storage.
The macOS BSD mktemp uses a different flag set and template convention than GNU mktemp.
The Go implementation must match the Homebrew GNU reference binary (gmktemp, installed by
coreutils) on flag behavior, template expansion, and exit codes, verified by differential
testing via pkg/testutils. Exact output comparison is not possible because generated names
are random; tests must verify structural properties instead.

<!-- field: goals -->
## Goals

- G1: Create a uniquely-named temporary file or directory and print its path to stdout.
- G2: Support template customization for the generated name, including suffix and directory placement.
- G3: Match GNU mktemp semantics for TMPDIR, -p, --tmpdir, and -t flag interactions.

<!-- req: R1 -->
## R1 - Default behavior

<!-- req: R1.1 -->
### R1.1

Must create a temporary file in the directory specified by the TMPDIR environment variable, or /tmp if TMPDIR is unset, and print the absolute path to stdout.

<!-- req: R1.2 -->
### R1.2

Must use a template of 'tmp.XXXXXXXXXX' when no template argument is provided, where each X is replaced by a random alphanumeric character.

<!-- req: R1.3 -->
### R1.3

When a TEMPLATE argument is provided, must replace the trailing sequence of X characters (minimum three) with random characters and create the file with that name.

<!-- req: R1.4 -->
### R1.4

Must create the file with permission mode 0600 (owner read-write only).

<!-- req: R1.5 -->
### R1.5

Must exit 0 on success and exit 1 on failure, printing an error to stderr on failure.

<!-- req: R2 -->
## R2 - Directory mode (-d, --directory)

<!-- req: R2.1 -->
### R2.1

-d or --directory must create a temporary directory instead of a file.

<!-- req: R2.2 -->
### R2.2

Must create the directory with permission mode 0700 (owner read-write-execute only).

<!-- req: R2.3 -->
### R2.3

Must print the absolute path of the created directory to stdout.

<!-- req: R3 -->
## R3 - Template and location control

<!-- req: R3.1 -->
### R3.1

-p DIR or --tmpdir=DIR must use DIR as the parent directory for the created file or directory, overriding TMPDIR.

<!-- req: R3.2 -->
### R3.2

--tmpdir without a value must use TMPDIR or /tmp as the parent directory (same as default behavior), and interpret the next argument as a template.

<!-- req: R3.3 -->
### R3.3

--suffix=SUFF must append SUFF after the random characters in the generated name. The template must not contain a slash after the X sequence when --suffix is used.

<!-- req: R3.4 -->
### R3.4

-t must treat the template as a filename prefix in the TMPDIR directory, equivalent to legacy BSD compatibility mode in GNU mktemp.

<!-- req: R3.5 -->
### R3.5

-u or --dry-run must print the name that would be created without actually creating it, and must print a warning that the option is discouraged.

<!-- req: R3.6 -->
### R3.6

-q or --quiet must suppress error messages on failure.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare exit codes and structural properties of output between the Go binary and gmktemp via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must verify structural properties: output is a valid path in the expected directory, the file or directory exists after creation, the name matches the template pattern, and permission bits match the specification.

<!-- req: R4.3 -->
### R4.3

Tests must cover: default file creation, -d directory creation, custom template, --suffix, -p with explicit directory, -t legacy mode, -u dry-run, and error cases for invalid templates.

<!-- req: R4.4 -->
### R4.4

Tests must not compare exact filenames between the Go binary and gmktemp, since random components will differ between invocations.

<!-- field: non_goals -->
## Non-goals

- cmd/mktemp does not manage the lifecycle of created files; deletion is the caller's responsibility.
- cmd/mktemp does not support creating multiple temporary files in a single invocation.
- cmd/mktemp does not read templates from stdin; all input comes from command-line arguments and environment variables.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/mktemp creates a file in /tmp matching the pattern tmp.XXXXXXXXXX and prints its path, structurally matching gmktemp output.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

go run ./cmd/mktemp -d creates a directory in /tmp with mode 0700, structurally matching gmktemp -d.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R4.3](#r43)

<!-- ac: AC3 -->
### AC3

go run ./cmd/mktemp -p /var/tmp myapp.XXXX creates a file in /var/tmp matching myapp.XXXX, structurally matching gmktemp -p /var/tmp myapp.XXXX.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R4.3](#r43)

<!-- ac: AC4 -->
### AC4

go run ./cmd/mktemp --suffix=.txt creates a file ending in .txt, structurally matching gmktemp --suffix=.txt.

<!-- field: traces -->
#### Traces

- [R3.3](#r33)
- [R4.3](#r43)

<!-- ac: AC5 -->
### AC5

Differential test against gmktemp passes for structural validation of default, -d, -p, --suffix, -t, and error cases.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)
- [R2.1](#r21)
- [R3.1](#r31)
- [R3.3](#r33)
- [R3.4](#r34)
- [R3.6](#r36)
- [R4.1](#r41)
- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/mktemp compiles with no warnings under golangci-lint.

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
- [R3.4](#r34)
- [R3.5](#r35)
- [R3.6](#r36)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
