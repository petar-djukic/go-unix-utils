---
id: srd006-cat
title: "cmd/cat: Concatenate and Display Files"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

The macOS BSD cat differs from GNU cat in flag handling (-e, -t, and -v behavior) and
in the treatment of non-printing characters. Scripts that rely on GNU cat's -A, -v,
-E, and -T flags for diagnostic inspection of binary or control-character content will
behave differently on macOS. The Go implementation must match the Homebrew GNU
reference binary (gcat, installed by coreutils) byte-for-byte on all flag combinations
including binary input, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Concatenate one or more files (or stdin) to stdout with no transformation by default.
- G2: Support line-numbering flags (-n, -b) that prepend line numbers to output.
- G3: Support the blank-squeezing flag (-s) that collapses consecutive blank lines into one.
- G4: Support non-printing display flags (-v, -E, -T, -A, -e, -t) that make control characters and special bytes visible.
- G5: Pass binary data through without corruption when no transformation flags are active.

<!-- req: R1 -->
## R1 - Default behavior (no flags)

<!-- req: R1.1 -->
### R1.1

Must read each named file in argument order and write its contents verbatim to stdout.

<!-- req: R1.2 -->
### R1.2

Must read from stdin when no file arguments are given, or when "-" is given as a filename.

<!-- req: R1.3 -->
### R1.3

Must support concatenating multiple files: each file's content is written in sequence with no separator.

<!-- req: R1.4 -->
### R1.4

Must not corrupt binary input: output bytes must be identical to input bytes when no transformation flags are active.

<!-- req: R1.5 -->
### R1.5

Must not add or remove newlines from the input.

<!-- req: R2 -->
## R2 - Line numbering (-n, -b)

<!-- req: R2.1 -->
### R2.1

-n must prepend a line number to every output line. The line number must be right-justified in a field of width 6, followed by a tab character and then the line content (format: "%6d\t%s"). Line numbering resets to 1 at the start of each cat invocation, not per file.

<!-- req: R2.2 -->
### R2.2

-b must prepend a line number only to non-blank lines. Blank lines receive no number and no tab prefix. -b implies -n (activates line numbering) but overrides it by skipping blank lines.

<!-- req: R2.3 -->
### R2.3

When -b and -n are both given, -b takes precedence (blank lines are not numbered). This matches cat.c:602 where number_nonblank overrides number.

<!-- req: R2.4 -->
### R2.4

A blank line is a line containing only a newline character (zero non-newline bytes). Lines with spaces or tabs are not blank.

<!-- req: R3 -->
## R3 - Blank-line squeezing (-s)

<!-- req: R3.1 -->
### R3.1

-s must suppress repeated blank lines: when two or more consecutive blank lines appear in the output, only one must be written. The first blank line is written; subsequent consecutive blank lines are discarded.

<!-- req: R3.2 -->
### R3.2

-s must apply across file boundaries when multiple files are concatenated: if the last line of file A and the first line of file B are both blank, they count as consecutive blank lines.

<!-- req: R3.3 -->
### R3.3

-s is compatible with -n and -b. When combined, squeezing is applied before numbering: the suppressed blank lines do not consume line numbers.

<!-- req: R4 -->
## R4 - Non-printing display (-v, -E, -T, -A, -e, -t)

<!-- req: R4.1 -->
### R4.1

-v must display non-printing characters using caret notation and M- prefix. Control characters (0x00-0x1F except 0x09 tab and 0x0A newline) must be shown as ^X where X is the character 64 positions higher (e.g., 0x01 -> "^A", 0x1B -> "^["). Characters in the range 0x80-0x9F must be shown as "M-^X". Characters in the range 0xA0-0xFE must be shown as "M-X" where X is the character minus 0x80. The DEL character (0x7F) must be shown as "^?". 0xFF must be shown as "M-^?".

<!-- req: R4.2 -->
### R4.2

-v must not alter tab (0x09) or newline (0x0A) characters. Those are the two control characters exempted from -v display.

<!-- req: R4.3 -->
### R4.3

-E must append a "$" character before each newline in the output. The newline itself is still written after the "$".

<!-- req: R4.4 -->
### R4.4

