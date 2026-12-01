---
id: srd004-ts
title: "cmd/ts: Timestamp Stdin Lines"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell pipelines that process log output often need each line annotated with the time
it arrived. The standard Unix tools offer no built-in way to prepend a timestamp to
each stdin line. ts (from moreutils) fills this gap: it reads stdin line by line and
writes each line to stdout prefixed with a strftime-formatted timestamp. The Go
implementation must match the Homebrew reference binary (ts, installed by moreutils)
byte-for-byte on all flag combinations, verified by differential testing via
pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Prepend a strftime timestamp to each stdin line with the default format "%b %d %H:%M:%S".
- G2: Support custom strftime format strings including the ts-specific subsecond extensions %.S, %.s, and %.T.
- G3: Support incremental and elapsed-time modes (-i and -s) that show time between lines or time since start.
- G4: Support monotonic clock mode (-m) for timestamp sources that must not jump on wall-clock adjustments.
- G5: Support relative-time conversion mode (-r) that rewrites existing timestamps in stdin to relative age strings.

<!-- req: R1 -->
## R1 - Default behavior (no flags)

<!-- req: R1.1 -->
### R1.1

Must read stdin line by line (newline-delimited). Each line must be written to stdout prefixed by a timestamp and a single space.

<!-- req: R1.2 -->
### R1.2

The default timestamp format must be "%b %d %H:%M:%S" (strftime, e.g. "Feb 19 14:05:32"). The format must be evaluated at the time each line is received, not at startup.

<!-- req: R1.3 -->
### R1.3

Must flush stdout after each line so that downstream consumers receive timestamps in real time.

<!-- req: R1.4 -->
### R1.4

Must preserve the original newline at the end of each line; must not add an extra newline.

<!-- req: R1.5 -->
### R1.5

Must pass through partial lines (lines not terminated by a newline at EOF) with a timestamp prefix.

<!-- req: R1.6 -->
### R1.6

Exit code must be 0 after stdin is closed with EOF. Must not exit non-zero due to SIGPIPE when stdout is closed by a downstream consumer.

<!-- req: R2 -->
## R2 - Custom format string

<!-- req: R2.1 -->
### R2.1

Must accept an optional positional argument specifying a custom strftime format string, e.g. "ts '%Y-%m-%dT%H:%M:%S'".

<!-- req: R2.2 -->
### R2.2

Must support all standard strftime(3) conversion specifications available on the target platform.

<!-- req: R2.3 -->
### R2.3

Must support three ts-specific subsecond extensions: %.S (seconds with microsecond suffix, e.g. "32.001234"), %.s (Unix epoch with microsecond suffix, e.g. "1708358732.001234"), %.T (HH:MM:SS with microsecond suffix, e.g. "14:05:32.001234"). These extensions require Time::HiRes in the Perl reference; the Go implementation must use time.Now() sub-nanosecond precision formatted to six decimal places.

<!-- req: R2.4 -->
### R2.4

When a subsecond extension is used in the format string, must obtain both the second and microsecond components atomically from a single time sample per line.

<!-- req: R3 -->
## R3 - Incremental mode (-i)

<!-- req: R3.1 -->
### R3.1

-i must change the timestamp to the time elapsed since the previous line was received. The first line's timestamp is the time elapsed since ts started.

<!-- req: R3.2 -->
### R3.2

The default format in -i mode must be "%H:%M:%S". The TZ environment must be set to GMT so that strftime on a delta-second value produces a correct elapsed string (e.g., 5 seconds since last line → "00:00:05").

<!-- req: R3.3 -->
### R3.3

A custom format argument overrides the -i default format. The TZ=GMT behavior still applies.

<!-- req: R3.4 -->
### R3.4

-i and -s are mutually exclusive; passing both must print a usage error to stderr and exit non-zero.

<!-- req: R4 -->
## R4 - Elapsed-since-start mode (-s)

<!-- req: R4.1 -->
### R4.1

-s must change the timestamp to the time elapsed since ts started, increasing monotonically across lines (unlike -i which resets per line).

<!-- req: R4.2 -->
### R4.2

The default format in -s mode must be "%H:%M:%S" with TZ=GMT, same as -i.

<!-- req: R4.3 -->
### R4.3

A custom format argument overrides the -s default format.

<!-- req: R5 -->
## R5 - Monotonic clock mode (-m)

<!-- req: R5.1 -->
### R5.1

-m must use the system's monotonic clock (CLOCK_MONOTONIC via time.Now() in Go, which automatically uses the monotonic reading) instead of the wall clock for timestamp sampling.

<!-- req: R5.2 -->
### R5.2

-m is compatible with all format modes (-i, -s, default) and with custom format strings including subsecond extensions.

<!-- req: R5.3 -->
### R5.3

When -m is active, the timestamp must not jump backwards or exhibit discontinuities if the wall clock is adjusted (e.g., by NTP) while ts is running.

<!-- req: R6 -->
## R6 - Relative-time parsing and age output

<!-- req: R6.1 -->
### R6.1

