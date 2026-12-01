---
id: test-rel-00.0
title: "Test Suite: rel00.0 — build lifecycle, cmd/version, pkg/format, pkg/sys, and pkg/testutils"
release: rel00.0
---

<!-- field: traces -->
## Traces

- [rel00.0-uc001-magefiles](../use-cases/rel00.0-uc001-magefiles.md)
- [srd059-version](../software-requirements/srd059-version.md) [R1](../software-requirements/srd059-version.md#r1---cmdversion-binary)
- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R1](../software-requirements/srd011-magefiles.md#r1---build-target-scaffold-provided)
- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R2](../software-requirements/srd011-magefiles.md#r2---lint-target-scaffold-provided)
- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R3](../software-requirements/srd011-magefiles.md#r3---clean-target-scaffold-provided)
- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R4](../software-requirements/srd011-magefiles.md#r4---install-target-scaffold-provided)
- [rel00.0-uc002-format](../use-cases/rel00.0-uc002-format.md)
- [srd003-format](../software-requirements/srd003-format.md) [R1](../software-requirements/srd003-format.md#r1---column-alignment)
- [srd003-format](../software-requirements/srd003-format.md) [R2](../software-requirements/srd003-format.md#r2---ansi-color)
- [srd003-format](../software-requirements/srd003-format.md) [R3](../software-requirements/srd003-format.md#r3---human-readable-size-conversion)
- [rel00.0-uc003-sys](../use-cases/rel00.0-uc003-sys.md)
- [srd002-sys](../software-requirements/srd002-sys.md) [R1](../software-requirements/srd002-sys.md#r1---terminal-width-and-tty-detection)
- [srd002-sys](../software-requirements/srd002-sys.md) [R2](../software-requirements/srd002-sys.md#r2---extended-file-metadata)
- [srd002-sys](../software-requirements/srd002-sys.md) [R3](../software-requirements/srd002-sys.md#r3---sigwinch-handling)
- [rel00.0-uc004-testutils](../use-cases/rel00.0-uc004-testutils.md)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R1](../software-requirements/srd001-testutils.md#r1---test-case-data-structure)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2](../software-requirements/srd001-testutils.md#r2---binary-execution)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R3](../software-requirements/srd001-testutils.md#r3---comparison-and-reporting)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R4](../software-requirements/srd001-testutils.md#r4---normalization-hooks)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R5](../software-requirements/srd001-testutils.md#r5---file-state-comparison)
- [rel00.0-uc005-hashutil](../use-cases/rel00.0-uc005-hashutil.md)
- [srd086-hashutil](../software-requirements/srd086-hashutil.md) [R1](../software-requirements/srd086-hashutil.md#r1---hash-output-formatting)
- [srd086-hashutil](../software-requirements/srd086-hashutil.md) [R2](../software-requirements/srd086-hashutil.md#r2---checksum-verification)
- [srd086-hashutil](../software-requirements/srd086-hashutil.md) [R3](../software-requirements/srd086-hashutil.md#r3---file-processing)
- [rel00.0-uc006-sizeparse](../use-cases/rel00.0-uc006-sizeparse.md)
- [srd087-sizeparse](../software-requirements/srd087-sizeparse.md) [R1](../software-requirements/srd087-sizeparse.md#r1---size-parsing)
- [srd087-sizeparse](../software-requirements/srd087-sizeparse.md) [R2](../software-requirements/srd087-sizeparse.md#r2---extended-parsing-options)
- [srd087-sizeparse](../software-requirements/srd087-sizeparse.md) [R3](../software-requirements/srd087-sizeparse.md#r3---constraints)
- [rel00.0-uc007-encutil](../use-cases/rel00.0-uc007-encutil.md)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [R1](../software-requirements/srd088-encutil.md#r1---encoding-pipeline)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [R2](../software-requirements/srd088-encutil.md#r2---decoding-pipeline)
- [srd088-encutil](../software-requirements/srd088-encutil.md) [R3](../software-requirements/srd088-encutil.md#r3---file-handling)

<!-- field: preconditions -->
## Preconditions

- A git repository with at least one tag matching v[0-9]*.
- golangci-lint is installed and on PATH.
- mage is installed and on PATH.
- configuration.yaml exists at the project root with project.binary_dir set to bin.

<!-- field: test_cases -->
## Test cases

<!-- case: build_produces_version_binary -->
### build_produces_version_binary

mage build compiles cmd/version to bin/version.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: mage build

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- postcondition: bin/version exists and is executable

<!-- field: traces -->
#### Traces

- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R1.1](../software-requirements/srd011-magefiles.md#r11)
- [srd059-version](../software-requirements/srd059-version.md) [R1.1](../software-requirements/srd059-version.md#r11)

<!-- case: version_prints_tag -->
### version_prints_tag

bin/version prints the latest version tag and exits 0.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: bin/version

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout_pattern: v[0-9]+\.[0-9]+\.[0-9]+
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd059-version](../software-requirements/srd059-version.md) [R1.1](../software-requirements/srd059-version.md#r11)
- [srd059-version](../software-requirements/srd059-version.md) [R1.2](../software-requirements/srd059-version.md#r12)
- [srd059-version](../software-requirements/srd059-version.md) [R1.3](../software-requirements/srd059-version.md#r13)

<!-- case: version_flag_identical -->
### version_flag_identical

bin/version --version produces the same output as bin/version.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: bin/version --version

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: same as bin/version with no arguments
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd059-version](../software-requirements/srd059-version.md) [R1.4](../software-requirements/srd059-version.md#r14)

<!-- case: version_v_flag_identical -->
### version_v_flag_identical

bin/version -v produces the same output as bin/version.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: bin/version -v

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: same as bin/version with no arguments
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd059-version](../software-requirements/srd059-version.md) [R1.4](../software-requirements/srd059-version.md#r14)

<!-- case: version_unknown_flag -->
### version_unknown_flag

bin/version --bogus prints usage to stderr and exits 2.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: bin/version --bogus

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 2
- stdout: ""
- stderr_contains: usage

<!-- field: traces -->
#### Traces

- [srd059-version](../software-requirements/srd059-version.md) [R1.4](../software-requirements/srd059-version.md#r14)

<!-- case: version_dev_build -->
### version_dev_build

A build without ldflags prints "dev".

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: go build -o /tmp/version-dev ./cmd/version && /tmp/version-dev

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- stdout: dev
- stderr: ""

<!-- field: traces -->
#### Traces

- [srd059-version](../software-requirements/srd059-version.md) [R1.2](../software-requirements/srd059-version.md#r12)

<!-- case: lint_passes -->
### lint_passes

mage lint runs golangci-lint with no warnings.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: mage lint

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0

<!-- field: traces -->
#### Traces

- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R2.1](../software-requirements/srd011-magefiles.md#r21)

<!-- case: clean_removes_bin -->
### clean_removes_bin

mage clean removes the bin/ directory.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: mage build && mage clean

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0
- postcondition: bin/ does not exist

<!-- field: traces -->
#### Traces

- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R3.1](../software-requirements/srd011-magefiles.md#r31)

<!-- case: clean_idempotent -->
### clean_idempotent

mage clean succeeds when bin/ does not exist.

<!-- field: family -->
#### Family

uc001-magefiles: build lifecycle and version

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: mage clean && mage clean

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0

<!-- field: traces -->
#### Traces

- [srd011-magefiles](../software-requirements/srd011-magefiles.md) [R3.1](../software-requirements/srd011-magefiles.md#r31)

<!-- case: columns_20_entries_80_width -->
### columns_20_entries_80_width

Columns distributes 20 filenames into a grid fitting 80 columns.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.Columns(entries, 80)
- entries: 20 filenames of varying lengths

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: each row fits within 80 characters; column count is maximized

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R1.1](../software-requirements/srd003-format.md#r11)
- [srd003-format](../software-requirements/srd003-format.md) [R1.4](../software-requirements/srd003-format.md#r14)

<!-- case: columns_empty_input -->
### columns_empty_input

Columns returns nil for empty input.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.Columns(nil, 80)

<!-- field: expected | form: "tree" -->
#### Expected

- result: nil

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R1.1](../software-requirements/srd003-format.md#r11)

<!-- case: pad_right -->
### pad_right

PadRight pads a string with trailing spaces to the specified width.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.PadRight("abc", 10)

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"abc       \"  (abc + 7 spaces)"

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R1.2](../software-requirements/srd003-format.md#r12)

<!-- case: pad_left -->
### pad_left

PadLeft pads a string with leading spaces to the specified width.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.PadLeft("abc", 10)

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"       abc\"  (7 spaces + abc)"

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R1.2](../software-requirements/srd003-format.md#r12)

<!-- case: display_width_multibyte -->
### display_width_multibyte

Column width uses rune count, not byte count, for multi-byte strings.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.PadRight("café", 10)

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"café      \"  (café is 4 runes, padded to 10)"

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R1.3](../software-requirements/srd003-format.md#r13)

<!-- case: file_type_color_all_types -->
### file_type_color_all_types

FileTypeColor returns correct ANSI codes for all eight file types.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.FileTypeColor(mode) for each file type
- setup: format.SetColorEnabled(true)

<!-- field: expected | form: "tree" -->
#### Expected

- directory: "\"\\033[34m\""
- symlink: "\"\\033[36m\""
- executable: "\"\\033[32m\""
- block_device: "\"\\033[33;1m\""
- char_device: "\"\\033[33;1m\""
- socket: "\"\\033[35m\""
- pipe: "\"\\033[33m\""
- regular: "\"\""

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R2.1](../software-requirements/srd003-format.md#r21)
- [srd003-format](../software-requirements/srd003-format.md) [R2.4](../software-requirements/srd003-format.md#r24)

<!-- case: reset_color_enabled -->
### reset_color_enabled

Reset returns ANSI reset sequence when color is enabled.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.Reset()
- setup: format.SetColorEnabled(true)

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"\\033[0m\""

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R2.2](../software-requirements/srd003-format.md#r22)

<!-- case: color_disabled_suppresses_output -->
### color_disabled_suppresses_output

SetColorEnabled(false) causes FileTypeColor and Reset to return empty strings.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.FileTypeColor(os.ModeDir) and format.Reset()
- setup: format.SetColorEnabled(false)

<!-- field: expected | form: "tree" -->
#### Expected

- file_type_color: "\"\""
- reset: "\"\""

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R2.6](../software-requirements/srd003-format.md#r26)

<!-- case: reset_color_enabled_restores_auto -->
### reset_color_enabled_restores_auto

ResetColorEnabled clears the override and reverts to TTY detection.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.ResetColorEnabled() then format.ColorEnabled(pipe)
- setup: format.SetColorEnabled(true); format.ResetColorEnabled()

<!-- field: expected | form: "tree" -->
#### Expected

- color_enabled_pipe: false

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R2.7](../software-requirements/srd003-format.md#r27)

<!-- case: color_enabled_pipe -->
### color_enabled_pipe

ColorEnabled returns false for an os.Pipe writer.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.ColorEnabled(pipeWriter)

<!-- field: expected | form: "tree" -->
#### Expected

- result: false

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R2.3](../software-requirements/srd003-format.md#r23)

<!-- case: color_enabled_non_file -->
### color_enabled_non_file

ColorEnabled returns false for a bytes.Buffer (non-*os.File).

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: format.ColorEnabled(&bytes.Buffer{})

<!-- field: expected | form: "tree" -->
#### Expected

- result: false

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R2.3](../software-requirements/srd003-format.md#r23)

<!-- case: human_size_binary -->
### human_size_binary

HumanSize converts bytes using 1024-based units.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "format.HumanSize(1536, HumanSizeOpts{Binary: true})"

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"1.5K\""

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R3.1](../software-requirements/srd003-format.md#r31)
- [srd003-format](../software-requirements/srd003-format.md) [R3.2](../software-requirements/srd003-format.md#r32)
- [srd003-format](../software-requirements/srd003-format.md) [R3.3](../software-requirements/srd003-format.md#r33)

<!-- case: human_size_si -->
### human_size_si

HumanSize converts bytes using 1000-based SI units.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "format.HumanSize(1000000, HumanSizeOpts{Binary: false})"

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"1.0MB\""

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R3.1](../software-requirements/srd003-format.md#r31)
- [srd003-format](../software-requirements/srd003-format.md) [R3.2](../software-requirements/srd003-format.md#r32)

<!-- case: human_size_zero -->
### human_size_zero

HumanSize returns "0" for zero bytes.

<!-- field: family -->
#### Family

uc002-format: pkg/format output formatting

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "format.HumanSize(0, HumanSizeOpts{Binary: true})"

<!-- field: expected | form: "tree" -->
#### Expected

- result: "\"0\""

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [R3.4](../software-requirements/srd003-format.md#r34)

<!-- case: terminal_width_pipe -->
### terminal_width_pipe

TerminalWidth returns an error when stdout is a pipe.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.TerminalWidth() with stdout redirected to a pipe

<!-- field: expected | form: "tree" -->
#### Expected

- error: non-nil

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R1.1](../software-requirements/srd002-sys.md#r11)

<!-- case: is_terminal_pipe_fd -->
### is_terminal_pipe_fd

IsTerminal returns false for a pipe file descriptor.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.IsTerminal(pipeFd)

<!-- field: expected | form: "tree" -->
#### Expected

- result: false

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R1.3](../software-requirements/srd002-sys.md#r13)

<!-- case: stat_known_file -->
### stat_known_file

Stat returns correct extended metadata for a known file.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.Stat(testFile)

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: Nlink, Uid, Gid, Dev, Ino, Blocks match stat(1) output

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R2.1](../software-requirements/srd002-sys.md#r21)
- [srd002-sys](../software-requirements/srd002-sys.md) [R2.2](../software-requirements/srd002-sys.md#r22)

<!-- case: lstat_symlink -->
### lstat_symlink

Lstat on a symlink returns symlink type bits, not target's mode.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.Lstat(symlinkPath)

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: Mode & os.ModeSymlink != 0

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R2.1](../software-requirements/srd002-sys.md#r21)

<!-- case: stat_modtime_populated -->
### stat_modtime_populated

Stat returns a non-zero ModTime from the platform-correct field.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.Stat(testFile)

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: ModTime is non-zero and close to os.Stat(testFile).ModTime()

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R2.3](../software-requirements/srd002-sys.md#r23)

<!-- case: stat_hard_link_count -->
### stat_hard_link_count

Stat returns correct Nlink for a file with multiple hard links.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- setup: create testFile, create hard link to testFile
- function: sys.Stat(testFile)

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: Nlink == 2

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R2.2](../software-requirements/srd002-sys.md#r22)

<!-- case: sigpipe_handler_exit_zero -->
### sigpipe_handler_exit_zero

InstallSIGPIPEHandler causes exit 0 on broken pipe.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.InstallSIGPIPEHandler() then write to closed pipe

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R1.5](../software-requirements/srd002-sys.md#r15)

<!-- case: on_terminal_resize_callback -->
### on_terminal_resize_callback

OnTerminalResize registers a callback invoked on SIGWINCH.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: sys.OnTerminalResize(callback) then send SIGWINCH

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: callback was called with a positive width

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R3.1](../software-requirements/srd002-sys.md#r31)
- [srd002-sys](../software-requirements/srd002-sys.md) [R3.2](../software-requirements/srd002-sys.md#r32)

<!-- case: cross_platform_compile -->
### cross_platform_compile

All pkg/sys code compiles on darwin/arm64 and linux/amd64.

<!-- field: family -->
#### Family

uc003-sys: pkg/sys syscall abstractions

<!-- field: inputs | form: "tree" -->
#### Inputs

- command: GOOS=darwin GOARCH=arm64 go build ./pkg/sys/ && GOOS=linux GOARCH=amd64 go build ./pkg/sys/

<!-- field: expected | form: "tree" -->
#### Expected

- exit_code: 0

<!-- field: traces -->
#### Traces

- [srd002-sys](../software-requirements/srd002-sys.md) [R1.2](../software-requirements/srd002-sys.md#r12)

<!-- case: difftest_zero_value -->
### difftest_zero_value

DiffTest zero value is a valid test case that runs without error.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "testutils.RunDiffTests(t, echoBin, echoBin, []DiffTest{{Name: \"zero\"}})"

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test passes with no output

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R1.1](../software-requirements/srd001-testutils.md#r11)

<!-- case: rundifftests_matching_output -->
### rundifftests_matching_output

RunDiffTests passes silently when both binaries produce identical output.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.RunDiffTests(t, goBin, refBin, tests)
- setup: both mock binaries print "hello\n" to stdout and exit 0

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test passes with no output to stdout or stderr

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2.1](../software-requirements/srd001-testutils.md#r21)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2.4](../software-requirements/srd001-testutils.md#r24)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R3.2](../software-requirements/srd001-testutils.md#r32)

<!-- case: rundifftests_divergent_stdout -->
### rundifftests_divergent_stdout

RunDiffTests reports failure when stdout differs between binaries.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.RunDiffTests(t, goBin, refBin, tests)
- setup: Go binary prints "hello\n", reference prints "world\n"

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test fails with message containing args, stdin, both stdouts, both stderrs, and both exit codes

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R3.2](../software-requirements/srd001-testutils.md#r32)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R3.5](../software-requirements/srd001-testutils.md#r35)

<!-- case: rundifftests_divergent_exit_code -->
### rundifftests_divergent_exit_code

RunDiffTests reports failure when exit codes differ.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.RunDiffTests(t, goBin, refBin, tests)
- setup: Go binary exits 0, reference exits 1

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test fails with message showing both exit codes

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R3.4](../software-requirements/srd001-testutils.md#r34)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R3.5](../software-requirements/srd001-testutils.md#r35)

<!-- case: timestamp_normalizer -->
### timestamp_normalizer

TimestampNormalizer strips strftime timestamps so time-dependent outputs match.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "testutils.RunDiffTests with Normalize: []NormalizeFunc{TimestampNormalizer}"
- setup: binaries produce outputs differing only in timestamp field

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test passes after normalization strips timestamps

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R4.1](../software-requirements/srd001-testutils.md#r41)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R4.2](../software-requirements/srd001-testutils.md#r42)

<!-- case: compose_normalizers -->
### compose_normalizers

ComposeNormalizers chains multiple functions applied in order.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.ComposeNormalizers(fn1, fn2)

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: composed function applies fn1 then fn2; output matches fn2(fn1(input))

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R4.3](../software-requirements/srd001-testutils.md#r43)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R4.4](../software-requirements/srd001-testutils.md#r44)

<!-- case: expected_files_match -->
### expected_files_match

ExpectedFiles comparison passes when Go binary writes correct file content.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.RunDiffTests with ExpectedFiles
- setup: mock binary writes expected content to output file

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test passes with no output

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R5.1](../software-requirements/srd001-testutils.md#r51)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R5.2](../software-requirements/srd001-testutils.md#r52)

<!-- case: expected_files_diverge -->
### expected_files_diverge

ExpectedFiles comparison fails when Go binary writes wrong file content.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.RunDiffTests with ExpectedFiles
- setup: mock binary writes different content than expected

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test fails with message showing file path, expected content, actual content

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R5.1](../software-requirements/srd001-testutils.md#r51)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R5.2](../software-requirements/srd001-testutils.md#r52)

<!-- case: timeout_exceeded -->
### timeout_exceeded

RunDiffTests fails with timeout message when binary exceeds timeout.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: testutils.RunDiffTests with short timeout
- setup: mock binary sleeps beyond timeout

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: test fails with clear timeout message, not a hang

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2.3](../software-requirements/srd001-testutils.md#r23)

<!-- case: env_default_lc_all -->
### env_default_lc_all

RunDiffTests sets LC_ALL=C by default when DiffTest.Env is nil.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "testutils.RunDiffTests with Env: nil"
- setup: mock binary prints LC_ALL environment variable

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: binary receives LC_ALL=C

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2.6](../software-requirements/srd001-testutils.md#r26)

<!-- case: env_override_lc_all -->
### env_override_lc_all

DiffTest.Env overrides the LC_ALL=C default.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "testutils.RunDiffTests with Env: []string{\"LC_ALL=en_US.UTF-8\"}"
- setup: mock binary prints LC_ALL environment variable

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: binary receives LC_ALL=en_US.UTF-8

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R1.3](../software-requirements/srd001-testutils.md#r13)
- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2.6](../software-requirements/srd001-testutils.md#r26)

<!-- case: workdir_default_tempdir -->
### workdir_default_tempdir

WorkDir defaults to t.TempDir() when empty.

<!-- field: family -->
#### Family

uc004-testutils: pkg/testutils differential testing harness

<!-- field: inputs | form: "tree" -->
#### Inputs

- function: "testutils.RunDiffTests with WorkDir: \"\""
- setup: mock binary prints working directory

<!-- field: expected | form: "tree" -->
#### Expected

- postcondition: both binaries run in a temporary directory

<!-- field: traces -->
#### Traces

- [srd001-testutils](../software-requirements/srd001-testutils.md) [R2.5](../software-requirements/srd001-testutils.md#r25)
