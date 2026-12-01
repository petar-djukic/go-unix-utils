---
id: srd009-du
title: "cmd/du: Recursive Directory Disk Usage"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

du reports disk usage for directories and files, but macOS BSD du and GNU du diverge in
default block size (512-byte vs 1024-byte blocks), flag availability (-d vs --max-depth,
--apparent-size absent in BSD du), and output formatting. Scripts that parse du output
break when moving between platforms. The Go implementation must match the Homebrew GNU
reference binary (gdu, installed by coreutils) byte-for-byte on all in-scope flag
combinations, verified by differential testing via pkg/testutils.

du requires pkg/sys for extended file metadata (st_blocks for physical block counts,
st_dev and st_ino for hard-link deduplication) and pkg/format for human-readable size
conversion (-h flag). These shared components are specified in srd002-sys and
srd003-format respectively.

<!-- field: goals -->
## Goals

- G1: Report disk usage for directories by recursively accumulating block counts, matching GNU du default output.
- G2: Support summary mode (-s) to print only the total for each argument.
- G3: Support human-readable output (-h) matching GNU du -h formatting.
- G4: Support all-files mode (-a) to report sizes for individual files, not just directories.
- G5: Support depth limiting (-d N / --max-depth=N) to control recursion depth.
- G6: Support grand total (-c) to print a cumulative total after all arguments.
- G7: Support apparent size (--apparent-size) to report file size instead of block count.

<!-- req: R1 -->
## R1 - Default behavior

<!-- req: R1.1 -->
### R1.1

Must recurse into each directory argument and print the accumulated size and path for each subdirectory and the directory itself. When no arguments are given, must default to the current directory (".").

<!-- req: R1.2 -->
### R1.2

Must report sizes in 1024-byte (1K) block units by default. Each entry's size is fi.Blocks / 2 where fi.Blocks (int64) is the number of 512-byte blocks allocated (st_blocks from syscall.Stat_t). Obtain metadata via pkg/sys.Stat(path string) (*sys.FileInfo, error) — follows symbolic links. sys.FileInfo.Blocks int64 holds the 512-byte block count.

sys.FileInfo struct (embedded for reference):
  type FileInfo struct {
      Mode    os.FileMode
      Size    int64       // apparent file size in bytes (st_size)
      Nlink   uint64      // hard-link count (st_nlink)
      Uid     uint32      // owner user ID (st_uid)
      Gid     uint32      // owner group ID (st_gid)
      Rdev    uint64      // device ID for special files (st_rdev)
      Dev     uint64      // device ID of the containing filesystem (st_dev)
      Ino     uint64      // inode number (st_ino)
      Blocks  int64       // 512-byte blocks allocated (st_blocks)
      Blksize int64       // preferred I/O block size
      ModTime time.Time   // modification time
      Sys     os.FileInfo // underlying os.FileInfo
  }

<!-- req: R1.3 -->
### R1.3

Must print one line per entry in the format "SIZE\tPATH\n" where SIZE is a right-aligned integer (no leading spaces) and PATH is the relative path as given by the directory traversal.

<!-- req: R1.4 -->
### R1.4

Must not follow symbolic links during traversal. Use pkg/sys.Lstat(path string) (*sys.FileInfo, error) — does not follow symbolic links; returns the symlink's own metadata. pkg/sys.Lstat has the same return type as pkg/sys.Stat (see R1.2 for sys.FileInfo definition).

<!-- req: R1.5 -->
### R1.5

Must process multiple directory arguments in the order given on the command line. Each argument is traversed independently.

<!-- req: R2 -->
## R2 - Flag behavior

<!-- req: R2.1 -->
### R2.1

-h must display sizes as human-readable strings using binary mode (1024-based) via pkg/format.HumanSize(bytes int64, opts HumanSizeOpts) string with opts.Binary = true (1024-base units, suffixes K/M/G/T/P/E). -h applies to all output lines including the grand total line when -c is also given.

<!-- req: R2.2 -->
### R2.2

-s must print only one line per argument with the total size of that argument. When -s is given, subdirectory lines must not be printed. -s is equivalent to --max-depth=0.

<!-- req: R2.3 -->
### R2.3

-a must print a size line for every file encountered during traversal, not just directories. Without -a, only directory entries are printed (the default).

<!-- req: R2.4 -->
### R2.4

-d N (and the long form --max-depth=N) must limit the depth of reported entries. Depth 0 means only the argument itself (equivalent to -s). Depth 1 means the argument and its immediate children. Files and directories deeper than N are accumulated into their parent's total but not printed as separate lines.

<!-- req: R2.5 -->
### R2.5

-k must report sizes in 1024-byte blocks. Since 1K is already the default, -k has no visible effect but must be accepted without error for compatibility.

<!-- req: R2.6 -->
### R2.6

-m must report sizes in 1048576-byte (1M) blocks. Each entry's st_blocks value is converted from 512-byte blocks to 1M blocks, rounding up.

<!-- req: R2.7 -->
### R2.7

