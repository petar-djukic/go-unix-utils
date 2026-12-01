---
id: srd002-sys
title: "pkg/sys: Syscall Abstractions"
---

<!-- field: problem -->
## Problem

Four utilities (ls, du, find, xargs) need OS-level capabilities that Go's standard
library does not expose in a portable, stable form: terminal-width queries, extended
file metadata (hard-link count, device and inode numbers, physical block counts),
and signal handling for SIGPIPE and SIGWINCH. On Darwin and Linux these syscalls
diverge in struct layout (st_mtimespec vs st_mtim, st_blocks interpretation) and
available interfaces (TIOCGWINSZ ioctl). Without pkg/sys each cmd/ package would
import syscall or golang.org/x/sys directly, duplicating the Darwin/Linux divergence
handling and making it harder to test or audit the syscall surface.

pkg/sys provides a stable, tested interface for these three capability areas. Each
capability is driven by at least one concrete utility requirement derived from C source
analysis (see dependency-map.yaml).

<!-- field: goals -->
## Goals

- G1: Provide a portable terminal-width query and SIGPIPE handler that work on Darwin and Linux without cgo.
- G2: Expose extended file metadata (st_nlink, st_uid, st_gid, st_rdev, st_blocks, st_ino, st_dev) not available from os.FileInfo.
- G3: Provide a SIGWINCH handler that calls a user-supplied callback when the terminal is resized.

<!-- req: R1 -->
## R1 - Terminal width and TTY detection

<!-- req: R1.1 -->
### R1.1

Must provide func TerminalWidth() (int, error) that returns the current terminal column count by calling ioctl(TIOCGWINSZ) on stdout. Returns an error (not panic) when stdout is not a terminal or when ioctl fails.

<!-- req: R1.2 -->
### R1.2

Must use golang.org/x/sys/unix (the project's only external dependency) to perform the TIOCGWINSZ ioctl; must not shell out to tput or stty and must not import golang.org/x/term.

<!-- req: R1.3 -->
### R1.3

Must provide func IsTerminal(fd uintptr) bool that returns true when the file
descriptor refers to a terminal, and false otherwise. Implementation: call
golang.org/x/sys/unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ) and return
err == nil. Returns false for pipes, regular files, and non-terminal descriptors.
The caller (pkg/format ColorEnabled) is responsible for extracting the fd from an
io.Writer via type assertion to *os.File. Required by pkg/format to suppress color
output when stdout is redirected.

<!-- req: R1.4 -->
### R1.4

Utility context — ls (ls.c:2281): ls uses struct winsize to determine column count for its default multi-column layout and for the -w/--width flag default.

<!-- req: R1.5 -->
### R1.5

Must provide func InstallSIGPIPEHandler() that installs a SIGPIPE handler causing the
process to exit 0 when stdout or stderr is closed by a downstream consumer.
Implementation: use signal.Notify(c, syscall.SIGPIPE) with a buffered channel of
size 1; in a dedicated goroutine call os.Exit(0) when the channel receives. Must not
use signal.Ignore so that deferred cleanup functions do not run on SIGPIPE (matching
GNU behavior where SIGPIPE terminates silently).

<!-- req: R1.6 -->
### R1.6

InstallSIGPIPEHandler must be safe to call multiple times; only one goroutine per invocation is started.

<!-- req: R1.7 -->
### R1.7

Utility context — ls (ls.c:1600-1620): ls installs a SIGPIPE handler via sigaction so that piping ls output to head does not produce a broken-pipe error message. du, find, and xargs have the same requirement.

<!-- req: R2 -->
## R2 - Extended file metadata

<!-- req: R2.1 -->
### R2.1

Must provide func Stat(path string) (*FileInfo, error) and func Lstat(path string) (*FileInfo, error). Stat follows symbolic links (equivalent to os.Stat); Lstat does not follow symbolic links (equivalent to os.Lstat). Both return a *FileInfo populated from syscall.Stat_t.

<!-- req: R2.2 -->
### R2.2

FileInfo must be defined as the following named struct in package sys:

  type FileInfo struct {
      Mode    os.FileMode // file mode and type bits (from syscall.Stat_t.Mode)
      Size    int64       // apparent file size in bytes (st_size)
      Nlink   uint64      // hard-link count (st_nlink)
      Uid     uint32      // owner user ID (st_uid)
      Gid     uint32      // owner group ID (st_gid)
      Rdev    uint64      // device ID for special files (st_rdev)
      Dev     uint64      // device ID of the containing filesystem (st_dev)
      Ino     uint64      // inode number (st_ino)
      Blocks  int64       // number of 512-byte blocks allocated (st_blocks)
      Blksize int64       // preferred I/O block size (st_blksize)
      ModTime time.Time   // modification time (st_mtime / st_mtimespec)
      Info    os.FileInfo // underlying os.FileInfo for os package compatibility
  }

