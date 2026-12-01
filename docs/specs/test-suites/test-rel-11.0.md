---
id: test-rel-11.0
title: "Test Suite: rel11.0 — mkfifo, mknod, nice, nohup"
release: rel11.0
---

<!-- field: traces -->
## Traces

- [rel11.0-uc001-mkfifo](../use-cases/rel11.0-uc001-mkfifo.md)
- [rel11.0-uc002-mknod](../use-cases/rel11.0-uc002-mknod.md)
- [rel11.0-uc003-nice](../use-cases/rel11.0-uc003-nice.md)
- [rel11.0-uc004-nohup](../use-cases/rel11.0-uc004-nohup.md)
- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [R1](../software-requirements/srd092-mkfifo.md#r1---fifo-creation)
- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [R2](../software-requirements/srd092-mkfifo.md#r2---exit-codes-and-sigpipe)
- [srd093-mknod](../software-requirements/srd093-mknod.md) [R1](../software-requirements/srd093-mknod.md#r1---special-file-creation)
- [srd093-mknod](../software-requirements/srd093-mknod.md) [R2](../software-requirements/srd093-mknod.md#r2---exit-codes-and-sigpipe)
- [srd094-nice](../software-requirements/srd094-nice.md) [R1](../software-requirements/srd094-nice.md#r1---priority-adjustment)
- [srd094-nice](../software-requirements/srd094-nice.md) [R2](../software-requirements/srd094-nice.md#r2---exit-codes)
- [srd095-nohup](../software-requirements/srd095-nohup.md) [R1](../software-requirements/srd095-nohup.md#r1---sighup-immunity-and-output-redirection)
- [srd095-nohup](../software-requirements/srd095-nohup.md) [R2](../software-requirements/srd095-nohup.md#r2---exit-codes)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gmkfifo, gmknod, gnice, gnohup (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: mkfifo_basic -->
### mkfifo_basic

mkfifo creates a named pipe

<!-- field: family -->
#### Family

mkfifo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. testpipe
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

- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [R1.1](../software-requirements/srd092-mkfifo.md#r11)

<!-- case: mkfifo_mode -->
### mkfifo_mode

mkfifo -m 600 creates a FIFO with restricted permissions

<!-- field: family -->
#### Family

mkfifo

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
  1. "600"
  1. testpipe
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

- [srd092-mkfifo](../software-requirements/srd092-mkfifo.md) [R1.3](../software-requirements/srd092-mkfifo.md#r13)

<!-- case: mknod_fifo -->
### mknod_fifo

mknod pipe1 p creates a FIFO

<!-- field: family -->
#### Family

mknod

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. pipe1
  1. p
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

- [srd093-mknod](../software-requirements/srd093-mknod.md) [R1.1](../software-requirements/srd093-mknod.md#r11)

<!-- case: mknod_mode -->
### mknod_mode

mknod -m 644 pipe1 p creates a FIFO with mode 644

<!-- field: family -->
#### Family

mknod

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
  1. "644"
  1. pipe1
  1. p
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

- [srd093-mknod](../software-requirements/srd093-mknod.md) [R1.2](../software-requirements/srd093-mknod.md#r12)

<!-- case: nice_default -->
### nice_default

nice echo hello runs with default +10 adjustment

<!-- field: family -->
#### Family

nice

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

- [srd094-nice](../software-requirements/srd094-nice.md) [R1.1](../software-requirements/srd094-nice.md#r11)
- [srd094-nice](../software-requirements/srd094-nice.md) [R1.4](../software-requirements/srd094-nice.md#r14)

<!-- case: nice_custom -->
### nice_custom

nice -n 5 echo hello adjusts by 5

<!-- field: family -->
#### Family

nice

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "5"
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

- [srd094-nice](../software-requirements/srd094-nice.md) [R1.2](../software-requirements/srd094-nice.md#r12)

<!-- case: nice_no_command -->
### nice_no_command

nice with no command prints current nice value

<!-- field: family -->
#### Family

nice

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

- [srd094-nice](../software-requirements/srd094-nice.md) [R1.3](../software-requirements/srd094-nice.md#r13)

<!-- case: nohup_basic -->
### nohup_basic

nohup echo hello runs immune to SIGHUP

<!-- field: family -->
#### Family

nohup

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

- [srd095-nohup](../software-requirements/srd095-nohup.md) [R1.1](../software-requirements/srd095-nohup.md#r11)
- [srd095-nohup](../software-requirements/srd095-nohup.md) [R1.4](../software-requirements/srd095-nohup.md#r14)

<!-- case: nohup_missing_command -->
### nohup_missing_command

nohup nonexistent exits 127

<!-- field: family -->
#### Family

nohup

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. nonexistent_command_xyz
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 127
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd095-nohup](../software-requirements/srd095-nohup.md) [R2.2](../software-requirements/srd095-nohup.md#r22)
