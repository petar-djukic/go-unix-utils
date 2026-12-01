---
id: test-rel-07.0
title: "Test Suite: rel07.0 — sort, tr, tail"
release: rel07.0
---

<!-- field: traces -->
## Traces

- [rel07.0-uc001-sort](../use-cases/rel07.0-uc001-sort.md)
- [rel07.0-uc002-tr](../use-cases/rel07.0-uc002-tr.md)
- [rel07.0-uc003-tail](../use-cases/rel07.0-uc003-tail.md)
- [srd053-sort](../software-requirements/srd053-sort.md) [R1](../software-requirements/srd053-sort.md#r1---basic-sorting-and-output-control)
- [srd053-sort](../software-requirements/srd053-sort.md) [R2](../software-requirements/srd053-sort.md#r2---sort-modes)
- [srd053-sort](../software-requirements/srd053-sort.md) [R3](../software-requirements/srd053-sort.md#r3---key-fields-and-delimiters)
- [srd053-sort](../software-requirements/srd053-sort.md) [R4](../software-requirements/srd053-sort.md#r4---exit-codes-and-differential-testing)
- [srd054-tr](../software-requirements/srd054-tr.md) [R1](../software-requirements/srd054-tr.md#r1---character-translation)
- [srd054-tr](../software-requirements/srd054-tr.md) [R2](../software-requirements/srd054-tr.md#r2---delete-and-squeeze-modes)
- [srd054-tr](../software-requirements/srd054-tr.md) [R3](../software-requirements/srd054-tr.md#r3---character-class-translation-pairs)
- [srd054-tr](../software-requirements/srd054-tr.md) [R4](../software-requirements/srd054-tr.md#r4---exit-codes-and-differential-testing)
- [srd055-tail](../software-requirements/srd055-tail.md) [R1](../software-requirements/srd055-tail.md#r1---line-count-mode-default-and--n)
- [srd055-tail](../software-requirements/srd055-tail.md) [R2](../software-requirements/srd055-tail.md#r2---byte-count-mode--c)
- [srd055-tail](../software-requirements/srd055-tail.md) [R3](../software-requirements/srd055-tail.md#r3---multi-file-output-and-headers)
- [srd055-tail](../software-requirements/srd055-tail.md) [R4](../software-requirements/srd055-tail.md#r4---exit-codes-and-differential-testing)

<!-- field: preconditions -->
## Preconditions

- ./bin/sort, ./bin/tr, and ./bin/tail exist (built via mage build).
- Reference binaries gsort, gtr, and gtail are installed via Homebrew (coreutils) and on PATH.
- Tests are run via go test ./cmd/<utility>/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- sort: no output normalization is needed; sort output is deterministic under LC_ALL=C.
- tr: no output normalization is needed; tr output is deterministic.
- tail: no output normalization is needed; tail static mode output is deterministic.

<!-- field: test_cases -->
## Test cases

<!-- case: sort_default_lexicographic -->
### sort_default_lexicographic

sort with no flags orders lines lexicographically by byte value.

<!-- field: family -->
#### Family

sort: default lexicographic

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  banana
  apple
  cherry
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  apple
  banana
  cherry
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R1.1](../software-requirements/srd053-sort.md#r11)

<!-- case: sort_numeric -->
### sort_numeric

sort -n orders lines by numeric value.

<!-- field: family -->
#### Family

sort: numeric

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
- stdin:
  10
  2
  1
  20
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  1
  2
  10
  20
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R2.1](../software-requirements/srd053-sort.md#r21)

<!-- case: sort_reverse -->
### sort_reverse

sort -r reverses the sort order.

<!-- field: family -->
#### Family

sort: reverse

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -r
- stdin:
  apple
  banana
  cherry
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  cherry
  banana
  apple
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R1.4](../software-requirements/srd053-sort.md#r14)

<!-- case: sort_unique -->
### sort_unique

sort -u outputs only the first of equal runs.

<!-- field: family -->
#### Family

sort: unique

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -u
- stdin:
  apple
  banana
  apple
  cherry
  banana
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  apple
  banana
  cherry
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R1.5](../software-requirements/srd053-sort.md#r15)

<!-- case: sort_key_field_delimiter -->
### sort_key_field_delimiter

sort -k2,2 -t: sorts by the second colon-delimited field.

<!-- field: family -->
#### Family

sort: key field with delimiter

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -k2,2
  1. "-t:"
- stdin:
  c:banana
  a:cherry
  b:apple
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  b:apple
  c:banana
  a:cherry
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R3.1](../software-requirements/srd053-sort.md#r31)
- [srd053-sort](../software-requirements/srd053-sort.md) [R3.2](../software-requirements/srd053-sort.md#r32)

<!-- case: sort_check_sorted -->
### sort_check_sorted

sort -c on sorted input exits 0.

<!-- field: family -->
#### Family

sort: check sorted

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
- stdin:
  apple
  banana
  cherry
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: ""
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R4.2](../software-requirements/srd053-sort.md#r42)

<!-- case: sort_check_unsorted -->
### sort_check_unsorted

sort -c on unsorted input exits 1.

<!-- field: family -->
#### Family

sort: check unsorted

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
- stdin:
  banana
  apple
  cherry
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout: ""
- stderr_contains: disorder

<!-- field: traces -->
#### Traces

- [srd053-sort](../software-requirements/srd053-sort.md) [R4.2](../software-requirements/srd053-sort.md#r42)

<!-- case: tr_basic_translate -->
### tr_basic_translate

tr translates lowercase to uppercase.

<!-- field: family -->
#### Family

tr: basic translation

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. a-z
  1. A-Z
- stdin: hello world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: HELLO WORLD
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd054-tr](../software-requirements/srd054-tr.md) [R1.1](../software-requirements/srd054-tr.md#r11)

<!-- case: tr_delete -->
### tr_delete

tr -d deletes characters in SET1.

<!-- field: family -->
#### Family

tr: delete

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. l
- stdin: hello
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: heo
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd054-tr](../software-requirements/srd054-tr.md) [R2.1](../software-requirements/srd054-tr.md#r21)

<!-- case: tr_squeeze -->
### tr_squeeze

tr -s squeezes repeated characters.

<!-- field: family -->
#### Family

tr: squeeze

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -s
  1. a-c
- stdin: aabbcc
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: abc
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd054-tr](../software-requirements/srd054-tr.md) [R2.2](../software-requirements/srd054-tr.md#r22)

<!-- case: tr_complement_delete -->
### tr_complement_delete

tr -cd deletes all characters not in SET1.

<!-- field: family -->
#### Family

tr: complement delete

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -cd
  1. a-z
- stdin: hello 123 world
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: helloworld
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd054-tr](../software-requirements/srd054-tr.md) [R2.4](../software-requirements/srd054-tr.md#r24)

<!-- case: tr_character_class_digit_delete -->
### tr_character_class_digit_delete

tr -d [:digit:] deletes all digits.

<!-- field: family -->
#### Family

tr: character class

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. "[:digit:]"
- stdin: abc123def456
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: abcdef
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd054-tr](../software-requirements/srd054-tr.md) [R1.4](../software-requirements/srd054-tr.md#r14)

<!-- case: tail_default_10_lines -->
### tail_default_10_lines

tail with no flags prints the last 10 lines of stdin.

<!-- field: family -->
#### Family

tail: default 10 lines

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args: []
- stdin:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
  11
  12
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  3
  4
  5
  6
  7
  8
  9
  10
  11
  12
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd055-tail](../software-requirements/srd055-tail.md) [R1.1](../software-requirements/srd055-tail.md#r11)

<!-- case: tail_n_5 -->
### tail_n_5

tail -n 5 prints the last 5 lines.

<!-- field: family -->
#### Family

tail: explicit line count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "5"
- stdin:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  6
  7
  8
  9
  10
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd055-tail](../software-requirements/srd055-tail.md) [R1.2](../software-requirements/srd055-tail.md#r12)

<!-- case: tail_n_plus_5 -->
### tail_n_plus_5

tail -n +5 prints starting from line 5 to the end.

<!-- field: family -->
#### Family

tail: plus offset

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -n
  1. "+5"
- stdin:
  1
  2
  3
  4
  5
  6
  7
  8
  9
  10
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout:
  5
  6
  7
  8
  9
  10
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd055-tail](../software-requirements/srd055-tail.md) [R1.3](../software-requirements/srd055-tail.md#r13)

<!-- case: tail_c_5 -->
### tail_c_5

tail -c 5 prints the last 5 bytes.

<!-- field: family -->
#### Family

tail: byte count

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -c
  1. "5"
- stdin: abcdefghij
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: fghij
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd055-tail](../software-requirements/srd055-tail.md) [R2.1](../software-requirements/srd055-tail.md#r21)

<!-- case: tail_multi_file_headers -->
### tail_multi_file_headers

tail with two files prints headers '==> FILENAME <==' before each file's output. Setup: file1.txt contains lines 1-12, file2.txt contains lines 1-12.

<!-- field: family -->
#### Family

tail: multi-file headers

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. file1.txt
  1. file2.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_contains: ==> file1.txt <==
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd055-tail](../software-requirements/srd055-tail.md) [R3.1](../software-requirements/srd055-tail.md#r31)

<!-- case: tail_missing_file -->
### tail_missing_file

tail with a non-existent file prints error to stderr and exits 1.

<!-- field: family -->
#### Family

tail: missing file error

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. missing.txt
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stderr_contains: missing.txt

<!-- field: traces -->
#### Traces

- [srd055-tail](../software-requirements/srd055-tail.md) [R4.2](../software-requirements/srd055-tail.md#r42)
- [srd055-tail](../software-requirements/srd055-tail.md) [R4.4](../software-requirements/srd055-tail.md#r44)
