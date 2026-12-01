---
id: test-rel-14.0
title: "Test Suite: rel14.0 — chronic, pee, vidir"
release: rel14.0
---

<!-- field: traces -->
## Traces

- [rel14.0-uc001-chronic](../use-cases/rel14.0-uc001-chronic.md)
- [rel14.0-uc002-pee](../use-cases/rel14.0-uc002-pee.md)
- [rel14.0-uc003-vidir](../use-cases/rel14.0-uc003-vidir.md)
- [srd112-chronic](../software-requirements/srd112-chronic.md) [R1](../software-requirements/srd112-chronic.md#r1---command-execution-and-output-suppression)
- [srd112-chronic](../software-requirements/srd112-chronic.md) [R2](../software-requirements/srd112-chronic.md#r2---exit-codes-and-sigpipe)
- [srd113-pee](../software-requirements/srd113-pee.md) [R1](../software-requirements/srd113-pee.md#r1---pipe-teeing)
- [srd113-pee](../software-requirements/srd113-pee.md) [R2](../software-requirements/srd113-pee.md#r2---exit-codes-and-sigpipe)
- [srd114-vidir](../software-requirements/srd114-vidir.md) [R1](../software-requirements/srd114-vidir.md#r1---directory-editing)
- [srd114-vidir](../software-requirements/srd114-vidir.md) [R2](../software-requirements/srd114-vidir.md#r2---exit-codes-and-sigpipe)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: chronic, pee, vidir (moreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: chronic_success_suppressed -->
### chronic_success_suppressed

chronic suppresses output on success

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. echo
  1. hello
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

- [srd112-chronic](../software-requirements/srd112-chronic.md) [R1.1](../software-requirements/srd112-chronic.md#r11)

<!-- case: chronic_failure_shown -->
### chronic_failure_shown

chronic shows output on failure

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "false"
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

- [srd112-chronic](../software-requirements/srd112-chronic.md) [R1.1](../software-requirements/srd112-chronic.md#r11)
- [srd112-chronic](../software-requirements/srd112-chronic.md) [R2.1](../software-requirements/srd112-chronic.md#r21)

<!-- case: pee_two_commands -->
### pee_two_commands

pee pipes stdin to two commands

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. cat
  1. wc -c
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd113-pee](../software-requirements/srd113-pee.md) [R1.1](../software-requirements/srd113-pee.md#r11)
- [srd113-pee](../software-requirements/srd113-pee.md) [R1.3](../software-requirements/srd113-pee.md#r13)

<!-- case: vidir_list_format -->
### vidir_list_format

vidir lists files with tab-separated numbers

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. .
- stdin: null
- env:
  1. LC_ALL=C
  1. EDITOR=cat

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd114-vidir](../software-requirements/srd114-vidir.md) [R1.1](../software-requirements/srd114-vidir.md#r11)
