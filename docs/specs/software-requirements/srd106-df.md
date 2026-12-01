---
id: srd106-df
title: "cmd/df: Report Filesystem Disk Space Usage"
---

<!-- field: problem -->
## Problem

df reports filesystem disk space usage, but macOS BSD df and GNU df differ in default
block size (512-byte vs 1024-byte blocks), column headers, output alignment, and flag
availability (--output absent in BSD df, -T absent in BSD df). Scripts that parse df
output break when moving between platforms. The Go implementation must match the Homebrew
GNU reference binary (gdf, installed by coreutils) byte-for-byte on all in-scope flag
combinations, verified by differential testing via pkg/testutils.

df requires pkg/sys for filesystem metadata (statvfs for block counts, device resolution)
and for SIGPIPE handling. These shared components are specified in srd002-sys.

<!-- field: goals -->
## Goals

- G1: Report filesystem disk space usage for mounted filesystems, showing total, used, available, use percentage, and mount point.
- G2: Support human-readable output (-h for binary, -H for SI units).
- G3: Support filesystem type display (-T) and type-based filtering (-t, -x).
- G4: Support inode reporting (-i) and customizable column selection (--output).

<!-- req: R1 -->
## R1 - Default output formatting

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must list all mounted filesystems excluding
pseudo-filesystems (those with 0 total blocks), displaying one line per filesystem.
Default columns are: Filesystem, 1K-blocks, Used, Available, Use%, Mounted on.
Sizes are reported in 1024-byte block units.

<!-- req: R1.2 -->
### R1.2

Must print a header line as the first line of output. Column headers must match
GNU df exactly: "Filesystem", "1K-blocks", "Used", "Available", "Use%",
"Mounted on". Numeric columns (1K-blocks, Used, Available, Use%) are right-aligned.
Filesystem and Mounted on are left-aligned.

<!-- req: R1.3 -->
### R1.3

Use% is calculated as ceiling((total - available) * 100 / total) when total > 0.
When total is 0, Use% is displayed as a dash "-". The percentage is followed by
"%" with no space. Values are right-aligned in a column wide enough for "100%".

<!-- req: R1.4 -->
### R1.4

When one or more FILE arguments are given, must report the filesystem containing
each FILE rather than all filesystems. If a FILE does not exist, must print a
diagnostic to stderr and continue processing remaining arguments.

<!-- req: R1.5 -->
### R1.5

Column widths must be computed as per-column maxima of entry lengths across all
rows including the header, matching GNU df alignment. Fields are separated by
at least one space.

<!-- req: R2 -->
## R2 - Human-readable and SI output

<!-- req: R2.1 -->
### R2.1

-h or --human-readable must display sizes using binary units (1024-based: K, M, G,
T, P, E) via pkg/format.HumanSize(bytes int64, opts HumanSizeOpts) string with
opts.Binary = true. The column header changes from "1K-blocks" to "Size". -h
applies to the Size, Used, and Available columns.

<!-- req: R2.2 -->
### R2.2

-H or --si must display sizes using SI units (1000-based: kB, MB, GB, TB, PB, EB)
via pkg/format.HumanSize(bytes int64, opts HumanSizeOpts) string with opts.Binary =
false. The column header changes from "1K-blocks" to "Size". -H applies to the
Size, Used, and Available columns.

<!-- req: R2.3 -->
### R2.3

-h and -H are mutually exclusive. The last one on the command line takes precedence.

<!-- req: R3 -->
## R3 - Filesystem type, inode display, and column selection

<!-- req: R3.1 -->
### R3.1

-T or --print-type must insert a "Type" column after the Filesystem column,
showing the filesystem type (e.g., apfs, ext4, tmpfs) for each entry.

<!-- req: R3.2 -->
### R3.2

-i or --inodes must display inode information instead of block usage. Columns
become: Filesystem, Inodes, IUsed, IFree, IUse%, Mounted on. IUse% is calculated
the same way as Use% but using inode counts instead of block counts.

<!-- req: R3.3 -->
### R3.3

