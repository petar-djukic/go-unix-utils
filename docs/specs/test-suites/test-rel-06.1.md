---
id: test-rel-06.1
title: "Test Suite: rel06.1 — environment and identity (env, printenv, id, whoami, groups)"
release: rel06.1
---

<!-- field: traces -->
## Traces

- [rel06.1-uc001-env](../use-cases/rel06.1-uc001-env.md)
- [rel06.1-uc002-printenv](../use-cases/rel06.1-uc002-printenv.md)
- [rel06.1-uc003-id](../use-cases/rel06.1-uc003-id.md)
- [rel06.1-uc004-whoami](../use-cases/rel06.1-uc004-whoami.md)
- [rel06.1-uc005-groups](../use-cases/rel06.1-uc005-groups.md)
- [srd039-env](../software-requirements/srd039-env.md) [R1](../software-requirements/srd039-env.md#r1---default-behavior)
- [srd039-env](../software-requirements/srd039-env.md) [R2](../software-requirements/srd039-env.md#r2---environment-modification)
- [srd039-env](../software-requirements/srd039-env.md) [R3](../software-requirements/srd039-env.md#r3---output-formatting-and-exit-codes)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [R1](../software-requirements/srd040-printenv.md#r1---default-behavior)
- [srd040-printenv](../software-requirements/srd040-printenv.md) [R2](../software-requirements/srd040-printenv.md#r2---output-formatting-and-exit-codes)
- [srd041-id](../software-requirements/srd041-id.md) [R1](../software-requirements/srd041-id.md#r1---default-output)
- [srd041-id](../software-requirements/srd041-id.md) [R2](../software-requirements/srd041-id.md#r2---selection-flags)
- [srd041-id](../software-requirements/srd041-id.md) [R3](../software-requirements/srd041-id.md#r3---modifier-flags-and-named-user-support)
- [srd042-whoami](../software-requirements/srd042-whoami.md) [R1](../software-requirements/srd042-whoami.md#r1---default-behavior)
- [srd042-whoami](../software-requirements/srd042-whoami.md) [R2](../software-requirements/srd042-whoami.md#r2---error-handling)
- [srd043-groups](../software-requirements/srd043-groups.md) [R1](../software-requirements/srd043-groups.md#r1---default-behavior)
- [srd043-groups](../software-requirements/srd043-groups.md) [R2](../software-requirements/srd043-groups.md#r2---output-format)

<!-- field: preconditions -->
## Preconditions

- All binaries exist in ./bin/ (built via mage build).
- Reference binaries genv, gprintenv, gid, gwhoami, ggroups are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.

<!-- field: test_cases -->
## Test cases

<!-- case: env_print_all -->
### env_print_all

env with no arguments prints all environment variables.

<!-- field: family -->
#### Family

env

<!-- field: expected_note -->
#### Expected note

Normalization: sort lines.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: all inherited environment variables, one per line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd039-env](../software-requirements/srd039-env.md) [R1.1](../software-requirements/srd039-env.md#r11)

<!-- case: env_set_and_run -->
### env_set_and_run

env NAME=VALUE command sets the variable for the child process.

<!-- field: family -->
#### Family

env

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. MY_TEST_VAR=hello
  1. printenv
  1. MY_TEST_VAR
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hello
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd039-env](../software-requirements/srd039-env.md) [R2.1](../software-requirements/srd039-env.md#r21)

<!-- case: env_unset -->
### env_unset

env -u NAME removes the named variable from the environment.

<!-- field: family -->
#### Family

env

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -u
  1. HOME
  1. printenv
  1. HOME
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd039-env](../software-requirements/srd039-env.md) [R2.2](../software-requirements/srd039-env.md#r22)

<!-- case: env_ignore_inherited -->
### env_ignore_inherited

env -i starts with an empty environment; only explicitly set variables appear.

<!-- field: family -->
#### Family

env

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
  1. MY_VAR=only
  1. env
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: MY_VAR=only
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd039-env](../software-requirements/srd039-env.md) [R3.1](../software-requirements/srd039-env.md#r31)

<!-- case: printenv_all -->
### printenv_all

printenv with no arguments prints all environment variables.

<!-- field: family -->
#### Family

printenv

<!-- field: expected_note -->
#### Expected note

Normalization: sort lines.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: all inherited environment variables, one per line
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd040-printenv](../software-requirements/srd040-printenv.md) [R1.1](../software-requirements/srd040-printenv.md#r11)

<!-- case: printenv_specific -->
### printenv_specific

printenv HOME prints the value of the HOME variable.

<!-- field: family -->
#### Family

printenv

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. HOME
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: value of HOME followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd040-printenv](../software-requirements/srd040-printenv.md) [R1.2](../software-requirements/srd040-printenv.md#r12)

<!-- case: printenv_missing -->
### printenv_missing

printenv for a variable that does not exist exits with code 1.

<!-- field: family -->
#### Family

printenv

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. DOES_NOT_EXIST_XYZZY
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd040-printenv](../software-requirements/srd040-printenv.md) [R1.3](../software-requirements/srd040-printenv.md#r13)

<!-- case: printenv_null_delimited -->
### printenv_null_delimited

printenv -0 uses NUL instead of newline as the delimiter.

<!-- field: family -->
#### Family

printenv

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-0"
  1. HOME
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: value of HOME followed by NUL byte
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd040-printenv](../software-requirements/srd040-printenv.md) [R2.1](../software-requirements/srd040-printenv.md#r21)

<!-- case: id_default -->
### id_default

id with no arguments prints uid=N(name) gid=N(name) groups=... format.

<!-- field: family -->
#### Family

id

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: uid=N(name) gid=N(name) groups=N(name),... followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd041-id](../software-requirements/srd041-id.md) [R1.1](../software-requirements/srd041-id.md#r11)

<!-- case: id_user_only -->
### id_user_only

id -u prints just the numeric user ID.

<!-- field: family -->
#### Family

id

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -u
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: numeric UID followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd041-id](../software-requirements/srd041-id.md) [R2.1](../software-requirements/srd041-id.md#r21)

<!-- case: id_user_name -->
### id_user_name

id -un prints the username corresponding to the effective UID.

<!-- field: family -->
#### Family

id

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -un
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: username followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd041-id](../software-requirements/srd041-id.md) [R2.2](../software-requirements/srd041-id.md#r22)

<!-- case: id_groups -->
### id_groups

id -G prints space-separated supplementary group IDs.

<!-- field: family -->
#### Family

id

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -G
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: space-separated numeric group IDs followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd041-id](../software-requirements/srd041-id.md) [R3.1](../software-requirements/srd041-id.md#r31)

<!-- case: whoami_default -->
### whoami_default

whoami prints the effective username.

<!-- field: family -->
#### Family

whoami

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: effective username followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd042-whoami](../software-requirements/srd042-whoami.md) [R1.1](../software-requirements/srd042-whoami.md#r11)

<!-- case: whoami_matches_id -->
### whoami_matches_id

whoami output matches id -un output.

<!-- field: family -->
#### Family

whoami

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: same output as id -un
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd042-whoami](../software-requirements/srd042-whoami.md) [R2.1](../software-requirements/srd042-whoami.md#r21)

<!-- case: groups_default -->
### groups_default

groups with no arguments prints groups for the current user.

<!-- field: family -->
#### Family

groups

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: space-separated group names followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd043-groups](../software-requirements/srd043-groups.md) [R1.1](../software-requirements/srd043-groups.md#r11)

<!-- case: groups_named_user -->
### groups_named_user

groups with a username argument prints groups for that user.

<!-- field: family -->
#### Family

groups

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. root
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: space-separated group names for root followed by newline
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd043-groups](../software-requirements/srd043-groups.md) [R2.1](../software-requirements/srd043-groups.md#r21)
