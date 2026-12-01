---
id: test-rel-12.1
title: "Test Suite: rel12.1 — tsort, pathchk, test"
release: rel12.1
---

<!-- field: traces -->
## Traces

- [rel12.1-uc001-tsort](../use-cases/rel12.1-uc001-tsort.md)
- [rel12.1-uc002-pathchk](../use-cases/rel12.1-uc002-pathchk.md)
- [rel12.1-uc003-test](../use-cases/rel12.1-uc003-test.md)
- [srd102-tsort](../software-requirements/srd102-tsort.md) [R1](../software-requirements/srd102-tsort.md#r1---topological-sorting)
- [srd102-tsort](../software-requirements/srd102-tsort.md) [R2](../software-requirements/srd102-tsort.md#r2---exit-codes-and-sigpipe)
- [srd103-pathchk](../software-requirements/srd103-pathchk.md) [R1](../software-requirements/srd103-pathchk.md#r1---pathname-checking)
- [srd103-pathchk](../software-requirements/srd103-pathchk.md) [R2](../software-requirements/srd103-pathchk.md#r2---exit-codes-and-sigpipe)
- [srd104-test](../software-requirements/srd104-test.md) [R1](../software-requirements/srd104-test.md#r1---file-tests)
- [srd104-test](../software-requirements/srd104-test.md) [R2](../software-requirements/srd104-test.md#r2---string-and-integer-tests)
- [srd104-test](../software-requirements/srd104-test.md) [R3](../software-requirements/srd104-test.md#r3---logical-operators)
- [srd104-test](../software-requirements/srd104-test.md) [R4](../software-requirements/srd104-test.md#r4---exit-codes-and-sigpipe)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gtsort, gpathchk, gtest, gstty (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: tsort_basic -->
### tsort_basic

tsort produces topological ordering

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: a b b c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd102-tsort](../software-requirements/srd102-tsort.md) [R1.1](../software-requirements/srd102-tsort.md#r11)

<!-- case: tsort_cycle -->
### tsort_cycle

tsort detects cycle and exits 1

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: a b b a
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd102-tsort](../software-requirements/srd102-tsort.md) [R1.2](../software-requirements/srd102-tsort.md#r12)

<!-- case: pathchk_valid -->
### pathchk_valid

pathchk on valid path exits 0

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. validpath
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd103-pathchk](../software-requirements/srd103-pathchk.md) [R1.1](../software-requirements/srd103-pathchk.md#r11)

<!-- case: pathchk_posix_invalid -->
### pathchk_posix_invalid

pathchk -p on non-portable path exits 1

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -p
  1. invalid@path
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd103-pathchk](../software-requirements/srd103-pathchk.md) [R1.2](../software-requirements/srd103-pathchk.md#r12)

<!-- case: test_file_exists -->
### test_file_exists

test -f on existing file exits 0

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -f
  1. /etc/passwd
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd104-test](../software-requirements/srd104-test.md) [R1.1](../software-requirements/srd104-test.md#r11)

<!-- case: test_integer_eq -->
### test_integer_eq

test 1 -eq 1 exits 0

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "1"
  1. -eq
  1. "1"
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd104-test](../software-requirements/srd104-test.md) [R2.2](../software-requirements/srd104-test.md#r22)

<!-- case: test_not -->
### test_not

test ! -d /nonexistent exits 0

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "!"
  1. -d
  1. /nonexistent
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd104-test](../software-requirements/srd104-test.md) [R3.1](../software-requirements/srd104-test.md#r31)
