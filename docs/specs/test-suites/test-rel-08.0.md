---
id: test-rel-08.0
title: "Test Suite: rel08.0 — date, sleep, touch, timeout, shuf, factor, expr"
release: rel08.0
---

<!-- field: traces -->
## Traces

- [rel08.0-uc001-date](../use-cases/rel08.0-uc001-date.md)
- [rel08.0-uc002-sleep](../use-cases/rel08.0-uc002-sleep.md)
- [rel08.0-uc003-touch](../use-cases/rel08.0-uc003-touch.md)
- [rel08.0-uc004-timeout](../use-cases/rel08.0-uc004-timeout.md)
- [rel08.0-uc005-shuf](../use-cases/rel08.0-uc005-shuf.md)
- [rel08.0-uc006-factor](../use-cases/rel08.0-uc006-factor.md)
- [rel08.0-uc007-expr](../use-cases/rel08.0-uc007-expr.md)
- [srd060-date](../software-requirements/srd060-date.md) [R1](../software-requirements/srd060-date.md#r1---default-behavior-and-format-strings)
- [srd060-date](../software-requirements/srd060-date.md) [R2](../software-requirements/srd060-date.md#r2---date-string-parsing--d--date)
- [srd060-date](../software-requirements/srd060-date.md) [R3](../software-requirements/srd060-date.md#r3---utc-mode-and-reference-time)
- [srd060-date](../software-requirements/srd060-date.md) [R4](../software-requirements/srd060-date.md#r4---exit-codes-and-differential-testing)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R1](../software-requirements/srd061-sleep.md#r1---core-sleep-behavior)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R2](../software-requirements/srd061-sleep.md#r2---input-validation-and-error-handling)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R3](../software-requirements/srd061-sleep.md#r3---signal-handling-and-output)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R4](../software-requirements/srd061-sleep.md#r4---exit-codes-and-differential-testing)
- [srd062-touch](../software-requirements/srd062-touch.md) [R1](../software-requirements/srd062-touch.md#r1---default-behavior-and-file-creation)
- [srd062-touch](../software-requirements/srd062-touch.md) [R2](../software-requirements/srd062-touch.md#r2---timestamp-selection-and-explicit-times)
- [srd062-touch](../software-requirements/srd062-touch.md) [R3](../software-requirements/srd062-touch.md#r3---reference-file-and-date-string)
- [srd062-touch](../software-requirements/srd062-touch.md) [R4](../software-requirements/srd062-touch.md#r4---exit-codes-and-differential-testing)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [R1](../software-requirements/srd063-timeout.md#r1---core-timeout-behavior)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [R2](../software-requirements/srd063-timeout.md#r2---signal-selection-and-kill-after)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [R3](../software-requirements/srd063-timeout.md#r3---exit-codes)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [R4](../software-requirements/srd063-timeout.md#r4---differential-testing)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R1](../software-requirements/srd064-shuf.md#r1---default-shuffle-behavior)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R2](../software-requirements/srd064-shuf.md#r2---range-mode-and-output-control)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R3](../software-requirements/srd064-shuf.md#r3---random-source-and-zero-delimiter)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R4](../software-requirements/srd064-shuf.md#r4---exit-codes-and-differential-testing)
- [srd065-factor](../software-requirements/srd065-factor.md) [R1](../software-requirements/srd065-factor.md#r1---core-factorization-behavior)
- [srd065-factor](../software-requirements/srd065-factor.md) [R2](../software-requirements/srd065-factor.md#r2---stdin-mode-and-input-handling)
- [srd065-factor](../software-requirements/srd065-factor.md) [R3](../software-requirements/srd065-factor.md#r3---help-version-and-output)
- [srd065-factor](../software-requirements/srd065-factor.md) [R4](../software-requirements/srd065-factor.md#r4---exit-codes-and-differential-testing)
- [srd066-expr](../software-requirements/srd066-expr.md) [R1](../software-requirements/srd066-expr.md#r1---arithmetic-and-comparison-operators)
- [srd066-expr](../software-requirements/srd066-expr.md) [R2](../software-requirements/srd066-expr.md#r2---string-operations)
- [srd066-expr](../software-requirements/srd066-expr.md) [R3](../software-requirements/srd066-expr.md#r3---special-tokens-and-precedence)
- [srd066-expr](../software-requirements/srd066-expr.md) [R4](../software-requirements/srd066-expr.md#r4---exit-codes-and-differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/date, ./bin/sleep, ./bin/touch, ./bin/timeout, ./bin/shuf, ./bin/factor, and ./bin/expr exist (built via mage build).
- Reference binaries gdate, gsleep, gtouch, gtimeout, gshuf, gfactor, and gexpr are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- date tests use -d @EPOCH with TZ=UTC for deterministic output comparison.
- sleep tests use 0 or very short durations (0.01s) to avoid slow test execution.
- touch tests use explicit timestamps (-t) for deterministic comparison.
- timeout tests use fast commands (true, false, sleep 0) with short deadlines.
- shuf tests verify structural properties (line count, ranges, uniqueness) not exact bytes.
- factor and expr output is deterministic; exact byte comparison is used.

<!-- field: test_cases -->
## Test cases

<!-- case: date_epoch_format -->
### date_epoch_format

date -d @0 '+%Y-%m-%d %H:%M:%S' under TZ=UTC; expect '1970-01-01 00:00:00'.

<!-- field: family -->
#### Family

date

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. "@0"
  1. +%Y-%m-%d %H:%M:%S
- stdin: ""
- env:
  1. LC_ALL=C
  1. TZ=UTC

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "1970-01-01 00:00:00"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd060-date](../software-requirements/srd060-date.md) [R1.2](../software-requirements/srd060-date.md#r12)
- [srd060-date](../software-requirements/srd060-date.md) [R1.3](../software-requirements/srd060-date.md#r13)
- [srd060-date](../software-requirements/srd060-date.md) [R2.2](../software-requirements/srd060-date.md#r22)

<!-- case: date_epoch_seconds -->
### date_epoch_seconds

date -u -d @1700000000 '+%s'; expect '1700000000'.

<!-- field: family -->
#### Family

date

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -u
  1. -d
  1. "@1700000000"
  1. +%s
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "1700000000"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd060-date](../software-requirements/srd060-date.md) [R1.3](../software-requirements/srd060-date.md#r13)
- [srd060-date](../software-requirements/srd060-date.md) [R2.2](../software-requirements/srd060-date.md#r22)
- [srd060-date](../software-requirements/srd060-date.md) [R3.1](../software-requirements/srd060-date.md#r31)

<!-- case: date_invalid_string -->
### date_invalid_string

date -d 'invalid'; expect exit 1 with error on stderr.

<!-- field: family -->
#### Family

date

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. invalid
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd060-date](../software-requirements/srd060-date.md) [R2.4](../software-requirements/srd060-date.md#r24)
- [srd060-date](../software-requirements/srd060-date.md) [R4.2](../software-requirements/srd060-date.md#r42)

<!-- case: date_weekday_format -->
### date_weekday_format

date -d @0 '+%A' under TZ=UTC; expect 'Thursday'.

<!-- field: family -->
#### Family

date

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. "@0"
  1. +%A
- stdin: ""
- env:
  1. LC_ALL=C
  1. TZ=UTC

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: Thursday
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd060-date](../software-requirements/srd060-date.md) [R1.3](../software-requirements/srd060-date.md#r13)

<!-- case: sleep_zero -->
### sleep_zero

sleep 0; expect immediate exit 0.

<!-- field: family -->
#### Family

sleep

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "0"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd061-sleep](../software-requirements/srd061-sleep.md) [R1.1](../software-requirements/srd061-sleep.md#r11)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R2.1](../software-requirements/srd061-sleep.md#r21)

<!-- case: sleep_no_args -->
### sleep_no_args

sleep with no arguments; expect exit 1 with error.

<!-- field: family -->
#### Family

sleep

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

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd061-sleep](../software-requirements/srd061-sleep.md) [R2.2](../software-requirements/srd061-sleep.md#r22)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R4.2](../software-requirements/srd061-sleep.md#r42)

<!-- case: sleep_invalid_arg -->
### sleep_invalid_arg

sleep abc; expect exit 1 with error on stderr.

<!-- field: family -->
#### Family

sleep

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. abc
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd061-sleep](../software-requirements/srd061-sleep.md) [R2.3](../software-requirements/srd061-sleep.md#r23)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R4.2](../software-requirements/srd061-sleep.md#r42)

<!-- case: sleep_negative_arg -->
### sleep_negative_arg

sleep -1; expect exit 1 with error on stderr.

<!-- field: family -->
#### Family

sleep

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-1"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd061-sleep](../software-requirements/srd061-sleep.md) [R2.3](../software-requirements/srd061-sleep.md#r23)
- [srd061-sleep](../software-requirements/srd061-sleep.md) [R4.2](../software-requirements/srd061-sleep.md#r42)

<!-- case: touch_create_file -->
### touch_create_file

touch newfile creates the file if absent.

<!-- field: family -->
#### Family

touch

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. $TMPDIR/touch_test_new
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd062-touch](../software-requirements/srd062-touch.md) [R1.1](../software-requirements/srd062-touch.md#r11)
- [srd062-touch](../software-requirements/srd062-touch.md) [R1.2](../software-requirements/srd062-touch.md#r12)

<!-- case: touch_no_create -->
### touch_no_create

touch -c nonexistent does not create file, exits 0.

<!-- field: family -->
#### Family

touch

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. $TMPDIR/touch_test_nocreate
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd062-touch](../software-requirements/srd062-touch.md) [R1.3](../software-requirements/srd062-touch.md#r13)
- [srd062-touch](../software-requirements/srd062-touch.md) [R4.1](../software-requirements/srd062-touch.md#r41)

<!-- case: touch_explicit_timestamp -->
### touch_explicit_timestamp

touch -t 202401151030.00 file sets explicit timestamp.

<!-- field: family -->
#### Family

touch

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -t
  1. "202401151030.00"
  1. $TMPDIR/touch_test_ts
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd062-touch](../software-requirements/srd062-touch.md) [R2.4](../software-requirements/srd062-touch.md#r24)

<!-- case: touch_reference_missing -->
### touch_reference_missing

touch -r /nonexistent /tmp/f; expect exit 1 with error.

<!-- field: family -->
#### Family

touch

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
  1. /nonexistent
  1. $TMPDIR/touch_test_ref
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd062-touch](../software-requirements/srd062-touch.md) [R3.3](../software-requirements/srd062-touch.md#r33)
- [srd062-touch](../software-requirements/srd062-touch.md) [R4.2](../software-requirements/srd062-touch.md#r42)

<!-- case: timeout_command_succeeds -->
### timeout_command_succeeds

timeout 10 true; expect exit 0.

<!-- field: family -->
#### Family

timeout

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "10"
  1. "true"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd063-timeout](../software-requirements/srd063-timeout.md) [R1.1](../software-requirements/srd063-timeout.md#r11)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [R3.1](../software-requirements/srd063-timeout.md#r31)

<!-- case: timeout_command_fails -->
### timeout_command_fails

timeout 10 false; expect exit 1 (command status).

<!-- field: family -->
#### Family

timeout

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "10"
  1. "false"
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

- [srd063-timeout](../software-requirements/srd063-timeout.md) [R3.1](../software-requirements/srd063-timeout.md#r31)

<!-- case: timeout_zero_duration -->
### timeout_zero_duration

timeout 0 sleep 0; expect exit 0 (no time limit).

<!-- field: family -->
#### Family

timeout

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "0"
  1. sleep
  1. "0"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd063-timeout](../software-requirements/srd063-timeout.md) [R1.4](../software-requirements/srd063-timeout.md#r14)
- [srd063-timeout](../software-requirements/srd063-timeout.md) [R3.1](../software-requirements/srd063-timeout.md#r31)

<!-- case: timeout_no_args -->
### timeout_no_args

timeout with no arguments; expect exit 125 with error.

<!-- field: family -->
#### Family

timeout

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

- exit_code: 125
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd063-timeout](../software-requirements/srd063-timeout.md) [R3.4](../software-requirements/srd063-timeout.md#r34)

<!-- case: shuf_stdin_three_lines -->
### shuf_stdin_three_lines

shuf on three-line stdin; expect exactly 3 lines containing a, b, c.

<!-- field: family -->
#### Family

shuf

<!-- field: expected_note -->
#### Expected note

Normalization: structural: 3 lines, set {a, b, c}.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  a
  b
  c
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 3 lines containing a, b, c in any order
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd064-shuf](../software-requirements/srd064-shuf.md) [R1.1](../software-requirements/srd064-shuf.md#r11)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R1.2](../software-requirements/srd064-shuf.md#r12)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R1.3](../software-requirements/srd064-shuf.md#r13)

<!-- case: shuf_range_mode -->
### shuf_range_mode

shuf -i 1-5; expect exactly 5 lines, distinct integers 1-5.

<!-- field: family -->
#### Family

shuf

<!-- field: expected_note -->
#### Expected note

Normalization: structural: 5 lines, distinct integers in [1,5].

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
  1. 1-5
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 5 lines, each a distinct integer from 1 to 5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd064-shuf](../software-requirements/srd064-shuf.md) [R2.1](../software-requirements/srd064-shuf.md#r21)

<!-- case: shuf_head_count -->
### shuf_head_count

shuf -i 1-100 -n 3; expect exactly 3 lines, distinct integers 1-100.

<!-- field: family -->
#### Family

shuf

<!-- field: expected_note -->
#### Expected note

Normalization: structural: 3 lines, distinct integers in [1,100].

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -i
  1. 1-100
  1. -n
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 3 lines, each a distinct integer from 1 to 100
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd064-shuf](../software-requirements/srd064-shuf.md) [R2.1](../software-requirements/srd064-shuf.md#r21)
- [srd064-shuf](../software-requirements/srd064-shuf.md) [R2.2](../software-requirements/srd064-shuf.md#r22)

<!-- case: shuf_echo_mode -->
### shuf_echo_mode

shuf -e alpha beta gamma; expect 3 lines containing alpha, beta, gamma.

<!-- field: family -->
#### Family

shuf

<!-- field: expected_note -->
#### Expected note

Normalization: structural: 3 lines, set {alpha, beta, gamma}.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -e
  1. alpha
  1. beta
  1. gamma
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: 3 lines containing alpha, beta, gamma in any order
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd064-shuf](../software-requirements/srd064-shuf.md) [R3.3](../software-requirements/srd064-shuf.md#r33)

<!-- case: shuf_empty_input -->
### shuf_empty_input

shuf on empty stdin; expect no output.

<!-- field: family -->
#### Family

shuf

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
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd064-shuf](../software-requirements/srd064-shuf.md) [R3.4](../software-requirements/srd064-shuf.md#r34)

<!-- case: factor_composite -->
### factor_composite

factor 12; expect '12: 2 2 3'.

<!-- field: family -->
#### Family

factor

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "12"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "12: 2 2 3"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd065-factor](../software-requirements/srd065-factor.md) [R1.1](../software-requirements/srd065-factor.md#r11)

<!-- case: factor_one -->
### factor_one

factor 1; expect '1:'.

<!-- field: family -->
#### Family

factor

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "1"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "1:"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd065-factor](../software-requirements/srd065-factor.md) [R1.2](../software-requirements/srd065-factor.md#r12)

<!-- case: factor_prime -->
### factor_prime

factor 97; expect '97: 97'.

<!-- field: family -->
#### Family

factor

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "97"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "97: 97"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd065-factor](../software-requirements/srd065-factor.md) [R1.3](../software-requirements/srd065-factor.md#r13)

<!-- case: factor_multiple_args -->
### factor_multiple_args

factor 6 15; expect '6: 2 3' and '15: 3 5'.

<!-- field: family -->
#### Family

factor

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "6"
  1. "15"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  6: 2 3
  15: 3 5
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd065-factor](../software-requirements/srd065-factor.md) [R1.4](../software-requirements/srd065-factor.md#r14)

<!-- case: factor_stdin_mode -->
### factor_stdin_mode

echo 15 | factor; expect '15: 3 5'.

<!-- field: family -->
#### Family

factor

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin: "15"
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "15: 3 5"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd065-factor](../software-requirements/srd065-factor.md) [R2.1](../software-requirements/srd065-factor.md#r21)

<!-- case: factor_large_number -->
### factor_large_number

factor 999999937 (large prime); expect '999999937: 999999937'.

<!-- field: family -->
#### Family

factor

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "999999937"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "999999937: 999999937"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd065-factor](../software-requirements/srd065-factor.md) [R1.3](../software-requirements/srd065-factor.md#r13)
- [srd065-factor](../software-requirements/srd065-factor.md) [R2.2](../software-requirements/srd065-factor.md#r22)

<!-- case: expr_addition -->
### expr_addition

expr 2 + 3; expect '5'.

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "2"
  1. "+"
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "5"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R1.1](../software-requirements/srd066-expr.md#r11)

<!-- case: expr_multiplication -->
### expr_multiplication

expr 4 '*' 5; expect '20'.

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "4"
  1. "*"
  1. "5"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "20"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R1.1](../software-requirements/srd066-expr.md#r11)

<!-- case: expr_comparison_less -->
### expr_comparison_less

expr 5 '<' 10; expect '1' (true).

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "5"
  1. <
  1. "10"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "1"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R1.2](../software-requirements/srd066-expr.md#r12)

<!-- case: expr_string_length -->
### expr_string_length

expr length hello; expect '5'.

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. length
  1. hello
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "5"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R2.4](../software-requirements/srd066-expr.md#r24)

<!-- case: expr_substr -->
### expr_substr

expr substr hello 2 3; expect 'ell'.

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. substr
  1. hello
  1. "2"
  1. "3"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ell
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R2.2](../software-requirements/srd066-expr.md#r22)

<!-- case: expr_division_by_zero -->
### expr_division_by_zero

expr 1 / 0; expect exit 2 with error on stderr.

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "1"
  1. /
  1. "0"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 2
- stdout: ""
- stderr: non-empty error message

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R3.4](../software-requirements/srd066-expr.md#r34)
- [srd066-expr](../software-requirements/srd066-expr.md) [R4.3](../software-requirements/srd066-expr.md#r43)

<!-- case: expr_zero_result_exit_code -->
### expr_zero_result_exit_code

expr 0 + 0; expect '0' and exit 1 (result is zero).

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "0"
  1. "+"
  1. "0"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: "0"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R1.1](../software-requirements/srd066-expr.md#r11)
- [srd066-expr](../software-requirements/srd066-expr.md) [R4.2](../software-requirements/srd066-expr.md#r42)

<!-- case: expr_parentheses -->
### expr_parentheses

expr '(' 2 + 3 ')' '*' 4; expect '20'.

<!-- field: family -->
#### Family

expr

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. (
  1. "2"
  1. "+"
  1. "3"
  1. )
  1. "*"
  1. "4"
- stdin: ""
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: "20"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd066-expr](../software-requirements/srd066-expr.md) [R1.4](../software-requirements/srd066-expr.md#r14)
- [srd066-expr](../software-requirements/srd066-expr.md) [R3.2](../software-requirements/srd066-expr.md#r32)
