---
id: test-rel-10.1
title: "Test Suite: rel10.1 — chmod, chgrp, chown"
release: rel10.1
---

<!-- field: traces -->
## Traces

- [rel10.1-uc001-chmod](../use-cases/rel10.1-uc001-chmod.md)
- [rel10.1-uc002-chgrp](../use-cases/rel10.1-uc002-chgrp.md)
- [rel10.1-uc003-chown](../use-cases/rel10.1-uc003-chown.md)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [R1](../software-requirements/srd089-chmod.md#r1---mode-specification)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [R2](../software-requirements/srd089-chmod.md#r2---recursive-and-output-control)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [R3](../software-requirements/srd089-chmod.md#r3---special-mode-bits-and-reference)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [R4](../software-requirements/srd089-chmod.md#r4---exit-codes-and-sigpipe)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [R1](../software-requirements/srd090-chgrp.md#r1---group-ownership-change)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [R2](../software-requirements/srd090-chgrp.md#r2---recursive-and-symlink-handling)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [R3](../software-requirements/srd090-chgrp.md#r3---output-control-and-exit-codes)
- [srd091-chown](../software-requirements/srd091-chown.md) [R1](../software-requirements/srd091-chown.md#r1---ownership-specification)
- [srd091-chown](../software-requirements/srd091-chown.md) [R2](../software-requirements/srd091-chown.md#r2---recursive-and-symlink-handling)
- [srd091-chown](../software-requirements/srd091-chown.md) [R3](../software-requirements/srd091-chown.md#r3---output-control-and-exit-codes)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: gchmod, gchgrp, gchown (coreutils package)
- Tests use LC_ALL=C for deterministic output
- Tests run with sufficient permissions for ownership changes (may require root for chown)

<!-- field: test_cases -->
## Test cases

<!-- case: chmod_octal -->
### chmod_octal

chmod 755 sets permissions to rwxr-xr-x

<!-- field: family -->
#### Family

chmod

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "755"
  1. testfile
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

- [srd089-chmod](../software-requirements/srd089-chmod.md) [R1.1](../software-requirements/srd089-chmod.md#r11)
- [srd089-chmod](../software-requirements/srd089-chmod.md) [R1.3](../software-requirements/srd089-chmod.md#r13)

<!-- case: chmod_symbolic -->
### chmod_symbolic

chmod u+x,go-w applies symbolic mode

<!-- field: family -->
#### Family

chmod

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. u+x,go-w
  1. testfile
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

- [srd089-chmod](../software-requirements/srd089-chmod.md) [R1.2](../software-requirements/srd089-chmod.md#r12)

<!-- case: chmod_recursive -->
### chmod_recursive

chmod -R 644 changes permissions recursively

<!-- field: family -->
#### Family

chmod

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -R
  1. "644"
  1. testdir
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

- [srd089-chmod](../software-requirements/srd089-chmod.md) [R2.1](../software-requirements/srd089-chmod.md#r21)

<!-- case: chmod_verbose -->
### chmod_verbose

chmod -v 644 prints diagnostic for each file

<!-- field: family -->
#### Family

chmod

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -v
  1. "644"
  1. testfile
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

- [srd089-chmod](../software-requirements/srd089-chmod.md) [R2.2](../software-requirements/srd089-chmod.md#r22)

<!-- case: chgrp_basic -->
### chgrp_basic

chgrp staff file changes group

<!-- field: family -->
#### Family

chgrp

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. staff
  1. testfile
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

- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [R1.1](../software-requirements/srd090-chgrp.md#r11)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [R1.3](../software-requirements/srd090-chgrp.md#r13)

<!-- case: chgrp_recursive -->
### chgrp_recursive

chgrp -R staff dir changes group recursively

<!-- field: family -->
#### Family

chgrp

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -R
  1. staff
  1. testdir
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

- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [R2.1](../software-requirements/srd090-chgrp.md#r21)

<!-- case: chown_owner_group -->
### chown_owner_group

chown user:staff file changes owner and group

<!-- field: family -->
#### Family

chown

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. user:staff
  1. testfile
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

- [srd091-chown](../software-requirements/srd091-chown.md) [R1.1](../software-requirements/srd091-chown.md#r11)
- [srd091-chown](../software-requirements/srd091-chown.md) [R1.2](../software-requirements/srd091-chown.md#r12)

<!-- case: chown_group_only -->
### chown_group_only

chown :staff file changes only group

<!-- field: family -->
#### Family

chown

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. :staff
  1. testfile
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

- [srd091-chown](../software-requirements/srd091-chown.md) [R1.1](../software-requirements/srd091-chown.md#r11)

<!-- case: chown_recursive -->
### chown_recursive

chown -R user dir changes owner recursively

<!-- field: family -->
#### Family

chown

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -R
  1. user
  1. testdir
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

- [srd091-chown](../software-requirements/srd091-chown.md) [R2.1](../software-requirements/srd091-chown.md#r21)
