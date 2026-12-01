---
id: srd082-stat
title: "cmd/stat: Display File Status"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS ships a BSD stat that differs from GNU stat in default output format, format
string syntax, and flag names. GNU stat supports printf-style format strings for
customizable output. The Go implementation must match the Homebrew GNU reference binary
(gstat, installed by coreutils) byte-for-byte on all flag combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Display file status information (size, permissions, timestamps, inode, etc.).
- G2: Support printf-style format strings for custom output via --format (-c).
- G3: Support filesystem status mode via --file-system (-f).
- G4: Verify functional parity against gstat via differential testing.

<!-- req: R1 -->
## R1 - Default file status

<!-- req: R1.1 -->
### R1.1

Must display file status for each named file argument using the default multi-line format matching GNU stat output (File, Size, Blocks, IO Block, file type, Device, Inode, Links, Access mode, Uid, Gid, Access time, Modify time, Change time, Birth time).

<!-- req: R2 -->
## R2 - File listing options

<!-- req: R2.1 -->
### R2.1

Must process multiple file arguments in order, printing status for each.

<!-- req: R2.2 -->
### R2.2

-L or --dereference must follow symlinks and report the target file's status instead of the link itself.

<!-- req: R2.3 -->
### R2.3

Must exit 1 when any named file does not exist or cannot be accessed, printing an error to stderr, and continue processing remaining files.

<!-- req: R3 -->
## R3 - Format strings

<!-- req: R3.1 -->
### R3.1

-c FORMAT or --format=FORMAT must use FORMAT as a printf-style format string. Must support directives: %a (access rights octal), %A (access rights human), %b (blocks allocated), %B (block size), %d (device number decimal), %D (device number hex), %f (raw mode hex), %F (file type), %g (group ID), %G (group name), %h (hard links), %i (inode), %m (mount point), %n (file name), %N (quoted file name with symlink target), %o (optimal I/O size), %s (total size bytes), %t (major device type hex), %T (minor device type hex), %u (user ID), %U (user name), %w (birth time human), %W (birth time epoch), %x (access time human), %X (access time epoch), %y (modify time human), %Y (modify time epoch), %z (change time human), %Z (change time epoch).

<!-- req: R4 -->
## R4 - Printf and terse output

<!-- req: R4.1 -->
### R4.1

--printf=FORMAT must work like --format but interpret backslash escapes (\n, \t, etc.) and not append a trailing newline.

<!-- req: R4.2 -->
### R4.2

-t or --terse must produce terse output (single line of space-separated fields) matching GNU stat --terse format.

<!-- req: R5 -->
## R5 - Filesystem status

<!-- req: R5.1 -->
### R5.1

-f or --file-system must display filesystem status instead of file status. Output includes filesystem type, block size, total/free/available blocks and inodes.

<!-- req: R6 -->
## R6 - Filesystem format directives

<!-- req: R6.1 -->
### R6.1

Format directives in --file-system mode differ from file mode: %a (free blocks available to non-root), %b (total blocks), %c (total inodes), %d (free inodes), %f (free blocks), %i (filesystem ID hex), %l (max filename length), %n (file name), %s (block size optimal), %S (fundamental block size), %t (filesystem type hex), %T (filesystem type name).

<!-- req: R7 -->
## R7 - Exit codes and SIGPIPE

<!-- req: R7.1 -->
### R7.1

Must exit 0 when all files are processed successfully.

<!-- req: R7.2 -->
### R7.2

Must exit 1 when any file cannot be accessed or an invalid format directive is used.

<!-- req: R7.3 -->
### R7.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/stat does not implement SELinux context display (--context).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

stat on a regular file produces multi-line status output matching gstat.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.3](#r23)

<!-- ac: AC2 -->
### AC2

stat -c '%s %n' file produces size and name, matching gstat -c '%s %n'.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC3 -->
### AC3

stat -f / produces filesystem status matching gstat -f /.

<!-- field: traces -->
#### Traces

- [R5.1](#r51)
- [R6.1](#r61)

<!-- ac: AC4 -->
### AC4

Differential test against gstat passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R3.1](#r31)
- [R5.1](#r51)

<!-- ac: AC5 -->
### AC5

cmd/stat compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R4.1](#r41)
- [R4.2](#r42)
- [R5.1](#r51)
- [R6.1](#r61)
- [R7.1](#r71)
- [R7.2](#r72)
- [R7.3](#r73)