-a or --all must include pseudo-filesystems (those with 0 total blocks) in the
output. Without -a, filesystems with 0 total blocks are excluded.

<!-- req: R3.4 -->
### R3.4

-l or --local must restrict output to local filesystems only, excluding network
filesystems (NFS, SMB, CIFS, etc.).

<!-- req: R3.5 -->
### R3.5

-t TYPE or --type=TYPE must include only filesystems of the specified type.
Multiple -t flags may be given to include multiple types. When -t is given,
only filesystems matching at least one specified type are shown.

<!-- req: R3.6 -->
### R3.6

-x TYPE or --exclude-type=TYPE must exclude filesystems of the specified type.
Multiple -x flags may be given. When both -t and -x are given, -t inclusion
is applied first, then -x exclusion.

<!-- req: R3.7 -->
### R3.7

--output or --output=FIELD_LIST must select which columns to display. When
--output is given without a field list, all available fields are shown. When
a comma-separated field list is given, only those fields appear in the specified
order. Available fields: source, fstype, itotal, iused, iavail, ipcent, size,
used, avail, pcent, file, target. --output is incompatible with -i, -T, and -h;
if combined, must print an error and exit 1.

<!-- req: R4 -->
## R4 - Exit codes and signal handling

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all filesystems are reported successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any error occurs (inaccessible FILE argument, invalid option). Must print a diagnostic to stderr for each error.

<!-- req: R4.3 -->
### R4.3

Must install a SIGPIPE handler at startup by calling pkg/sys.InstallSIGPIPEHandler() so that piping df output to head or other truncating consumers does not produce a broken-pipe error message.

<!-- field: non_goals -->
## Non-goals

- --sync (invoke sync before getting usage info) is out of scope.
- --no-sync is accepted but has no effect (it is the default).
- --total (produce a grand total line) is out of scope.
- -P (POSIX output format) is out of scope; default output matches GNU df.
- --block-size=SIZE with arbitrary unit suffixes is out of scope; only -h, -H, and default 1K blocks are supported.
- -k is accepted but has no visible effect (1K is the default).
- Reporting on individual block devices or disk partitions beyond what the OS mounts is out of scope.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Default mode comparison -- gdf and go run ./cmd/df produce identical output for mounted filesystems when run on the same machine. Differential tests must compare column headers, alignment, and Use% values.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.5](#r15)

<!-- ac: AC2 -->
### AC2

Human-readable sizes -- gdf -h and go run ./cmd/df -h produce identical size strings for all columns.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.3](#r23)

<!-- ac: AC3 -->
### AC3

SI units -- gdf -H and go run ./cmd/df -H produce identical size strings for all columns.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R2.3](#r23)

<!-- ac: AC4 -->
### AC4

Filesystem type display -- gdf -T and go run ./cmd/df -T produce identical output including the Type column.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)

<!-- ac: AC5 -->
### AC5

Inode display -- gdf -i and go run ./cmd/df -i produce identical inode columns and IUse% values.

<!-- field: traces -->
#### Traces

- [R3.2](#r32)

<!-- ac: AC6 -->
### AC6

Type filtering -- gdf -t apfs and go run ./cmd/df -t apfs produce identical filtered output. gdf -x devfs and the Go binary with -x devfs exclude the same filesystems.

<!-- field: traces -->
#### Traces

- [R3.5](#r35)
- [R3.6](#r36)

<!-- ac: AC7 -->
### AC7

Output column selection -- gdf --output=source,size,used,avail,pcent,target and the Go binary produce identical column-selected output.

<!-- field: traces -->
#### Traces

- [R3.7](#r37)

<!-- ac: AC8 -->
### AC8

FILE argument -- gdf / and go run ./cmd/df / produce identical output for the root filesystem.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- ac: AC9 -->
### AC9

Exit codes -- the Go binary exits 1 when given a non-existent file argument and prints a diagnostic to stderr, matching gdf behavior.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC10 -->
### AC10

cmd/df compiles with no warnings under golangci-lint.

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
- [R3.5](#r35)
- [R3.6](#r36)
- [R3.7](#r37)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/format
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
