---
id: test-rel-11.1
title: "Test Suite: rel11.1 — users, who, pinky"
release: rel11.1
---

<!-- field: traces -->
## Traces

- [rel11.1-uc001-users](../use-cases/rel11.1-uc001-users.md)
- [rel11.1-uc002-who](../use-cases/rel11.1-uc002-who.md)
- [rel11.1-uc003-pinky](../use-cases/rel11.1-uc003-pinky.md)
- [srd096-users](../software-requirements/srd096-users.md) [R1](../software-requirements/srd096-users.md#r1---user-listing)
- [srd096-users](../software-requirements/srd096-users.md) [R2](../software-requirements/srd096-users.md#r2---exit-codes-and-sigpipe)
- [srd097-who](../software-requirements/srd097-who.md) [R1](../software-requirements/srd097-who.md#r1---default-user-listing)
- [srd097-who](../software-requirements/srd097-who.md) [R2](../software-requirements/srd097-who.md#r2---display-options)
- [srd097-who](../software-requirements/srd097-who.md) [R3](../software-requirements/srd097-who.md#r3---exit-codes-and-sigpipe)
- [srd098-pinky](../software-requirements/srd098-pinky.md) [R1](../software-requirements/srd098-pinky.md#r1---short-format-default)
- [srd098-pinky](../software-requirements/srd098-pinky.md) [R2](../software-requirements/srd098-pinky.md#r2---long-format-and-field-control)
- [srd098-pinky](../software-requirements/srd098-pinky.md) [R3](../software-requirements/srd098-pinky.md#r3---exit-codes-and-sigpipe)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gusers, gwho, gpinky (coreutils package)
- Tests use LC_ALL=C for deterministic output

<!-- field: test_cases -->
## Test cases

<!-- case: users_list -->
### users_list

users prints logged-in usernames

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

- [srd096-users](../software-requirements/srd096-users.md) [R1.1](../software-requirements/srd096-users.md#r11)

<!-- case: who_default -->
### who_default

who prints logged-in users with terminal and time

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

- [srd097-who](../software-requirements/srd097-who.md) [R1.1](../software-requirements/srd097-who.md#r11)

<!-- case: who_heading -->
### who_heading

who -H prints header line

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -H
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

- [srd097-who](../software-requirements/srd097-who.md) [R2.1](../software-requirements/srd097-who.md#r21)

<!-- case: who_boot -->
### who_boot

who -b prints boot time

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

- [srd097-who](../software-requirements/srd097-who.md) [R2.3](../software-requirements/srd097-who.md#r23)

<!-- case: pinky_short -->
### pinky_short

pinky prints short format user info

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

- [srd098-pinky](../software-requirements/srd098-pinky.md) [R1.1](../software-requirements/srd098-pinky.md#r11)
