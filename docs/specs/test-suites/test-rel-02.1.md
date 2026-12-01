---
id: test-rel-02.1
title: "Test Suite: rel02.1 — tee"
release: rel02.1
---

<!-- field: traces -->
## Traces

- [rel02.1-uc001-tee](../use-cases/rel02.1-uc001-tee.md)
- [srd017-tee](../software-requirements/srd017-tee.md) [R1](../software-requirements/srd017-tee.md#r1---core-copy-behavior)
- [srd017-tee](../software-requirements/srd017-tee.md) [R2](../software-requirements/srd017-tee.md#r2---append-mode--a-and-sigint-suppression--i)
- [srd017-tee](../software-requirements/srd017-tee.md) [R3](../software-requirements/srd017-tee.md#r3---error-handling-and-exit-codes)
- [srd017-tee](../software-requirements/srd017-tee.md) [R4](../software-requirements/srd017-tee.md#r4---differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/tee exists (built via mage build).
- Reference binary gtee is installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/tee/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- tee tests create temporary files in a test-owned directory for output verification.
- tee tests compare both stdout and output file contents between the Go and reference binaries.

<!-- field: test_cases -->
## Test cases

<!-- case: tee_passthrough -->
### tee_passthrough

tee with no file arguments copies stdin to stdout only.

<!-- field: family -->
#### Family

passthrough (no files)

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  hello
  world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  hello
  world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.2](../software-requirements/srd017-tee.md#r12)

<!-- case: tee_single_file -->
### tee_single_file

tee writes stdin to stdout and to one output file.

<!-- field: family -->
#### Family

single file

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. $TMPDIR/out.txt
- stdin:
  hello
  world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  hello
  world
- file_contents:
  - "$TMPDIR/out.txt":
    hello
    world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.1](../software-requirements/srd017-tee.md#r11)
- [srd017-tee](../software-requirements/srd017-tee.md) [R1.3](../software-requirements/srd017-tee.md#r13)

<!-- case: tee_multiple_files -->
### tee_multiple_files

tee writes identical content to two output files and stdout.

<!-- field: family -->
#### Family

multiple files

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. $TMPDIR/a.txt
  1. $TMPDIR/b.txt
- stdin:
  line1
  line2
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  line1
  line2
- file_contents:
  - "$TMPDIR/a.txt":
    line1
    line2
  - "$TMPDIR/b.txt":
    line1
    line2
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.1](../software-requirements/srd017-tee.md#r11)
- [srd017-tee](../software-requirements/srd017-tee.md) [R1.5](../software-requirements/srd017-tee.md#r15)

<!-- case: tee_append_mode -->
### tee_append_mode

tee -a appends to existing file instead of truncating.

<!-- field: family -->
#### Family

append mode

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
  1. $TMPDIR/existing.txt
- stdin: new
- env:
  1. LC_ALL=C
- setup: printf 'old\n' > $TMPDIR/existing.txt

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: new
- file_contents:
  - "$TMPDIR/existing.txt":
    old
    new
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R2.1](../software-requirements/srd017-tee.md#r21)

<!-- case: tee_truncate_default -->
### tee_truncate_default

tee without -a truncates existing file before writing.

<!-- field: family -->
#### Family

truncate by default

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. $TMPDIR/existing.txt
- stdin: replacement
- env:
  1. LC_ALL=C
- setup: printf 'original content\n' > $TMPDIR/existing.txt

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: replacement
- file_contents:
  - "$TMPDIR/existing.txt": replacement
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.3](../software-requirements/srd017-tee.md#r13)

<!-- case: tee_dash_stdout -->
### tee_dash_stdout

tee with '-' as a file argument treats it as stdout reference; output is not duplicated.

<!-- field: family -->
#### Family

dash as stdout

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-"
- stdin: data
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: data
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.4](../software-requirements/srd017-tee.md#r14)

<!-- case: tee_write_error -->
### tee_write_error

tee exits 1 when an output file cannot be opened; continues writing to other destinations.

<!-- field: family -->
#### Family

write error

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. /nonexistent-dir/file.txt
  1. $TMPDIR/good.txt
- stdin: data
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: data
- file_contents:
  - "$TMPDIR/good.txt": data
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R3.2](../software-requirements/srd017-tee.md#r32)
- [srd017-tee](../software-requirements/srd017-tee.md) [R3.3](../software-requirements/srd017-tee.md#r33)

<!-- case: tee_empty_stdin -->
### tee_empty_stdin

tee with empty stdin creates an empty output file and produces no stdout.

<!-- field: family -->
#### Family

empty stdin

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. $TMPDIR/empty.txt
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- file_contents:
  - "$TMPDIR/empty.txt": ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.1](../software-requirements/srd017-tee.md#r11)

<!-- case: tee_binary_passthrough -->
### tee_binary_passthrough

tee preserves binary data (NUL bytes, high bytes) in both stdout and output file.

<!-- field: family -->
#### Family

binary data passthrough

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. $TMPDIR/binary.out
- stdin: \x00\x01\xff\n
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: \x00\x01\xff\n
- file_contents:
  - "$TMPDIR/binary.out": \x00\x01\xff\n
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd017-tee](../software-requirements/srd017-tee.md) [R1.5](../software-requirements/srd017-tee.md#r15)