<!-- req: R2.3 -->
### R2.3

Must abstract the Darwin/Linux divergence in struct field names (st_mtimespec on Darwin vs st_mtim on Linux; st_blocks interpretation) so callers use a single API regardless of target platform.

<!-- req: R2.4 -->
### R2.4

Utility context — ls (ls.c:213, 371): ls needs Nlink, Uid, Gid, Rdev, Mode for -l format; Blocks for -s; Ino for -i.

<!-- req: R2.5 -->
### R2.5

Utility context — du (du.c:554): du needs Dev and Ino for hard-link deduplication, and Blocks for physical block-count accumulation.

<!-- req: R2.6 -->
### R2.6

Utility context — find (find/ftsfind.c:172): find predicates (-type, -size, -newer, -perm, -uid, -gid) require Mode, Size, ModTime, Uid, Gid, Nlink from the stat struct.

<!-- req: R3 -->
## R3 - SIGWINCH handling

<!-- req: R3.1 -->
### R3.1

Must provide func OnTerminalResize(callback func(width int)) that registers a SIGWINCH handler. When the terminal is resized, the handler calls TerminalWidth() and invokes the callback with the new width. If TerminalWidth() returns an error the callback is not invoked.

<!-- req: R3.2 -->
### R3.2

Must support multiple calls to OnTerminalResize; each registered callback must be called on resize. Callbacks are called in registration order.

<!-- req: R3.3 -->
### R3.3

Utility context — ls (ls.c:2281, SIGWINCH registration): ls re-queries terminal width on SIGWINCH to re-format output when the terminal window is resized during a long listing.

<!-- field: non_goals -->
## Non-goals

- pkg/sys does not wrap all of syscall or golang.org/x/sys; it exposes only the surfaces required by the current utility batch.
- pkg/sys does not provide file-watching or inotify/kqueue interfaces.
- pkg/sys does not handle SIGUSR1/SIGUSR2 (find's debug output); those are deferred to the find SRD.
- pkg/sys does not provide process-group or terminal control (TIOCGPGRP, tcsetpgrp); those are deferred to the xargs SRD.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

TerminalWidth() returns a positive integer when called in a test with a pseudo-terminal (golang.org/x/term's test helpers or os.Pipe() as a TTY substitute is acceptable).

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)

<!-- ac: AC2 -->
### AC2

Stat() and Lstat() on a known file return FileInfo with correct Nlink, Uid, Gid, Dev, Ino, and Blocks values as confirmed by running stat(1) on the same file.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)

<!-- ac: AC3 -->
### AC3

Lstat() on a symlink returns the symlink's own st_mode (type bits show symlink), not the target's mode.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)

<!-- ac: AC4 -->
### AC4

InstallSIGPIPEHandler() causes a process writing to a broken pipe to exit 0 rather than printing a write error.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.5](#r15)
- [R1.7](#r17)
- [R2.1](#r21)
- [R3.1](#r31)

<!-- ac: AC5 -->
### AC5

All pkg/sys code compiles on both darwin/arm64 and linux/amd64 with no build errors and no cgo.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.5](#r15)
- [R1.7](#r17)
- [R2.1](#r21)
- [R3.1](#r31)

<!-- ac: AC6 -->
### AC6

All pkg/sys code compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R1.7](#r17)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R2.5](#r25)
- [R2.6](#r26)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- exports:
  1. - name: FileInfo
     - signature: type FileInfo struct { Mode os.FileMode; Size int64; Nlink uint64; Uid uint32; Gid uint32; Rdev uint64; Dev uint64; Ino uint64; Blocks int64; Blksize int64; ModTime time.Time; AccessTime time.Time; ChangeTime time.Time; Info os.FileInfo }
  1. - name: Stat
     - signature: func Stat(path string) (*FileInfo, error)
  1. - name: Lstat
     - signature: func Lstat(path string) (*FileInfo, error)
  1. - name: TerminalWidth
     - signature: func TerminalWidth() (int, error)
  1. - name: IsTerminal
     - signature: func IsTerminal(fd uintptr) bool
  1. - name: InstallSIGPIPEHandler
     - signature: func InstallSIGPIPEHandler()
  1. - name: OnTerminalResize
     - signature: func OnTerminalResize(callback func(width int))
- imports:
  1. os
  1. os/signal
  1. syscall
  1. time
  1. golang.org/x/sys/unix
- import_constraints:
  1. Must not import any cmd/ package.
  1. Must not import any other pkg/ package.
