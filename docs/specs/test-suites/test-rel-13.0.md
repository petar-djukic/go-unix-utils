---
id: test-rel-13.0
title: "Test Suite: rel13.0 — df, dir, vdir, dircolors"
release: rel13.0
---

<!-- field: traces -->
## Traces

- [rel13.0-uc001-df](../use-cases/rel13.0-uc001-df.md)
- [rel13.0-uc002-dir](../use-cases/rel13.0-uc002-dir.md)
- [rel13.0-uc003-vdir](../use-cases/rel13.0-uc003-vdir.md)
- [rel13.0-uc004-dircolors](../use-cases/rel13.0-uc004-dircolors.md)
- [srd106-df](../software-requirements/srd106-df.md) [R1](../software-requirements/srd106-df.md#r1---default-output-formatting)
- [srd106-df](../software-requirements/srd106-df.md) [R2](../software-requirements/srd106-df.md#r2---human-readable-and-si-output)
- [srd106-df](../software-requirements/srd106-df.md) [R3](../software-requirements/srd106-df.md#r3---filesystem-type-inode-display-and-column-selection)
- [srd107-dir](../software-requirements/srd107-dir.md) [R1](../software-requirements/srd107-dir.md#r1---default-behavior-and-output-format)
- [srd107-dir](../software-requirements/srd107-dir.md) [R2](../software-requirements/srd107-dir.md#r2---exit-codes-and-signal-handling)
- [srd108-vdir](../software-requirements/srd108-vdir.md) [R1](../software-requirements/srd108-vdir.md#r1---default-behavior-and-output-format)
- [srd108-vdir](../software-requirements/srd108-vdir.md) [R2](../software-requirements/srd108-vdir.md#r2---exit-codes-and-signal-handling)
- [srd109-dircolors](../software-requirements/srd109-dircolors.md) [R1](../software-requirements/srd109-dircolors.md#r1---shell-output-format)
- [srd109-dircolors](../software-requirements/srd109-dircolors.md) [R2](../software-requirements/srd109-dircolors.md#r2---database-parsing)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gdf, gdir, gvdir, gdircolors (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: df_default -->
### df_default

df shows filesystem usage

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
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

- [srd106-df](../software-requirements/srd106-df.md) [R1.1](../software-requirements/srd106-df.md#r11)

<!-- case: df_human -->
### df_human

df -h shows human-readable sizes

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -h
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

- [srd106-df](../software-requirements/srd106-df.md) [R2.1](../software-requirements/srd106-df.md#r21)

<!-- case: dir_default -->
### dir_default

dir lists files in columns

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

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd107-dir](../software-requirements/srd107-dir.md) [R1.1](../software-requirements/srd107-dir.md#r11)

<!-- case: vdir_default -->
### vdir_default

vdir lists files in long format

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

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd108-vdir](../software-requirements/srd108-vdir.md) [R1.1](../software-requirements/srd108-vdir.md#r11)

<!-- case: dircolors_bourne -->
### dircolors_bourne

dircolors -b outputs Bourne shell LS_COLORS assignment

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -b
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

- [srd109-dircolors](../software-requirements/srd109-dircolors.md) [R1.1](../software-requirements/srd109-dircolors.md#r11)

<!-- case: dircolors_print_database -->
### dircolors_print_database

dircolors -p prints default color database

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -p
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

- [srd109-dircolors](../software-requirements/srd109-dircolors.md) [R1.3](../software-requirements/srd109-dircolors.md#r13)
