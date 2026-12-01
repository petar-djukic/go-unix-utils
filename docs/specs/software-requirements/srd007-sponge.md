---
id: srd007-sponge
title: "cmd/sponge: Soak Stdin and Write to File"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell pipelines often need to process a file and write the result back to the same
file. The naive form "cmd file | redirect > file" truncates the output file before
cmd finishes reading it, producing empty or corrupt output. sponge (from moreutils)
solves this by reading all of stdin into a buffer before opening the output file.
Only after stdin is fully consumed does sponge write to the named file, making the
idiom "cmd file | sponge file" safe.

The Go implementation must match the Homebrew reference binary (sponge, installed by
moreutils) byte-for-byte on all flag combinations and large-input behavior, verified
by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Read all of stdin into memory before opening the output file, guaranteeing that the output file is not opened until stdin is fully consumed.
- G2: Write the buffered content to the named output file atomically via a temp-file rename, preserving the original file's permissions if it exists.
- G3: Support append mode (-a) that prepends the original file content before the stdin content in the output.
- G4: Support passthrough mode (no output filename) that writes buffered stdin to stdout.
- G5: Handle large stdin inputs that exceed available memory by spilling to a temp file.

<!-- req: R1 -->
## R1 - Core soak-before-write contract

<!-- req: R1.1 -->
### R1.1

Must read all bytes from stdin before opening or creating the output file. Opening the output file before stdin is closed violates the core contract and is not permitted.

<!-- req: R1.2 -->
### R1.2

Must buffer stdin in memory using a dynamically grown buffer starting at 8192 bytes, doubling on overflow, matching sponge.c:BUFF_SIZE and the realloc loop at sponge.c:313-324.

<!-- req: R1.3 -->
### R1.3

When the in-memory buffer would exceed the available memory threshold (derived from physmem_available() in the reference; in Go, use runtime.MemStats or a fixed fraction of RLIMIT_DATA), must spill the current buffer to a temp file and continue reading. The spill must be transparent: the final output is still a single concatenated byte stream.

<!-- req: R1.4 -->
### R1.4

Must create the temp file in the directory specified by the TMPDIR environment variable, or "/tmp" if TMPDIR is not set. The temp file name must follow the pattern "sponge.XXXXXX" (mkstemp-style random suffix).

<!-- req: R1.5 -->
### R1.5

Must register a cleanup handler (atexit equivalent in Go: defer or os/signal) that deletes the temp file if the process exits or receives SIGINT, SIGTERM, SIGHUP, or SIGPIPE before the rename completes.

<!-- req: R2 -->
## R2 - Output file handling

<!-- req: R2.1 -->
### R2.1

When an output filename is given, must attempt an atomic rename of the temp file to the output filename when the output file is a regular file or does not yet exist (sponge.c:371-373).

<!-- req: R2.2 -->
### R2.2

When the rename fails (e.g., cross-device move), must fall back to a byte-for-byte copy of the temp file content to the output file, then delete the temp file.

<!-- req: R2.3 -->
### R2.3

When the output file already exists, must preserve its file mode (permissions) by reading the mode via lstat before writing and applying it to the output file via chmod (sponge.c:338-346). When the output file does not exist, must apply the default mode 0666 masked by the process umask.

<!-- req: R2.4 -->
### R2.4

Must use lstat (not stat) to check whether the output path exists and is a regular file (sponge.c:332-333). This matters when the output path is a symlink: sponge must replace the symlink target, not follow it blindly.

<!-- req: R2.5 -->
### R2.5

The output file must never be in a partially-written state observable by other processes. Either the rename succeeds atomically or the copy completes before the old file is removed.

<!-- req: R3 -->
## R3 - Append mode (-a)

<!-- req: R3.1 -->
### R3.1

-a must cause sponge to prepend the existing content of the output file to the stdin content before writing. The result is: [original file content][stdin content] written to the output file.

<!-- req: R3.2 -->
### R3.2