-T must display tab characters (0x09) as the two-character sequence "^I" rather than the tab character itself.

<!-- req: R4.5 -->
### R4.5

-A is equivalent to -v -E -T combined. All three transformations are active simultaneously.

<!-- req: R4.6 -->
### R4.6

-e is equivalent to -v -E combined (show non-printing, show ends).

<!-- req: R4.7 -->
### R4.7

-t is equivalent to -v -T combined (show non-printing, show tabs).

<!-- req: R4.8 -->
### R4.8

-u is accepted but has no effect (cat.c:616: "we provide the -u feature unconditionally"). The flag must not produce an error.

<!-- req: R4.9 -->
### R4.9

Transformation flags are compatible with -n, -b, and -s. The order of application is: squeeze blanks (-s), then apply non-printing display (-v/-T), then append end-of-line marker (-E), then prepend line number (-n/-b).

<!-- req: R5 -->
## R5 - Error handling and exit codes

<!-- req: R5.1 -->
### R5.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R5.2 -->
### R5.2

Must exit 1 when any input file cannot be opened. The error message must be written to stderr. cat must continue processing remaining file arguments after the error.

<!-- req: R5.3 -->
### R5.3

Must exit 1 when a write error occurs on stdout (e.g., SIGPIPE or full disk). The write error must be detected and reported; the process must not hang.

<!-- req: R5.4 -->
### R5.4

Must not exit non-zero due to SIGPIPE when stdout is closed by a downstream consumer. At startup, install a SIGPIPE handler: use signal.Notify(c, syscall.SIGPIPE) with a buffered channel of size 1; in a dedicated goroutine call os.Exit(0) when the channel receives. Do not use signal.Ignore (deferred cleanup functions must not run on SIGPIPE, matching GNU behavior).

<!-- field: non_goals -->
## Non-goals

- cmd/cat does not implement the FIONREAD ioctl optimization from cat.c:298; it uses standard io.Copy which is sufficient for correctness.
- cmd/cat does not implement POSIX unbuffered output semantics for -u; the flag is accepted but ignored.
- cmd/cat does not implement terminal line-editing or interactive mode.
- cmd/cat does not detect when input and output refer to the same file and warn about it (GNU cat does; this is a diagnostic, not a correctness requirement).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/cat file1 file2 produces identical bytes to gcat file1 file2 for arbitrary file contents including binary.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

printf 'a\n\n\nb\n' | go run ./cmd/cat -n produces numbered lines, matching gcat -n output byte-for-byte.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.3](#r33)
- [R4.9](#r49)

<!-- ac: AC3 -->
### AC3

printf 'a\n\n\nb\n' | go run ./cmd/cat -s produces a single blank line between 'a' and 'b', matching gcat -s.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.9](#r49)

<!-- ac: AC4 -->
### AC4

printf '\x01\x09\x1b\x7f\x80\xff' | go run ./cmd/cat -v produces the correct caret and M- notation, matching gcat -v byte-for-byte.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)
- [R4.2](#r42)
- [R4.5](#r45)
- [R4.6](#r46)
- [R4.7](#r47)
- [R4.9](#r49)

<!-- ac: AC5 -->
### AC5

Differential test against gcat passes for all flag combinations: -n, -b, -s, -v, -E, -T, -A, -e, -t, and combinations thereof, on text and binary inputs.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
- [R4.5](#r45)
- [R4.6](#r46)
- [R4.7](#r47)
- [R4.9](#r49)

<!-- ac: AC6 -->
### AC6

go run ./cmd/cat on a non-existent file prints an error to stderr, exits 1, and still processes any other files on the command line.

<!-- field: traces -->
#### Traces

- [R4.8](#r48)
- [R5.1](#r51)
- [R5.2](#r52)
- [R5.3](#r53)
- [R5.4](#r54)

<!-- ac: AC7 -->
### AC7

cmd/cat compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
- [R4.5](#r45)
- [R4.6](#r46)
- [R4.7](#r47)
- [R4.8](#r48)
- [R4.9](#r49)
- [R5.1](#r51)
- [R5.2](#r52)
- [R5.3](#r53)
- [R5.4](#r54)
