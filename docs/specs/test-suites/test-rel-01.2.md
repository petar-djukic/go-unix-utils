---
id: test-rel-01.2
title: "Test Suite: rel01.2 — sponge specification and differential test"
release: rel01.2
---

<!-- field: traces -->
## Traces

- [rel01.2-uc001-sponge](../use-cases/rel01.2-uc001-sponge.md)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1](../software-requirements/srd007-sponge.md#r1---core-soak-before-write-contract)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R2](../software-requirements/srd007-sponge.md#r2---output-file-handling)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R3](../software-requirements/srd007-sponge.md#r3---append-mode--a)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R4](../software-requirements/srd007-sponge.md#r4---passthrough-mode-no-output-filename)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R5](../software-requirements/srd007-sponge.md#r5---exit-codes-and-error-handling)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R6](../software-requirements/srd007-sponge.md#r6---differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/sponge exists (built via mage build).
- Reference binary sponge is installed via Homebrew (moreutils) and on PATH.
- Tests are run via go test ./cmd/sponge/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- sponge: each test creates an isolated temp directory. Comparison is on output file content (srd001-testutils R5) for tests with an output filename. Passthrough mode tests compare stdout byte-for-byte.

<!-- field: test_cases -->
## Test cases

<!-- case: sponge_small_stdin_to_file -->
### sponge_small_stdin_to_file

100 lines piped to sponge with an output filename; compare output file content.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. outfile.txt
- stdin: seq 1 100 output (lines 1 through 100, each followed by newline)
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file outfile.txt contains "100 lines, 1\n through 100\n"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1.1](../software-requirements/srd007-sponge.md#r11)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1.2](../software-requirements/srd007-sponge.md#r12)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R2.1](../software-requirements/srd007-sponge.md#r21)

<!-- case: sponge_soak_before_write -->
### sponge_soak_before_write

Same input and output file (cat file | sponge file). Output must equal input, proving sponge did not truncate before reading. Setup: data.txt contains "line1\nline2\nline3\n", Pipeline: cat data.txt | sponge data.txt

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. data.txt
- stdin: content of data.txt (fed via 'cat data.txt')
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file data.txt contains "line1\nline2\nline3\n"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1.1](../software-requirements/srd007-sponge.md#r11)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R2.5](../software-requirements/srd007-sponge.md#r25)

<!-- case: sponge_passthrough_stdout -->
### sponge_passthrough_stdout

No output filename; stdin content appears on stdout.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello world
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hello world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R4.1](../software-requirements/srd007-sponge.md#r41)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R4.3](../software-requirements/srd007-sponge.md#r43)

<!-- case: sponge_append_mode -->
### sponge_append_mode

-a flag prepends original file content before stdin content. Setup: existing.txt contains "original line\n"

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
  1. existing.txt
- stdin: appended line
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file existing.txt contains "original line\nappended line\n"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R3.1](../software-requirements/srd007-sponge.md#r31)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R3.3](../software-requirements/srd007-sponge.md#r33)

<!-- case: sponge_append_mode_no_existing_file -->
### sponge_append_mode_no_existing_file

-a with a non-existent output file behaves as default mode (creates new file). Setup: newfile.txt does not exist

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
  1. newfile.txt
- stdin: new content
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file newfile.txt contains "new content\n"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R3.2](../software-requirements/srd007-sponge.md#r32)

<!-- case: sponge_large_stdin -->
### sponge_large_stdin

Input >= 1 MB forces temp-file spill; output file content must match.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. large_out.txt
- stdin: generated payload of 1,048,576+ bytes (e.g., seq 1 50000)
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file large_out.txt contains "identical to stdin content"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1.3](../software-requirements/srd007-sponge.md#r13)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1.4](../software-requirements/srd007-sponge.md#r14)

<!-- case: sponge_output_file_exists_mode -->
### sponge_output_file_exists_mode

Existing file has mode 0640; after sponge, file mode is preserved. Setup: protected.txt exists with mode 0640 and contains "old content\n"

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. protected.txt
- stdin: new content
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file protected.txt contains "new content\n" with mode 0640
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R2.3](../software-requirements/srd007-sponge.md#r23)

<!-- case: sponge_empty_stdin -->
### sponge_empty_stdin

Zero bytes of stdin; output file created with zero bytes.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. empty_out.txt
- stdin: ""
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: expected file empty_out.txt contains ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd007-sponge](../software-requirements/srd007-sponge.md) [R1.1](../software-requirements/srd007-sponge.md#r11)
- [srd007-sponge](../software-requirements/srd007-sponge.md) [R2.1](../software-requirements/srd007-sponge.md#r21)
