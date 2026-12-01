---
id: srd017-tee
title: "cmd/tee: Read Stdin and Write to Stdout and Files"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Pipelines often need to capture intermediate output to a file while passing it through
to the next stage. tee reads stdin and writes the data to both stdout and one or more
named files simultaneously. The macOS BSD tee differs from GNU tee in SIGPIPE handling
and append semantics on multiple files. The Go implementation must match the Homebrew
GNU reference binary (gtee, installed by coreutils) byte-for-byte on all flag
combinations and multi-file behavior, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Copy stdin to stdout and to one or more named files simultaneously.
- G2: Support append mode (-a) that adds to existing files instead of truncating them.
- G3: Handle SIGINT suppression (-i) for use in pipelines where the user may interrupt the downstream consumer.

<!-- req: R1 -->
## R1 - Core copy behavior

<!-- req: R1.1 -->
### R1.1

Must read all bytes from stdin and write them to stdout. Simultaneously, must write the same bytes to each named output file in the order they appear on the command line.

<!-- req: R1.2 -->
### R1.2

When no file arguments are given, must copy stdin to stdout only (passthrough mode).

<!-- req: R1.3 -->
### R1.3

Must create output files that do not exist. Must truncate existing output files to zero length before writing, unless -a is given.

<!-- req: R1.4 -->
### R1.4

When "-" appears as a file argument, must treat it as an additional reference to stdout. The data is still written to stdout once (not duplicated), matching GNU tee behavior.

<!-- req: R1.5 -->
### R1.5

Must write output in the order received from stdin. Buffering is permitted but must not reorder data.

<!-- req: R2 -->
## R2 - Append mode (-a) and SIGINT suppression (-i)

<!-- req: R2.1 -->
### R2.1

-a or --append must open each output file in append mode (O_APPEND). Existing file content is preserved and new data is appended after it.

<!-- req: R2.2 -->
### R2.2

-i or --ignore-interrupts must cause tee to ignore the SIGINT signal. Without -i, SIGINT terminates tee normally. With -i, tee continues reading and writing until stdin reaches EOF or a write error occurs.

<!-- req: R2.3 -->
### R2.3

-a and -i may be combined. Their effects are independent.

<!-- req: R3 -->
## R3 - Error handling and exit codes

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all output files and stdout are written successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when any output file cannot be opened or written. Must print a diagnostic message to stderr identifying the failed file.

<!-- req: R3.3 -->
### R3.3

When one output file fails, must continue writing to the remaining output files and stdout. A single file failure does not stop output to other destinations.

<!-- req: R3.4 -->
### R3.4

Must exit 1 when a write error occurs on stdout (e.g., broken pipe without -p mode). The default GNU tee behavior exits on EPIPE to stdout.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout output, output file content, and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: single file, multiple files, append mode (-a), passthrough mode (no files), SIGINT suppression (-i with a signal sent during operation), and write-error handling (output to a read-only path).

<!-- req: R4.3 -->
### R4.3

Tests must verify that data written to each output file matches stdout byte-for-byte.

<!-- field: non_goals -->
## Non-goals

- cmd/tee does not implement --output-error modes (warn, warn-nopipe, exit, exit-nopipe) or the -p flag. These are advanced error-handling modes that add complexity beyond the scope of rel02.0.
- cmd/tee does not implement output buffering tuning; the default Go bufio buffer size is acceptable.
- cmd/tee does not support writing to named pipes (FIFOs) with special semantics beyond what the OS provides.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'hello\nworld\n' | go run ./cmd/tee /tmp/out.txt produces 'hello\nworld\n' on stdout and identical content in /tmp/out.txt, matching gtee.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

printf 'line1\n' | go run ./cmd/tee /tmp/a.txt /tmp/b.txt writes identical content to both files, matching gtee.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC3 -->
### AC3

printf 'new\n' | go run ./cmd/tee -a /tmp/existing.txt appends to the file without truncating, matching gtee -a.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R2.1](#r21)
- [R2.3](#r23)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

Differential test against gtee passes for single file, multiple files, append mode, passthrough, and write-error cases.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R3.2](#r32)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

cmd/tee compiles with no warnings under golangci-lint.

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
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
