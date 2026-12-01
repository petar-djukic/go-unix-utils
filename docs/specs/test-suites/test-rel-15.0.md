---
id: test-rel-15.0
title: "Test Suite: rel15.0 — ts, stty, pr, ptx"
release: rel15.0
---

<!-- field: traces -->
## Traces

- [rel15.0-uc001-ts](../use-cases/rel15.0-uc001-ts.md)
- [srd004-ts](../software-requirements/srd004-ts.md) [R1](../software-requirements/srd004-ts.md#r1---default-behavior-no-flags)
- [srd004-ts](../software-requirements/srd004-ts.md) [R2](../software-requirements/srd004-ts.md#r2---custom-format-string)
- [srd004-ts](../software-requirements/srd004-ts.md) [R3](../software-requirements/srd004-ts.md#r3---incremental-mode--i)
- [srd004-ts](../software-requirements/srd004-ts.md) [R4](../software-requirements/srd004-ts.md#r4---elapsed-since-start-mode--s)
- [srd004-ts](../software-requirements/srd004-ts.md) [R5](../software-requirements/srd004-ts.md#r5---monotonic-clock-mode--m)
- [srd004-ts](../software-requirements/srd004-ts.md) [R6](../software-requirements/srd004-ts.md#r6---relative-time-parsing-and-age-output)
- [srd004-ts](../software-requirements/srd004-ts.md) [R7](../software-requirements/srd004-ts.md#r7---exit-codes-and-error-handling)
- [srd004-ts](../software-requirements/srd004-ts.md) [R10](../software-requirements/srd004-ts.md#r10---relative-time-format-override-and-integration)
- [rel15.0-uc002-stty](../use-cases/rel15.0-uc002-stty.md)
- [srd105-stty](../software-requirements/srd105-stty.md) [R1](../software-requirements/srd105-stty.md#r1---default-display)
- [srd105-stty](../software-requirements/srd105-stty.md) [R2](../software-requirements/srd105-stty.md#r2---all-settings-display)
- [srd105-stty](../software-requirements/srd105-stty.md) [R3](../software-requirements/srd105-stty.md#r3---saverestore-and-device)
- [rel15.0-uc003-pr](../use-cases/rel15.0-uc003-pr.md)
- [srd110-pr](../software-requirements/srd110-pr.md) [R1](../software-requirements/srd110-pr.md#r1---page-layout)
- [srd110-pr](../software-requirements/srd110-pr.md) [R2](../software-requirements/srd110-pr.md#r2---page-options)
- [srd110-pr](../software-requirements/srd110-pr.md) [R3](../software-requirements/srd110-pr.md#r3---multi-column-output)
- [rel15.0-uc004-ptx](../use-cases/rel15.0-uc004-ptx.md)
- [srd111-ptx](../software-requirements/srd111-ptx.md) [R1](../software-requirements/srd111-ptx.md#r1---kwic-index-generation)
- [srd111-ptx](../software-requirements/srd111-ptx.md) [R2](../software-requirements/srd111-ptx.md#r2---index-options)
- [srd111-ptx](../software-requirements/srd111-ptx.md) [R3](../software-requirements/srd111-ptx.md#r3---word-regexp)

<!-- field: preconditions -->
## Preconditions

- Go binary for each utility is built via go build -o bin/<name> ./cmd/<name>/
- Reference binaries installed via Homebrew: ts (moreutils), gstty, gpr, gptx (coreutils)
- Tests are run via go test ./cmd/<name>/... which invokes RunDiffTests from pkg/testutils.
- TimestampNormalizer is applied to all tests whose output contains wall-clock timestamps.
- All tests use LC_ALL=C and TZ=America/New_York (or a fixed known zone) to ensure consistent strftime output between runs.

<!-- field: test_cases -->
## Test cases

<!-- case: default_format_three_lines -->
### default_format_three_lines

Default format ("%b %d %H:%M:%S") with three-line stdin.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer replaces "%b %d %H:%M:%S"-matching prefixes with "TIMESTAMP".

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  line1
  line2
  line3
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: three lines, each matching "TIMESTAMP line1", "TIMESTAMP line2", "TIMESTAMP line3"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R1.1](../software-requirements/srd004-ts.md#r11)
- [srd004-ts](../software-requirements/srd004-ts.md) [R1.2](../software-requirements/srd004-ts.md#r12)
- [srd004-ts](../software-requirements/srd004-ts.md) [R1.4](../software-requirements/srd004-ts.md#r14)

<!-- case: default_format_empty_stdin -->
### default_format_empty_stdin

Empty stdin produces no output and exits 0.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: ""
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R1.6](../software-requirements/srd004-ts.md#r16)

<!-- case: default_format_partial_last_line -->
### default_format_partial_last_line

Stdin with no trailing newline; partial line must be timestamped.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: partial
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line matching "TIMESTAMP partial" (no trailing newline added)
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R1.5](../software-requirements/srd004-ts.md#r15)

<!-- case: custom_strftime_format -->
### custom_strftime_format

Custom strftime format string "%Y-%m-%dT%H:%M:%S".

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer replaces ISO-8601 datetime prefix with "TIMESTAMP".

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%Y-%m-%dT%H:%M:%S"
- stdin:
  hello
  world
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: two lines matching "TIMESTAMP hello", "TIMESTAMP world"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R2.1](../software-requirements/srd004-ts.md#r21)
- [srd004-ts](../software-requirements/srd004-ts.md) [R2.2](../software-requirements/srd004-ts.md#r22)

<!-- case: subsecond_format_dotS -->
### subsecond_format_dotS

Subsecond extension %.S produces seconds with microsecond suffix.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer replaces numeric.numeric pattern with "SECONDS.USEC".

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%.S"
- stdin: test
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line matching "SECONDS.USEC test"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R2.3](../software-requirements/srd004-ts.md#r23)
- [srd004-ts](../software-requirements/srd004-ts.md) [R2.4](../software-requirements/srd004-ts.md#r24)

<!-- case: elapsed_since_start_mode -->
### elapsed_since_start_mode

-s mode; timestamps show time elapsed since ts started, increasing monotonically.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer replaces HH:MM:SS elapsed prefix with "ELAPSED".

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
- stdin:
  a
  b
  c
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: three lines each matching "ELAPSED <letter>"; elapsed values non-negative
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R4.1](../software-requirements/srd004-ts.md#r41)
- [srd004-ts](../software-requirements/srd004-ts.md) [R4.2](../software-requirements/srd004-ts.md#r42)

<!-- case: incremental_mode -->
### incremental_mode

-i mode; each timestamp shows time since the previous line.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer replaces HH:MM:SS elapsed prefix with "ELAPSED".

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
- stdin:
  first
  second
  third
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: three lines each matching "ELAPSED <word>"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R3.1](../software-requirements/srd004-ts.md#r31)
- [srd004-ts](../software-requirements/srd004-ts.md) [R3.2](../software-requirements/srd004-ts.md#r32)

<!-- case: incremental_and_elapsed_mutually_exclusive -->
### incremental_and_elapsed_mutually_exclusive

Passing both -i and -s must produce a usage error and non-zero exit.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
  1. -s
- stdin: ""
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: non-zero
- stderr_contains: usage

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R3.4](../software-requirements/srd004-ts.md#r34)

<!-- case: monotonic_clock_mode -->
### monotonic_clock_mode

-m mode with default format; output structure must match reference.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer (monotonic timestamps have same wall-clock format as default).

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -m
- stdin: tick
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line matching "TIMESTAMP tick"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R5.1](../software-requirements/srd004-ts.md#r51)
- [srd004-ts](../software-requirements/srd004-ts.md) [R5.2](../software-requirements/srd004-ts.md#r52)

<!-- case: relative_mode_syslog_timestamp -->
### relative_mode_syslog_timestamp

-r mode converts a syslog-format timestamp in stdin to relative age.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer replaces relative age string with "AGO".

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
- stdin: Jan  1 00:00:00 boot message
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line containing "AGO boot message"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R6.1](../software-requirements/srd004-ts.md#r61)
- [srd004-ts](../software-requirements/srd004-ts.md) [R6.2](../software-requirements/srd004-ts.md#r62)

<!-- case: relative_mode_no_timestamp_passthrough -->
### relative_mode_no_timestamp_passthrough

-r mode passes through lines with no recognized timestamp unchanged.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
- stdin: no timestamp here
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: no timestamp here
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R10.2](../software-requirements/srd004-ts.md#r102)

<!-- case: invalid_flag -->
### invalid_flag

Unrecognized flag must produce a usage error and non-zero exit.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -z
- stdin: ""
- env: []

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: non-zero
- stderr_contains: usage

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R7.2](../software-requirements/srd004-ts.md#r72)

<!-- case: tz_environment_respected -->
### tz_environment_respected

TZ=UTC causes wall-clock timestamps to be in UTC.

<!-- field: family -->
#### Family

uc001-ts: ts timestamp stdin lines

<!-- field: expected_note -->
#### Expected note

Normalization: TimestampNormalizer.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "%H:%M:%S"
- stdin: event
- env:
  1. TZ=UTC

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one line matching "TIMESTAMP event"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd004-ts](../software-requirements/srd004-ts.md) [R8.1](../software-requirements/srd004-ts.md#r81)

<!-- case: stty_default -->
### stty_default

stty prints terminal settings summary

<!-- field: family -->
#### Family

uc002-stty: change terminal settings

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

- [srd105-stty](../software-requirements/srd105-stty.md) [R1.1](../software-requirements/srd105-stty.md#r11)

<!-- case: stty_all -->
### stty_all

stty -a prints all settings

<!-- field: family -->
#### Family

uc002-stty: change terminal settings

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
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

- [srd105-stty](../software-requirements/srd105-stty.md) R1.2

<!-- case: pr_default -->
### pr_default

pr paginates input with header

<!-- field: family -->
#### Family

uc003-pr: paginate files for printing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  line1
  line2
  line3
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd110-pr](../software-requirements/srd110-pr.md) [R1.1](../software-requirements/srd110-pr.md#r11)
- [srd110-pr](../software-requirements/srd110-pr.md) R1.4

<!-- case: pr_two_columns -->
### pr_two_columns

pr -2 produces two-column output

<!-- field: family -->
#### Family

uc003-pr: paginate files for printing

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-2"
- stdin:
  a
  b
  c
  d
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd110-pr](../software-requirements/srd110-pr.md) [R2.1](../software-requirements/srd110-pr.md#r21)

<!-- case: ptx_basic -->
### ptx_basic

ptx produces permuted index

<!-- field: family -->
#### Family

uc004-ptx: produce permuted index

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
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd111-ptx](../software-requirements/srd111-ptx.md) [R1.1](../software-requirements/srd111-ptx.md#r11)
- [srd111-ptx](../software-requirements/srd111-ptx.md) R1.4