-c must print a grand total line after all arguments are processed. The grand total line has the format "SIZE\ttotal\n" where SIZE is the sum of all argument totals.

<!-- req: R2.8 -->
### R2.8

--apparent-size must report file sizes using st_size (the apparent file size in bytes) instead of st_blocks (the physical block allocation). The apparent size is then converted to the selected block unit (1K by default, or as overridden by -k, -m, or -h). Obtains st_size from the os.FileInfo.Size() method.

<!-- req: R3 -->
## R3 - Hard-link deduplication

<!-- req: R3.1 -->
### R3.1

Must track files by their device number (st_dev) and inode number (st_ino) across the entire du invocation. A file that has already been counted (same st_dev and st_ino) must not be counted again. This prevents double-counting hard-linked files, matching GNU du behavior (du.c:554 inode tracking via hash table).

<!-- req: R3.2 -->
### R3.2

Must obtain dev and ino via pkg/sys.Stat or pkg/sys.Lstat (see R1.2 for sys.FileInfo). Use sys.FileInfo.Dev uint64 (device ID of the containing filesystem, st_dev) and sys.FileInfo.Ino uint64 (inode number, st_ino) as the deduplication key. The map is keyed by a struct{ Dev, Ino uint64 } pair.

<!-- req: R3.3 -->
### R3.3

Hard-link deduplication applies per du invocation, not per argument. A hard-linked file counted under one argument must not be counted again under a subsequent argument.

<!-- req: R4 -->
## R4 - Exit codes

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all arguments are traversed and reported successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any error occurs during traversal (cannot stat a file, cannot read a directory, permission denied). Must print a diagnostic to stderr for each error and continue processing remaining entries and arguments before exiting.

<!-- req: R5 -->
## R5 - Signal handling

<!-- req: R5.1 -->
### R5.1

Must install a SIGPIPE handler at startup by calling pkg/sys.InstallSIGPIPEHandler() so that piping du output to head or other truncating consumers does not produce a broken-pipe error message. InstallSIGPIPEHandler uses signal.Notify(c, syscall.SIGPIPE) with a buffered channel; a goroutine calls os.Exit(0) on receipt. Must not use signal.Ignore.

<!-- field: non_goals -->
## Non-goals

- --si (1000-based units) is out of scope; we support only binary (1024-based) human-readable output.
- --exclude and --exclude-from pattern-based exclusion filters are out of scope.
- -D / --dereference-args (dereference only command-line symlink arguments) is out of scope.
- -L / --dereference (dereference all symlinks during traversal) is out of scope.
- -l / --count-links (count hard-linked files multiple times) is out of scope.
- --time (show modification time alongside size) is out of scope.
- --inodes (count inodes instead of block usage) is out of scope.
- -b / --bytes (equivalent to --apparent-size --block-size=1) is out of scope as a shorthand; --apparent-size with default 1K blocks is sufficient.
- --block-size=SIZE with arbitrary unit suffixes is out of scope; only -k and -m are supported.
- -0 / --null (NUL-terminated output) is out of scope.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Default mode comparison -- gdu and go run ./cmd/du on a test directory fixture produce identical output. Differential tests must use -k to normalize block size and run both binaries on the same directory on the same filesystem.

<!-- field: traces -->
#### Traces

- [R2.5](#r25)
- [R2.8](#r28)

<!-- ac: AC2 -->
### AC2

Summary mode -- gdu -s and go run ./cmd/du -s produce identical single-line output per argument on the same fixture.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R2.4](#r24)

<!-- ac: AC3 -->
### AC3

Human-readable sizes -- gdu -h and go run ./cmd/du -h produce identical size strings on a fixture with directories of known cumulative sizes.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.8](#r28)

<!-- ac: AC4 -->
### AC4

Hard-link deduplication -- a fixture containing one file hard-linked twice in different subdirectories produces the same total with gdu and the Go binary. The total must count the file's blocks only once.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)

<!-- ac: AC5 -->
### AC5

Apparent size -- gdu --apparent-size and go run ./cmd/du --apparent-size produce identical output on a fixture containing a sparse file (where apparent size differs from block allocation).

<!-- field: traces -->
#### Traces

- [R2.8](#r28)

<!-- ac: AC6 -->
### AC6

Depth limiting -- gdu -d 1 and go run ./cmd/du -d 1 produce identical output, showing only the top-level entries and the argument total.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)

<!-- ac: AC7 -->
### AC7

Grand total -- gdu -c dir1 dir2 and go run ./cmd/du -c dir1 dir2 produce identical output including the "total" line.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.7](#r27)

<!-- ac: AC8 -->
### AC8

Exit codes -- the Go binary exits 1 when given a non-existent directory argument and prints a diagnostic to stderr, matching gdu behavior.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.4](#r14)
- [R2.5](#r25)
- [R4.1](#r41)
- [R4.2](#r42)
- [R5.1](#r51)

<!-- ac: AC9 -->
### AC9

cmd/du compiles with no warnings under golangci-lint.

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
- [R2.6](#r26)
- [R2.7](#r27)
- [R2.8](#r28)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R5.1](#r51)