-a applies only when the output file already exists and is a regular file. When the output file does not exist, -a behaves identically to the default mode (creates a new file with stdin content).

<!-- req: R3.3 -->
### R3.3

The prepend operation must copy the original file content into the temp file first, then append the stdin buffer to the temp file (sponge.c:352-357). The original file must be read before the temp file is renamed over it.

<!-- req: R4 -->
## R4 - Passthrough mode (no output filename)

<!-- req: R4.1 -->
### R4.1

When no output filename is given, must write the buffered stdin content to stdout after stdin is fully consumed.

<!-- req: R4.2 -->
### R4.2

In passthrough mode with large input (temp file spill), must seek the temp file to the beginning and copy its content to stdout (sponge.c:403-406).

<!-- req: R4.3 -->
### R4.3

In passthrough mode with small input (buffer fits in memory), must write the in-memory buffer directly to stdout without creating or reading a temp file (sponge.c:408-411).

<!-- req: R5 -->
## R5 - Exit codes and error handling

<!-- req: R5.1 -->
### R5.1

Must exit 0 on success.

<!-- req: R5.2 -->
### R5.2

Must exit 1 when stdin cannot be read, when the temp file cannot be created or written, when the output file cannot be opened, or when the rename or copy fails. In all error cases, must print a descriptive error message to stderr via perror-equivalent before exiting.

<!-- req: R5.3 -->
### R5.3

Must exit 1 when memory allocation fails (buffer realloc). Must print an error and exit rather than panicking.

<!-- req: R5.4 -->
### R5.4

Must clean up the temp file on exit in all error paths. The temp file must not persist after the process exits, whether due to success or failure.

<!-- req: R6 -->
## R6 - Differential testing

<!-- req: R6.1 -->
### R6.1

Differential tests must compare the content of the output file (not stdout) after both the Go binary and the reference binary have exited, using file-content comparison provided by pkg/testutils.

<!-- req: R6.2 -->
### R6.2

Tests must cover: small stdin (fits in memory), large stdin (forces temp file spill, tested with input larger than 1 MB), append mode, passthrough mode (no filename), output file does not exist, output file already exists (mode preservation), and the cross-device rename fallback (tested by placing the output file on a different filesystem from TMPDIR).

<!-- field: non_goals -->
## Non-goals

- cmd/sponge does not implement interactive editing or prompt modes.
- cmd/sponge does not implement a --buffer-size flag; the buffer size is determined automatically.
- cmd/sponge does not follow symlinks for the output file path; it operates on the path as given.
- cmd/sponge does not implement atomic writes for passthrough mode (stdout); atomicity applies only to named output files.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

seq 1 100 | go run ./cmd/sponge /tmp/out.txt && cat /tmp/out.txt produces 100 lines 1-100, confirming stdin was fully read before the file was opened.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R5.2](#r52)
- [R6.2](#r62)

<!-- ac: AC2 -->
### AC2

The soak-before-write contract is verifiable by the test harness creating a file, running 'cat file | sponge file' and confirming the output equals the original input (not an empty file).

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC3 -->
### AC3

printf 'appended\n' | go run ./cmd/sponge -a /tmp/existing.txt prepends the original content of existing.txt before 'appended', matching gsponge -a behavior.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC4 -->
### AC4

printf 'hello' | go run ./cmd/sponge produces 'hello' on stdout, matching gsponge with no filename.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC5 -->
### AC5

Differential test against sponge reference binary passes for small input, large input (1 MB+), append mode, and passthrough mode.

<!-- field: traces -->
#### Traces

- [R6.1](#r61)
- [R6.2](#r62)

<!-- ac: AC6 -->
### AC6

cmd/sponge compiles with no warnings under golangci-lint.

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
- [R2.5](#r25)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R5.1](#r51)
- [R5.2](#r52)
- [R5.3](#r53)
- [R5.4](#r54)
- [R6.1](#r61)
- [R6.2](#r62)