-r must scan each input line for known timestamp patterns and replace each match with a human-readable relative age string (e.g., "15m5s ago").

<!-- req: R6.2 -->
### R6.2

Must recognize the following timestamp patterns from the Perl source regex: syslog format ("Jan  5 14:30:00"), ISO-8601 ("2024-01-05T14:30:00.000Z"), RFC 2822 with optional day ("16 Jun 94 07:29:35 GMT"), lastlog format ("Mon Jan  5 14:30").

<!-- req: R10 -->
## R10 - Relative-time format override and integration

<!-- req: R10.1 -->
### R10.1

When -r and a format string are both given, must convert matched timestamps to the specified format via strftime rather than to a relative string.

<!-- req: R10.2 -->
### R10.2

Lines with no recognizable timestamp must be passed through unchanged.

<!-- req: R10.3 -->
### R10.3

-r is mutually exclusive with -i and -s; passing both must print a usage error to stderr and exit non-zero.

<!-- req: R7 -->
## R7 - Exit codes and error handling

<!-- req: R7.1 -->
### R7.1

Must exit 0 on clean EOF from stdin.

<!-- req: R7.2 -->
### R7.2

Must exit non-zero and print a usage message to stderr when an unrecognized flag is given.

<!-- req: R7.3 -->
### R7.3

Must exit non-zero when -r mode is requested but the timestamp parsing dependency (equivalent of Date::Parse) is unavailable. In the Go implementation this means the parsing library must be compiled in, so this condition cannot arise; document the invariant in the implementation.

<!-- req: R8 -->
## R8 - Environment

<!-- req: R8.1 -->
### R8.1

Must respect the TZ environment variable to determine the local time zone for wall-clock timestamps (non -i/-s modes). Setting TZ=UTC must cause timestamps to be in UTC.

<!-- req: R8.2 -->
### R8.2

In -i and -s modes, must use TZ=GMT internally for elapsed-time formatting regardless of the user's TZ setting, matching the Perl source behavior.

<!-- req: R9 -->
## R9 - Differential testing

<!-- req: R9.1 -->
### R9.1

Differential tests must use testutils.TimestampNormalizer (type func([]byte) []byte, defined in pkg/testutils) to replace wall-clock timestamps in output with a fixed placeholder before comparing Go and reference binary outputs. Pass it in the DiffTest.Normalize slice. The normalizer matches strftime-formatted patterns such as "Feb 19 14:05:32" and replaces them with a fixed string so that wall-clock differences do not cause test failures.

<!-- req: R9.2 -->
### R9.2

Tests must cover: default format, custom strftime format, -s mode, -i mode, -m mode (with monotonic normalization), multi-line stdin, empty stdin, and partial last line (no trailing newline).

<!-- field: non_goals -->
## Non-goals

- cmd/ts does not implement egrep-style timestamp colorization.
- cmd/ts does not read from files; it reads only from stdin.
- cmd/ts does not support localized date parsing in -r mode (the Perl source explicitly notes this limitation).
- cmd/ts does not implement --help or --version flags beyond a usage string on bad input.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo 'hello world' | go run ./cmd/ts produces a line matching the pattern: '<month> <day> <HH:MM:SS> hello world'.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)

<!-- ac: AC2 -->
### AC2

printf 'a\nb\nc\n' | go run ./cmd/ts -s produces three lines with monotonically increasing elapsed timestamps.

<!-- field: traces -->
#### Traces

- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R5.2](#r52)
- [R8.1](#r81)
- [R8.2](#r82)
- [R9.2](#r92)

<!-- ac: AC3 -->
### AC3

Differential test against ts reference binary passes with TimestampNormalizer applied for default, -s, and -i modes on a 10-line stdin input.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.6](#r16)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R5.2](#r52)
- [R10.3](#r103)
- [R7.1](#r71)
- [R8.1](#r81)
- [R8.2](#r82)
- [R9.1](#r91)
- [R9.2](#r92)

<!-- ac: AC4 -->
### AC4

ts with an invalid flag prints a usage message to stderr and exits non-zero.

<!-- field: traces -->
#### Traces

- [R3.4](#r34)
- [R10.3](#r103)
- [R7.2](#r72)

<!-- ac: AC5 -->
### AC5

Empty stdin (immediate EOF) produces no output and exits 0.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.6](#r16)
- [R3.4](#r34)
- [R10.3](#r103)
- [R7.1](#r71)
- [R7.2](#r72)
- [R7.3](#r73)
- [R9.2](#r92)

<!-- ac: AC6 -->
### AC6

cmd/ts compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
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
- [R5.1](#r51)
- [R5.2](#r52)
- [R5.3](#r53)
- [R6.1](#r61)
- [R6.2](#r62)
- [R7.1](#r71)
- [R7.2](#r72)
- [R7.3](#r73)
- [R8.1](#r81)
- [R8.2](#r82)
- [R9.1](#r91)
- [R9.2](#r92)
- [R10.1](#r101)
- [R10.2](#r102)
- [R10.3](#r103)
