---
id: test-rel05.1
title: "Test Suite: rel05.1 — expand, unexpand"
release: rel05.1
---

<!-- field: traces -->
## Traces

- [rel05.1-uc001-expand](../use-cases/rel05.1-uc001-expand.md)
- [rel05.1-uc002-unexpand](../use-cases/rel05.1-uc002-unexpand.md)
- [srd024-expand](../software-requirements/srd024-expand.md) [R1](../software-requirements/srd024-expand.md#r1---default-tab-expansion-tab-stop-every-8-columns)
- [srd024-expand](../software-requirements/srd024-expand.md) [R2](../software-requirements/srd024-expand.md#r2---custom-tab-stops--t)
- [srd024-expand](../software-requirements/srd024-expand.md) [R3](../software-requirements/srd024-expand.md#r3---exit-codes-and-sigpipe)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R1](../software-requirements/srd025-unexpand.md#r1---default-behavior-leading-whitespace-only)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R2](../software-requirements/srd025-unexpand.md#r2---convert-all-whitespace--a)
- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R3](../software-requirements/srd025-unexpand.md#r3---custom-tab-stops--t)

<!-- field: preconditions -->
## Preconditions

- ./bin/expand and ./bin/unexpand exist (built via mage build).
- Reference binaries gexpand and gunexpand are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/expand/... ./cmd/unexpand/... which invoke RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- No normalization is applied; all outputs are compared byte-for-byte.

<!-- field: test_cases -->
## Test cases

<!-- case: expand_default_single_tab -->
### expand_default_single_tab

One tab at column 1 expands to 7 spaces (advancing to column 9).

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: a	b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a       b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R1.1](../software-requirements/srd024-expand.md#r11)

<!-- case: expand_multiple_tabs -->
### expand_multiple_tabs

Two consecutive tabs each advance to the next tab stop.

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: "\t\tx"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "                x"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R1.1](../software-requirements/srd024-expand.md#r11)
- [srd024-expand](../software-requirements/srd024-expand.md) [R1.2](../software-requirements/srd024-expand.md#r12)

<!-- case: expand_no_tabs -->
### expand_no_tabs

Input with no tabs passes through unchanged.

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: hello world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: hello world
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R1.3](../software-requirements/srd024-expand.md#r13)

<!-- case: expand_tab_interval_4 -->
### expand_tab_interval_4

-t 4 sets tab stops every 4 columns.

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. "4"
- stdin: a	b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a   b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R2.1](../software-requirements/srd024-expand.md#r21)

<!-- case: expand_tab_list -->
### expand_tab_list

-t 1,5,9 sets absolute tab stops at columns 1, 5, and 9.

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. 1,5,9
- stdin: "\ta\tb"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "    a   b"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R2.2](../software-requirements/srd024-expand.md#r22)

<!-- case: expand_tab_past_last_stop -->
### expand_tab_past_last_stop

A tab at or past the last explicit stop is replaced by one space.

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. "4"
- stdin: 12345678	9
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 12345678 9
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R2.2](../software-requirements/srd024-expand.md#r22)

<!-- case: expand_multiline -->
### expand_multiline

Column counter resets to 1 at each newline.

<!-- field: family -->
#### Family

expand

<!-- field: expected_note -->
#### Expected note

Normalization: none. A value whose text opens with a tab is written with Go escapes, \t for a tab and \n for a newline, and the test feeds or expects the bytes they denote, as the YAML round trip of the Markdown corpus cannot reload such text (GH-5693).

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: \ta\n\tb\n
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: |
          a
          b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd024-expand](../software-requirements/srd024-expand.md) [R1.4](../software-requirements/srd024-expand.md#r14)

<!-- case: unexpand_leading_spaces_to_tab -->
### unexpand_leading_spaces_to_tab

Eight leading spaces convert to one tab.

<!-- field: family -->
#### Family

unexpand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: "        text"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "\ttext"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R1.1](../software-requirements/srd025-unexpand.md#r11)

<!-- case: unexpand_nonleading_spaces_unchanged -->
### unexpand_nonleading_spaces_unchanged

Non-leading spaces are not converted in default mode.

<!-- field: family -->
#### Family

unexpand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: a        b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a        b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R1.2](../software-requirements/srd025-unexpand.md#r12)

<!-- case: unexpand_all_mode -->
### unexpand_all_mode

-a converts non-leading space runs at tab stop boundaries.

<!-- field: family -->
#### Family

unexpand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
- stdin: a        b
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a	b
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R2.1](../software-requirements/srd025-unexpand.md#r21)

<!-- case: unexpand_partial_spaces_preserved -->
### unexpand_partial_spaces_preserved

A run of spaces not reaching a tab stop is preserved.

<!-- field: family -->
#### Family

unexpand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: "   text"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "   text"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R1.3](../software-requirements/srd025-unexpand.md#r13)

<!-- case: unexpand_custom_interval -->
### unexpand_custom_interval

-t 4 converts leading 4-space runs to tabs.

<!-- field: family -->
#### Family

unexpand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. "4"
- stdin: "    text"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "\ttext"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R3.1](../software-requirements/srd025-unexpand.md#r31)

<!-- case: unexpand_no_tabs_possible -->
### unexpand_no_tabs_possible

Input with no runs of spaces at tab stops passes through unchanged.

<!-- field: family -->
#### Family

unexpand

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: a b c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: a b c
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd025-unexpand](../software-requirements/srd025-unexpand.md) [R1.3](../software-requirements/srd025-unexpand.md#r13)
