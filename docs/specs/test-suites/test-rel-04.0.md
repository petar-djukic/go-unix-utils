---
id: test-rel-04.0
title: "Test Suite: rel04.0 — ls core flag listing"
release: rel04.0
---

<!-- field: traces -->
## Traces

- [rel04.0-uc001-ls](../use-cases/rel04.0-uc001-ls.md)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1](../software-requirements/srd008-ls.md#r1---output-formats-and-layout-default--1--l--c--x)
- [srd008-ls](../software-requirements/srd008-ls.md) [R2](../software-requirements/srd008-ls.md#r2---filtering-sorting-and-metadata-display--a--a--d--t--s--r--u--v--i--s--n)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3](../software-requirements/srd008-ls.md#r3---display-features---color--h--f--r)
- [srd008-ls](../software-requirements/srd008-ls.md) [R4](../software-requirements/srd008-ls.md#r4---exit-codes-signal-handling-and-flag-interactions)

<!-- field: preconditions -->
## Preconditions

- Binaries exist under ./bin/ (built via mage build).
- Reference binaries are installed via Homebrew gls (coreutils).
- Tests are run via go test ./cmd/ls/... which invokes RunDiffTests from pkg/testutils.
- All tests use LC_ALL=C to eliminate locale-dependent divergence.
- All differential tests use --color=never to eliminate ANSI escape variance (except color-specific structural tests).
- For -l tests, the LsNormalizer replaces the mtime column with the placeholder MTIME before comparison.
- Tests use a fixture directory (testdata/ls-fixture/) containing regular files of known sizes, a subdirectory, dotfiles, a symbolic link, and files with known permissions.

<!-- field: test_cases -->
## Test cases

<!-- case: ls_default_single_col_redirect -->
### ls_default_single_col_redirect

No flags, stdout redirected (not a TTY); one entry per line in C locale order. stdout is a pipe (not TTY), so default format is single-column

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one entry per line, sorted in C locale order, no dotfiles
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.2](../software-requirements/srd008-ls.md#r12)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.3](../software-requirements/srd008-ls.md#r13)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.4](../software-requirements/srd008-ls.md#r14)

<!-- case: ls_default_multi_col_tty -->
### ls_default_multi_col_tty

Default on TTY (or forced with -C and --width=80); multi-column output. -C forces multi-column even without TTY; -w 80 sets column width

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -C
  1. --color=never
  1. -w
  1. "80"
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: entries arranged in columns fitting within 80 characters
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.1](../software-requirements/srd008-ls.md#r11)

<!-- case: ls_single_col_flag -->
### ls_single_col_flag

-1 forces single-column output regardless of TTY.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. "-1"
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: one entry per line, sorted in C locale order
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.5](../software-requirements/srd008-ls.md#r15)

<!-- case: ls_long_format -->
### ls_long_format

-l produces long format with permissions, nlink, owner, group, size, mtime, name.

<!-- field: expected_note -->
#### Expected note

Normalization: LsNormalizer replaces mtime column with MTIME placeholder.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -l
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure:
  "total N" line followed by one long-format line per entry.
  Each line has: type+perms, nlink, owner, group, size, MTIME, name.
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.6](../software-requirements/srd008-ls.md#r16)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.7](../software-requirements/srd008-ls.md#r17)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.8](../software-requirements/srd008-ls.md#r18)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.9](../software-requirements/srd008-ls.md#r19)
- [srd008-ls](../software-requirements/srd008-ls.md) [R1.10](../software-requirements/srd008-ls.md#r110)

<!-- case: ls_long_format_symlink -->
### ls_long_format_symlink

-l on a directory containing a symlink shows "name -> target".

<!-- field: expected_note -->
#### Expected note

Normalization: LsNormalizer replaces mtime column with MTIME placeholder.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -l
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains " -> "
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R1.10](../software-requirements/srd008-ls.md#r110)

<!-- case: ls_long_human -->
### ls_long_human

-lh displays human-readable file sizes matching gls -lh.

<!-- field: expected_note -->
#### Expected note

Normalization: LsNormalizer replaces mtime column with MTIME placeholder.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -lh
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: long format with sizes like "1.0K", "1.5K", "1.0M" instead of byte counts
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R3.5](../software-requirements/srd008-ls.md#r35)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3.6](../software-requirements/srd008-ls.md#r36)

<!-- case: ls_filter_all -->
### ls_filter_all

-a includes all entries including . and .. and dotfiles.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -a
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains ".", "..", and ".hidden"
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.1](../software-requirements/srd008-ls.md#r21)

<!-- case: ls_filter_almost_all -->
### ls_filter_almost_all

-A includes dotfiles but excludes . and .. entries.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -A
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains ".hidden" and must not contain standalone "." or ".." entries
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.2](../software-requirements/srd008-ls.md#r22)

<!-- case: ls_directory_itself -->
### ls_directory_itself

-d shows the directory entry itself, not its contents.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. -d
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: testdata/ls-fixture/
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R2.3](../software-requirements/srd008-ls.md#r23)

<!-- case: ls_color_suppressed -->
### ls_color_suppressed

--color=never produces no ANSI escape sequences.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --color=never
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output must not contain "\\033["
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R3.4](../software-requirements/srd008-ls.md#r34)

<!-- case: ls_color_always -->
### ls_color_always

--color=always produces ANSI escape sequences for file types. structural check only, not a diff test (ANSI codes must be present)

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --color=always
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_structure: output contains "\\033["
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R3.1](../software-requirements/srd008-ls.md#r31)
- [srd008-ls](../software-requirements/srd008-ls.md) [R3.3](../software-requirements/srd008-ls.md#r33)

<!-- case: ls_missing_file -->
### ls_missing_file

Non-existent argument prints error to stderr, exits 1, lists other args.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --color=never
  1. nonexistent
  1. testdata/ls-fixture/
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 1
- stdout_structure: listing of testdata/ls-fixture/ entries
- stderr_contains: nonexistent

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R4.2](../software-requirements/srd008-ls.md#r42)

<!-- case: ls_bad_option -->
### ls_bad_option

Unknown flag produces error and exits 2.

<!-- field: expected_note -->
#### Expected note

Normalization: none.

<!-- field: inputs | form: "tree" -->
#### Inputs

- args:
  1. --invalid-flag
- stdin: null
- env:
  1. LC_ALL=C

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 2
- stderr_contains: unrecognized option

<!-- field: traces -->
#### Traces

- [srd008-ls](../software-requirements/srd008-ls.md) [R4.3](../software-requirements/srd008-ls.md#r43)
