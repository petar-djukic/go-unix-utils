---
id: srd060-date
title: "cmd/date: Display and Format Date and Time"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and log pipelines use date to print the current date and time in configurable
formats. The macOS BSD date differs from GNU date in format string syntax, the -d flag
(BSD uses -d for DST adjustment, GNU uses -d for parsing arbitrary date strings), and
timezone handling. The Go implementation must match the Homebrew GNU reference binary
(gdate, installed by coreutils) in output and exit codes for all supported flag
combinations, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the current date and time to stdout in a configurable format.
- G2: Support custom output format strings via the +FORMAT argument.
- G3: Support displaying a specific date via -d/--date instead of the current time.
- G4: Verify functional parity against gdate via differential testing.

<!-- req: R1 -->
## R1 - Default behavior and format strings

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must print the current date and time in the default format and exit 0.

<!-- req: R1.2 -->
### R1.2

When a +FORMAT argument is given, must format the date according to the strftime-style format string and print the result followed by a newline.

<!-- req: R1.3 -->
### R1.3

Must support all standard strftime conversion specifications including %Y (year), %m (month), %d (day), %H (hour), %M (minute), %S (second), %Z (timezone name), %s (seconds since epoch), %N (nanoseconds), %A (weekday name), %B (month name), %j (day of year), %u (day of week 1-7), and %w (day of week 0-6).

<!-- req: R1.4 -->
### R1.4

Must support GNU extensions including %P (lowercase am/pm) and padding modifiers (%-d for no padding, %_d for space padding, %0d for zero padding).

<!-- req: R2 -->
## R2 - Date string parsing (-d/--date)

<!-- req: R2.1 -->
### R2.1

-d STRING or --date=STRING must display the date described by STRING instead of the current time.

<!-- req: R2.2 -->
### R2.2

Must parse epoch timestamps prefixed with @ (e.g., -d @1234567890).

<!-- req: R2.3 -->
### R2.3

Must parse ISO 8601 date strings (e.g., -d '2024-01-15 10:30:00').

<!-- req: R2.4 -->
### R2.4

When the date string cannot be parsed, must print an error to stderr and exit 1.

<!-- req: R3 -->
## R3 - UTC mode and reference time

<!-- req: R3.1 -->
### R3.1

-u or --utc or --universal must display the date in UTC instead of the local timezone.

<!-- req: R3.2 -->
### R3.2

-r FILE or --reference=FILE must display the last modification time of FILE instead of the current time.

<!-- req: R3.3 -->
### R3.3

When the referenced file does not exist, must print an error to stderr and exit 1.

<!-- req: R3.4 -->
### R3.4

Must not read from stdin. Must write formatted output to stdout only.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when the date is displayed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when an invalid date string is given or a referenced file does not exist.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout and exit codes between the Go binary and the reference binary via pkg/testutils. Tests must use fixed dates via -d @EPOCH to ensure deterministic output.

<!-- req: R4.4 -->
### R4.4

Tests must cover: default output with fixed epoch, +FORMAT with various conversion specs, -d with epoch and ISO strings, -u UTC mode, -r reference file, padding modifiers, and error cases (invalid date, missing file).

<!-- field: non_goals -->
## Non-goals

- cmd/date does not implement -s/--set to set the system clock.
- cmd/date does not implement --rfc-3339 or --rfc-email output modes beyond what +FORMAT can express.
- cmd/date does not parse relative date strings (e.g., "yesterday", "2 days ago") which require GNU date's complex natural language parser.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/date -d @0 '+%Y-%m-%d %H:%M:%S' produces '1970-01-01 00:00:00' under TZ=UTC, matching gdate.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC2 -->
### AC2

go run ./cmd/date -u -d @1700000000 '+%s' produces '1700000000', matching gdate.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)

<!-- ac: AC3 -->
### AC3

go run ./cmd/date -d 'invalid' exits 1 with error on stderr, matching gdate.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)
- [R4.1](#r41)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

go run ./cmd/date -r /tmp/testfile '+%Y' prints the file modification year, matching gdate.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)

<!-- ac: AC5 -->
### AC5

Differential test against gdate passes for all flag combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/date compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
