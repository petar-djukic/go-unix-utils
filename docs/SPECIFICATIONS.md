---
id: go-unix-utils-specifications
title: "go-unix-utils Specification Summary"
---

<!-- field: overview -->
## Overview

We tie together the SRDs, use cases, test suites, and roadmap for go-unix-utils
into a single navigable index, summarizing each artifact and showing the
relationships between them. Regenerate this file when any specification artifact
changes.

```mermaid
graph TD
  V["VISION.yaml<br/>Goals, risks, boundaries"]
  A["ARCHITECTURE.yaml<br/>Components, design decisions"]
  P1["srd001-testutils"] & P2["srd002-sys"] & P3["srd003-format"]
  P4["srd004-ts"] & P5["srd005-wc"] & P6["srd006-cat"] & P7["srd007-sponge"]
  P8["srd008-ls"] & P9["srd009-du"]
  P12["srd012-yes"] & P13["srd013-true"] & P14["srd014-false"]
  P15["srd015-basename"] & P16["srd016-dirname"]
  P17["srd017-tee"] & P18["srd018-head"]
  P34["srd034-mkdir"] & P35["srd035-rmdir"] & P36["srd036-mktemp"]
  P37["srd037-ln"] & P38["srd038-unlink"]
  P39["srd039-env"] & P40["srd040-printenv"] & P41["srd041-id"]
  P42["srd042-whoami"] & P43["srd043-groups"]
  UC1["rel03.0-uc001-wc"] & UC2["rel01.1-uc001-cat"] & UC3["rel01.2-uc001-sponge"]
  UC4["rel01.3-uc001-du"] & UC5["rel04.0-uc001-ls"] & UC6["rel04.0-uc002-ls-extended"]
  UC7["rel15.0-uc001-ts"]
  UC8["rel02.0-uc001-true"] & UC9["rel02.0-uc002-false"] & UC10["rel02.0-uc003-yes"]
  UC11["rel02.0-uc004-basename"] & UC12["rel02.0-uc005-dirname"]
  UC13["rel02.1-uc001-tee"] & UC14["rel02.2-uc001-head"]
  UC15["rel06.0-uc001-mkdir"] & UC16["rel06.0-uc002-rmdir"] & UC17["rel06.0-uc003-mktemp"]
  UC18["rel06.0-uc004-ln"] & UC19["rel06.0-uc005-unlink"]
  UC20["rel06.1-uc001-env"] & UC21["rel06.1-uc002-printenv"] & UC22["rel06.1-uc003-id"]
  UC23["rel06.1-uc004-whoami"] & UC24["rel06.1-uc005-groups"]
  TS1["test-rel-03.0"] & TS2["test-rel-01.1"] & TS3["test-rel-01.2"]
  TS4["test-rel-01.3"] & TS5["test-rel-04.0"] & TS6["test-rel-04.0-ext"] & TS7["test-rel-15.0"]
  TS8["test-rel-02.0"] & TS9["test-rel-02.1"] & TS10["test-rel-02.2"]
  TS11["test-rel-06.0"] & TS12["test-rel-06.1"]
  V --> A
  A --> P1 & P2 & P3 & P4 & P5 & P6 & P7 & P8 & P9
  A --> P12 & P13 & P14 & P15 & P16 & P17 & P18
  A --> P34 & P35 & P36 & P37 & P38
  A --> P39 & P40 & P41 & P42 & P43
  P1 --> UC1
  P2 --> UC5
  P3 --> UC5
  P4 --> UC7
  P5 --> UC1
  P6 --> UC2
  P7 --> UC3
  P8 --> UC5
  P9 --> UC4
  P8 --> UC6
  P12 --> UC10
  P13 --> UC8
  P14 --> UC9
  P15 --> UC11
  P16 --> UC12
  P17 --> UC13
  P18 --> UC14
  UC1 --> TS1
  UC2 --> TS2
  UC3 --> TS3
  UC4 --> TS4
  UC5 --> TS5
  UC6 --> TS6
  UC7 --> TS7
  UC8 --> TS8
  UC9 --> TS8
  UC10 --> TS8
  UC11 --> TS8
  UC12 --> TS8
  UC13 --> TS9
  UC14 --> TS10
  P34 --> UC15
  P35 --> UC16
  P36 --> UC17
  P37 --> UC18
  P38 --> UC19
  UC15 --> TS11
  UC16 --> TS11
  UC17 --> TS11
  UC18 --> TS11
  UC19 --> TS11
```

<!-- field: roadmap_summary | form: "typed table" -->
## Roadmap summary

| version | name | use_cases_done | use_cases_total | status |
| --- | --- | --- | --- | --- |
| rel00.0 | Batch 0 — foundational infrastructure | 4 | 4 | spec_complete |
| rel01.1 | Batch 1.1 — cat specification and differential test | 1 | 1 | spec_complete |
| rel01.2 | Batch 1.2 — sponge specification and differential test | 1 | 1 | spec_complete |
| rel01.3 | Batch 1.3 — du specification and differential test | 1 | 1 | spec_complete |
| rel02.0 | Batch 2 — trivial utilities (true, false, yes, basename, dirname) | 5 | 5 | pending |
| rel02.1 | Batch 2.1 — tee specification and differential test | 1 | 1 | pending |
| rel02.2 | Batch 2.2 — head specification and differential test | 1 | 1 | pending |
| rel03.0 | Batch 3 — wc specification and differential test | 1 | 1 | spec_complete |
| rel04.0 | Batch 4 — ls specification and differential test | 2 | 2 | spec_complete |
| rel05.5 | Batch 5.5 — (ts moved to rel15.0) | 0 | 0 | spec_complete |
| rel06.0 | Batch 6.0 — file/directory creation and removal (mkdir, rmdir, mktemp, ln, unlink) | 0 | 5 | spec_complete |
| rel06.1 | Batch 6.1 — environment and identity (env, printenv, id, whoami, groups) | 0 | 5 | spec_complete |

<!-- field: foundation_document_index -->
## Foundation document index

| path | id |
| --- | --- |
| docs/VISION.md | [go-unix-utils-vision](VISION.md) |
| docs/ARCHITECTURE.md | [go-unix-utils-architecture](ARCHITECTURE.md) |
| docs/constitutions/design.md | [design](constitutions/design.md) |
| docs/road-map.yaml | go-unix-utils-roadmap |

<!-- field: srd_index -->
## SRD index

| id | title | summary | path |
| --- | --- | --- | --- |
| [srd001-testutils](specs/software-requirements/srd001-testutils.md) | pkg/testutils: Differential Testing Harness | Shared harness for executing Go and reference binaries side by side and comparing outputs. | docs/specs/software-requirements/srd001-testutils.md |
| [srd002-sys](specs/software-requirements/srd002-sys.md) | pkg/sys: Syscall Abstractions | Portable terminal-width, extended file metadata, and signal handling for Darwin and Linux. | docs/specs/software-requirements/srd002-sys.md |
| [srd003-format](specs/software-requirements/srd003-format.md) | pkg/format: Output Formatting | Column alignment, ANSI color, and human-readable size conversion shared across utilities. | docs/specs/software-requirements/srd003-format.md |
| [srd004-ts](specs/software-requirements/srd004-ts.md) | cmd/ts: Timestamp Stdin Lines | Prepend strftime timestamps to each stdin line with incremental, elapsed, monotonic, and relative modes. | docs/specs/software-requirements/srd004-ts.md |
| [srd005-wc](specs/software-requirements/srd005-wc.md) | cmd/wc: Count Lines, Words, and Bytes | Count lines, words, bytes, characters, and max line length from files or stdin. | docs/specs/software-requirements/srd005-wc.md |
| [srd006-cat](specs/software-requirements/srd006-cat.md) | cmd/cat: Concatenate and Display Files | Concatenate files to stdout with line numbering, blank squeezing, and non-printing display. | docs/specs/software-requirements/srd006-cat.md |
| [srd007-sponge](specs/software-requirements/srd007-sponge.md) | cmd/sponge: Soak Stdin and Write to File | Buffer all stdin before opening the output file, enabling safe in-place pipeline rewrites. | docs/specs/software-requirements/srd007-sponge.md |
| [srd008-ls](specs/software-requirements/srd008-ls.md) | cmd/ls: Core File Listing | List directory contents with all output formats, sorting, filtering, metadata display, color, classification, and recursive listing. | docs/specs/software-requirements/srd008-ls.md |
| [srd009-du](specs/software-requirements/srd009-du.md) | cmd/du: Recursive Directory Disk Usage | Report disk usage with recursive traversal, hard-link deduplication, and human-readable output. | docs/specs/software-requirements/srd009-du.md |
| [srd059-version](specs/software-requirements/srd059-version.md) | cmd/version: Version Identity Binary | A cmd/version binary that prints the repository's last known version tag, with ldflags injection and an exported version variable. | docs/specs/software-requirements/srd059-version.md |
| [srd012-yes](specs/software-requirements/srd012-yes.md) | cmd/yes: Repeatedly Output a String | Output a string repeatedly until killed, with buffered writes for throughput. | docs/specs/software-requirements/srd012-yes.md |
| [srd013-true](specs/software-requirements/srd013-true.md) | cmd/true: Exit Successfully | Exit with status 0, ignoring all arguments. | docs/specs/software-requirements/srd013-true.md |
| [srd014-false](specs/software-requirements/srd014-false.md) | cmd/false: Exit Unsuccessfully | Exit with status 1, ignoring all arguments. | docs/specs/software-requirements/srd014-false.md |
| [srd015-basename](specs/software-requirements/srd015-basename.md) | cmd/basename: Strip Directory and Suffix from Filenames | Strip directory prefix and optional suffix from file paths with multi-argument and NUL-delimited modes. | docs/specs/software-requirements/srd015-basename.md |
| [srd016-dirname](specs/software-requirements/srd016-dirname.md) | cmd/dirname: Strip Last Component from File Paths | Extract directory component from file paths with NUL-delimited output mode. | docs/specs/software-requirements/srd016-dirname.md |
| [srd017-tee](specs/software-requirements/srd017-tee.md) | cmd/tee: Read Stdin and Write to Stdout and Files | Copy stdin to stdout and one or more files with append mode and SIGINT suppression. | docs/specs/software-requirements/srd017-tee.md |
| [srd018-head](specs/software-requirements/srd018-head.md) | cmd/head: Print the First Lines or Bytes of Files | Print first N lines or bytes with negative counts, multi-file headers, and quiet/verbose modes. | docs/specs/software-requirements/srd018-head.md |
| [srd034-mkdir](specs/software-requirements/srd034-mkdir.md) | cmd/mkdir: Create Directories | Create directories with optional parent creation and permission mode setting. | docs/specs/software-requirements/srd034-mkdir.md |
| [srd035-rmdir](specs/software-requirements/srd035-rmdir.md) | cmd/rmdir: Remove Empty Directories | Remove empty directories with optional ancestor removal and error suppression. | docs/specs/software-requirements/srd035-rmdir.md |
| [srd036-mktemp](specs/software-requirements/srd036-mktemp.md) | cmd/mktemp: Create Temporary Files or Directories | Create temporary files or directories with unique names, configurable templates and locations. | docs/specs/software-requirements/srd036-mktemp.md |
| [srd037-ln](specs/software-requirements/srd037-ln.md) | cmd/ln: Create Links Between Files | Create hard or symbolic links with force, no-dereference, and verbose modes. | docs/specs/software-requirements/srd037-ln.md |
| [srd038-unlink](specs/software-requirements/srd038-unlink.md) | cmd/unlink: Remove a Single File | Call unlink(2) to remove exactly one file, rejecting directories and wrong argument counts. | docs/specs/software-requirements/srd038-unlink.md |
| [srd039-env](specs/software-requirements/srd039-env.md) | cmd/env: Run a Command in a Modified Environment | Print or modify environment variables and run commands with variable overrides. | docs/specs/software-requirements/srd039-env.md |
| [srd040-printenv](specs/software-requirements/srd040-printenv.md) | cmd/printenv: Print Environment Variables | Print all or selected environment variables with optional NUL-delimited output. | docs/specs/software-requirements/srd040-printenv.md |
| [srd041-id](specs/software-requirements/srd041-id.md) | cmd/id: Print User and Group Information | Print real and effective user and group IDs with selection and name-display flags. | docs/specs/software-requirements/srd041-id.md |
| [srd042-whoami](specs/software-requirements/srd042-whoami.md) | cmd/whoami: Print Effective User Name | Print the effective username and exit. | docs/specs/software-requirements/srd042-whoami.md |
| [srd043-groups](specs/software-requirements/srd043-groups.md) | cmd/groups: Print Group Memberships | Print group memberships for the current or named users. | docs/specs/software-requirements/srd043-groups.md |

<!-- field: config_format_index -->
## Config format index

<!-- field: semantic_model_index -->
## Semantic model index

<!-- field: use_case_index -->
## Use case index

| id | title | release | status | test_suite | path |
| --- | --- | --- | --- | --- | --- |
| [rel03.0-uc001-wc](specs/use-cases/rel03.0-uc001-wc.md) | Count lines, words, and bytes via wc | rel03.0 | spec_complete | [test-rel-03.0](specs/test-suites/test-rel-03.0.md) | docs/specs/use-cases/rel03.0-uc001-wc.md |
| [rel01.1-uc001-cat](specs/use-cases/rel01.1-uc001-cat.md) | Concatenate and display files via cat | rel01.1 | spec_complete | [test-rel-01.1](specs/test-suites/test-rel-01.1.md) | docs/specs/use-cases/rel01.1-uc001-cat.md |
| [rel01.2-uc001-sponge](specs/use-cases/rel01.2-uc001-sponge.md) | Soak stdin and write to file via sponge | rel01.2 | spec_complete | [test-rel-01.2](specs/test-suites/test-rel-01.2.md) | docs/specs/use-cases/rel01.2-uc001-sponge.md |
| [rel01.3-uc001-du](specs/use-cases/rel01.3-uc001-du.md) | Report recursive directory disk usage via du | rel01.3 | spec_complete | [test-rel-01.3](specs/test-suites/test-rel-01.3.md) | docs/specs/use-cases/rel01.3-uc001-du.md |
| [rel04.0-uc001-ls](specs/use-cases/rel04.0-uc001-ls.md) | List directory contents via ls (core flags) | rel04.0 | spec_complete | [test-rel-04.0](specs/test-suites/test-rel-04.0.md) | docs/specs/use-cases/rel04.0-uc001-ls.md |
| [rel04.0-uc002-ls-extended](specs/use-cases/rel04.0-uc002-ls-extended.md) | List directory contents via ls (extended flags) | rel04.0 | spec_complete | [test-rel-04.0-ext](specs/test-suites/test-rel-04.0-ext.md) | docs/specs/use-cases/rel04.0-uc002-ls-extended.md |
| [rel15.0-uc001-ts](specs/use-cases/rel15.0-uc001-ts.md) | Timestamp stdin lines via ts | rel15.0 | spec_complete | [test-rel-15.0](specs/test-suites/test-rel-15.0.md) | docs/specs/use-cases/rel15.0-uc001-ts.md |
| [rel02.0-uc001-true](specs/use-cases/rel02.0-uc001-true.md) | Exit successfully via true | rel02.0 | pending | [test-rel-02.0](specs/test-suites/test-rel-02.0.md) | docs/specs/use-cases/rel02.0-uc001-true.md |
| [rel02.0-uc002-false](specs/use-cases/rel02.0-uc002-false.md) | Exit unsuccessfully via false | rel02.0 | pending | [test-rel-02.0](specs/test-suites/test-rel-02.0.md) | docs/specs/use-cases/rel02.0-uc002-false.md |
| [rel02.0-uc003-yes](specs/use-cases/rel02.0-uc003-yes.md) | Repeatedly output a string via yes | rel02.0 | pending | [test-rel-02.0](specs/test-suites/test-rel-02.0.md) | docs/specs/use-cases/rel02.0-uc003-yes.md |
| [rel02.0-uc004-basename](specs/use-cases/rel02.0-uc004-basename.md) | Strip directory and suffix from filenames via basename | rel02.0 | pending | [test-rel-02.0](specs/test-suites/test-rel-02.0.md) | docs/specs/use-cases/rel02.0-uc004-basename.md |
| [rel02.0-uc005-dirname](specs/use-cases/rel02.0-uc005-dirname.md) | Strip last component from file paths via dirname | rel02.0 | pending | [test-rel-02.0](specs/test-suites/test-rel-02.0.md) | docs/specs/use-cases/rel02.0-uc005-dirname.md |
| [rel02.1-uc001-tee](specs/use-cases/rel02.1-uc001-tee.md) | Copy stdin to stdout and files via tee | rel02.1 | pending | [test-rel-02.1](specs/test-suites/test-rel-02.1.md) | docs/specs/use-cases/rel02.1-uc001-tee.md |
| [rel02.2-uc001-head](specs/use-cases/rel02.2-uc001-head.md) | Print the first lines or bytes of files via head | rel02.2 | pending | [test-rel-02.2](specs/test-suites/test-rel-02.2.md) | docs/specs/use-cases/rel02.2-uc001-head.md |
| [rel06.0-uc001-mkdir](specs/use-cases/rel06.0-uc001-mkdir.md) | Create directories via mkdir | rel06.0 | spec_complete | [test-rel-06.0](specs/test-suites/test-rel-06.0.md) | docs/specs/use-cases/rel06.0-uc001-mkdir.md |
| [rel06.0-uc002-rmdir](specs/use-cases/rel06.0-uc002-rmdir.md) | Remove empty directories via rmdir | rel06.0 | spec_complete | [test-rel-06.0](specs/test-suites/test-rel-06.0.md) | docs/specs/use-cases/rel06.0-uc002-rmdir.md |
| [rel06.0-uc003-mktemp](specs/use-cases/rel06.0-uc003-mktemp.md) | Create temporary files and directories via mktemp | rel06.0 | spec_complete | [test-rel-06.0](specs/test-suites/test-rel-06.0.md) | docs/specs/use-cases/rel06.0-uc003-mktemp.md |
| [rel06.0-uc004-ln](specs/use-cases/rel06.0-uc004-ln.md) | Create links between files via ln | rel06.0 | spec_complete | [test-rel-06.0](specs/test-suites/test-rel-06.0.md) | docs/specs/use-cases/rel06.0-uc004-ln.md |
| [rel06.0-uc005-unlink](specs/use-cases/rel06.0-uc005-unlink.md) | Remove a single file via unlink | rel06.0 | spec_complete | [test-rel-06.0](specs/test-suites/test-rel-06.0.md) | docs/specs/use-cases/rel06.0-uc005-unlink.md |
| [rel06.1-uc001-env](specs/use-cases/rel06.1-uc001-env.md) | Run a command in a modified environment via env | rel06.1 | spec_complete | [test-rel-06.1](specs/test-suites/test-rel-06.1.md) | docs/specs/use-cases/rel06.1-uc001-env.md |
| [rel06.1-uc002-printenv](specs/use-cases/rel06.1-uc002-printenv.md) | Print environment variables via printenv | rel06.1 | spec_complete | [test-rel-06.1](specs/test-suites/test-rel-06.1.md) | docs/specs/use-cases/rel06.1-uc002-printenv.md |
| [rel06.1-uc003-id](specs/use-cases/rel06.1-uc003-id.md) | Print user and group information via id | rel06.1 | spec_complete | [test-rel-06.1](specs/test-suites/test-rel-06.1.md) | docs/specs/use-cases/rel06.1-uc003-id.md |
| [rel06.1-uc004-whoami](specs/use-cases/rel06.1-uc004-whoami.md) | Print effective user name via whoami | rel06.1 | spec_complete | [test-rel-06.1](specs/test-suites/test-rel-06.1.md) | docs/specs/use-cases/rel06.1-uc004-whoami.md |
| [rel06.1-uc005-groups](specs/use-cases/rel06.1-uc005-groups.md) | Print group memberships via groups | rel06.1 | spec_complete | [test-rel-06.1](specs/test-suites/test-rel-06.1.md) | docs/specs/use-cases/rel06.1-uc005-groups.md |

<!-- field: test_suite_index | form: "typed table" -->
## Test suite index

| id | title | traces | test_case_count | path |
| --- | --- | --- | --- | --- |
| [test-rel-03.0](specs/test-suites/test-rel-03.0.md) | "Test Suite: rel03.0 — wc specification and differential test" | [[rel03.0-uc001-wc](specs/use-cases/rel03.0-uc001-wc.md)] | 13 | docs/specs/test-suites/test-rel-03.0.md |
| [test-rel-01.1](specs/test-suites/test-rel-01.1.md) | "Test Suite: rel01.1 — cat specification and differential test" | [[rel01.1-uc001-cat](specs/use-cases/rel01.1-uc001-cat.md)] | 16 | docs/specs/test-suites/test-rel-01.1.md |
| [test-rel-01.2](specs/test-suites/test-rel-01.2.md) | "Test Suite: rel01.2 — sponge specification and differential test" | [[rel01.2-uc001-sponge](specs/use-cases/rel01.2-uc001-sponge.md)] | 8 | docs/specs/test-suites/test-rel-01.2.md |
| [test-rel-01.3](specs/test-suites/test-rel-01.3.md) | "Test Suite: rel01.3 — du specification and differential test" | [[rel01.3-uc001-du](specs/use-cases/rel01.3-uc001-du.md)] | 11 | docs/specs/test-suites/test-rel-01.3.md |
| [test-rel-04.0](specs/test-suites/test-rel-04.0.md) | "Test Suite: rel04.0 — ls core flag listing" | [[rel04.0-uc001-ls](specs/use-cases/rel04.0-uc001-ls.md)] | 13 | docs/specs/test-suites/test-rel-04.0.md |
| [test-rel-04.0-ext](specs/test-suites/test-rel-04.0-ext.md) | "Test Suite: rel04.0 extended — ls extended flag listing" | [[rel04.0-uc002-ls-extended](specs/use-cases/rel04.0-uc002-ls-extended.md)] | 14 | docs/specs/test-suites/test-rel-04.0-ext.md |
| [test-rel-15.0](specs/test-suites/test-rel-15.0.md) | "Test Suite: rel15.0 — ts, stty, pr, ptx" | [[rel15.0-uc001-ts](specs/use-cases/rel15.0-uc001-ts.md), [rel15.0-uc002-stty](specs/use-cases/rel15.0-uc002-stty.md), [rel15.0-uc003-pr](specs/use-cases/rel15.0-uc003-pr.md), [rel15.0-uc004-ptx](specs/use-cases/rel15.0-uc004-ptx.md)] | 17 | docs/specs/test-suites/test-rel-15.0.md |
| [test-rel-02.0](specs/test-suites/test-rel-02.0.md) | "Test Suite: rel02.0 — trivial utilities (true, false, yes, basename, dirname)" | [[rel02.0-uc001-true](specs/use-cases/rel02.0-uc001-true.md), [rel02.0-uc002-false](specs/use-cases/rel02.0-uc002-false.md), [rel02.0-uc003-yes](specs/use-cases/rel02.0-uc003-yes.md), [rel02.0-uc004-basename](specs/use-cases/rel02.0-uc004-basename.md), [rel02.0-uc005-dirname](specs/use-cases/rel02.0-uc005-dirname.md)] | 25 | docs/specs/test-suites/test-rel-02.0.md |
| [test-rel-02.1](specs/test-suites/test-rel-02.1.md) | "Test Suite: rel02.1 — tee" | [[rel02.1-uc001-tee](specs/use-cases/rel02.1-uc001-tee.md)] | 9 | docs/specs/test-suites/test-rel-02.1.md |
| [test-rel-02.2](specs/test-suites/test-rel-02.2.md) | "Test Suite: rel02.2 — head" | [[rel02.2-uc001-head](specs/use-cases/rel02.2-uc001-head.md)] | 16 | docs/specs/test-suites/test-rel-02.2.md |
| [test-rel-06.0](specs/test-suites/test-rel-06.0.md) | "Test Suite: rel06.0 — file/directory creation and removal (mkdir, rmdir, mktemp, ln, unlink)" | [[rel06.0-uc001-mkdir](specs/use-cases/rel06.0-uc001-mkdir.md), [rel06.0-uc002-rmdir](specs/use-cases/rel06.0-uc002-rmdir.md), [rel06.0-uc003-mktemp](specs/use-cases/rel06.0-uc003-mktemp.md), [rel06.0-uc004-ln](specs/use-cases/rel06.0-uc004-ln.md), [rel06.0-uc005-unlink](specs/use-cases/rel06.0-uc005-unlink.md)] | 20 | docs/specs/test-suites/test-rel-06.0.md |
| [test-rel-06.1](specs/test-suites/test-rel-06.1.md) | "Test Suite: rel06.1 — environment and identity (env, printenv, id, whoami, groups)" | [[rel06.1-uc001-env](specs/use-cases/rel06.1-uc001-env.md), [rel06.1-uc002-printenv](specs/use-cases/rel06.1-uc002-printenv.md), [rel06.1-uc003-id](specs/use-cases/rel06.1-uc003-id.md), [rel06.1-uc004-whoami](specs/use-cases/rel06.1-uc004-whoami.md), [rel06.1-uc005-groups](specs/use-cases/rel06.1-uc005-groups.md)] | 18 | docs/specs/test-suites/test-rel-06.1.md |

<!-- field: srd_to_use_case_mapping -->
## SRD to use case mapping

| use_case | srd | why_required | coverage |
| --- | --- | --- | --- |
| [rel03.0-uc001-wc](specs/use-cases/rel03.0-uc001-wc.md) | [srd005-wc](specs/software-requirements/srd005-wc.md) | wc exercises multi-file output, column alignment, and locale handling. | Full — all srd005-wc requirement groups (R1-R6) are traced from the test suite. |
| [rel01.1-uc001-cat](specs/use-cases/rel01.1-uc001-cat.md) | [srd006-cat](specs/software-requirements/srd006-cat.md) | cat exercises binary passthrough, non-printing display, and flag combinations. | Full — all srd006-cat requirement groups (R1-R5) are traced from the test suite. |
| [rel01.2-uc001-sponge](specs/use-cases/rel01.2-uc001-sponge.md) | [srd007-sponge](specs/software-requirements/srd007-sponge.md) | sponge exercises file-state comparison in pkg/testutils and atomic write patterns. | Full — all srd007-sponge requirement groups (R1-R6) are traced from the test suite. |
| [rel01.3-uc001-du](specs/use-cases/rel01.3-uc001-du.md) | [srd009-du](specs/software-requirements/srd009-du.md) | du exercises hard-link deduplication and recursive block accumulation. | Full — all srd009-du requirement groups (R1-R5) are traced from the test suite. |
| [rel04.0-uc001-ls](specs/use-cases/rel04.0-uc001-ls.md) | [srd008-ls](specs/software-requirements/srd008-ls.md) | ls core exercises pkg/sys and pkg/format for the first time in the pipeline. | Full — all srd008-ls core requirement groups (R1-R4) are traced from the test suite. |
| [rel04.0-uc002-ls-extended](specs/use-cases/rel04.0-uc002-ls-extended.md) | [srd008-ls](specs/software-requirements/srd008-ls.md) | ls extended exercises sort modes, metadata display, classification, and recursive listing from the combined srd008-ls. | Full — all srd008-ls extended requirement items are traced from the test suite. |
| [rel15.0-uc001-ts](specs/use-cases/rel15.0-uc001-ts.md) | [srd004-ts](specs/software-requirements/srd004-ts.md) | ts exercises timestamp prepending with multiple time modes and strftime formatting. | Full — all srd004-ts requirement groups (R1-R8) are traced from the test suite. |
| [rel02.0-uc001-true](specs/use-cases/rel02.0-uc001-true.md) | [srd013-true](specs/software-requirements/srd013-true.md) | true is the simplest possible utility, validating the build pipeline for trivial binaries. | Full — all srd013-true requirement groups (R1-R4) are traced from the test suite. |
| [rel02.0-uc002-false](specs/use-cases/rel02.0-uc002-false.md) | [srd014-false](specs/software-requirements/srd014-false.md) | false validates non-zero exit code handling in the differential testing harness. | Full — all srd014-false requirement groups (R1-R4) are traced from the test suite. |
| [rel02.0-uc003-yes](specs/use-cases/rel02.0-uc003-yes.md) | [srd012-yes](specs/software-requirements/srd012-yes.md) | yes exercises infinite output, SIGPIPE handling, and buffered I/O patterns. | Full — all srd012-yes requirement groups (R1-R4) are traced from the test suite. |
| [rel02.0-uc004-basename](specs/use-cases/rel02.0-uc004-basename.md) | [srd015-basename](specs/software-requirements/srd015-basename.md) | basename exercises path string manipulation and multi-argument flag processing. | Full — all srd015-basename requirement groups (R1-R4) are traced from the test suite. |
| [rel02.0-uc005-dirname](specs/use-cases/rel02.0-uc005-dirname.md) | [srd016-dirname](specs/software-requirements/srd016-dirname.md) | dirname exercises path component extraction and trailing-slash edge cases. | Full — all srd016-dirname requirement groups (R1-R4) are traced from the test suite. |
| [rel02.1-uc001-tee](specs/use-cases/rel02.1-uc001-tee.md) | [srd017-tee](specs/software-requirements/srd017-tee.md) | tee exercises simultaneous multi-destination I/O and append semantics. | Full — all srd017-tee requirement groups (R1-R4) are traced from the test suite. |
| [rel02.2-uc001-head](specs/use-cases/rel02.2-uc001-head.md) | [srd018-head](specs/software-requirements/srd018-head.md) | head exercises line and byte counting, negative counts, and multi-file header formatting. | Full — all srd018-head requirement groups (R1-R4) are traced from the test suite. |
| [rel06.0-uc001-mkdir](specs/use-cases/rel06.0-uc001-mkdir.md) | [srd034-mkdir](specs/software-requirements/srd034-mkdir.md) | mkdir exercises directory creation, parent chain creation, and permission mode setting. | Full — all srd034-mkdir requirement groups (R1-R4) are traced from the test suite. |
| [rel06.0-uc002-rmdir](specs/use-cases/rel06.0-uc002-rmdir.md) | [srd035-rmdir](specs/software-requirements/srd035-rmdir.md) | rmdir exercises empty directory removal, ancestor chain removal, and error suppression. | Full — all srd035-rmdir requirement groups (R1-R4) are traced from the test suite. |
| [rel06.0-uc003-mktemp](specs/use-cases/rel06.0-uc003-mktemp.md) | [srd036-mktemp](specs/software-requirements/srd036-mktemp.md) | mktemp exercises temp file creation with unique names and configurable templates. | Full — all srd036-mktemp requirement groups (R1-R4) are traced from the test suite. |
| [rel06.0-uc004-ln](specs/use-cases/rel06.0-uc004-ln.md) | [srd037-ln](specs/software-requirements/srd037-ln.md) | ln exercises hard and symbolic link creation with force and safety flags. | Full — all srd037-ln requirement groups (R1-R4) are traced from the test suite. |
| [rel06.0-uc005-unlink](specs/use-cases/rel06.0-uc005-unlink.md) | [srd038-unlink](specs/software-requirements/srd038-unlink.md) | unlink exercises the simplest file removal via the unlink(2) syscall. | Full — all srd038-unlink requirement groups (R1-R3) are traced from the test suite. |
| [rel06.1-uc001-env](specs/use-cases/rel06.1-uc001-env.md) | [srd039-env](specs/software-requirements/srd039-env.md) | env exercises process spawning with modified environment variables. | Full — all srd039-env requirement groups (R1-R4) are traced from the test suite. |
| [rel06.1-uc002-printenv](specs/use-cases/rel06.1-uc002-printenv.md) | [srd040-printenv](specs/software-requirements/srd040-printenv.md) | printenv exercises environment variable lookup and NUL-delimited output. | Full — all srd040-printenv requirement groups (R1-R3) are traced from the test suite. |
| [rel06.1-uc003-id](specs/use-cases/rel06.1-uc003-id.md) | [srd041-id](specs/software-requirements/srd041-id.md) | id exercises user/group ID lookup with multiple output format flags. | Full — all srd041-id requirement groups (R1-R4) are traced from the test suite. |
| [rel06.1-uc004-whoami](specs/use-cases/rel06.1-uc004-whoami.md) | [srd042-whoami](specs/software-requirements/srd042-whoami.md) | whoami exercises effective user lookup as the simplest identity utility. | Full — all srd042-whoami requirement groups (R1-R3) are traced from the test suite. |
| [rel06.1-uc005-groups](specs/use-cases/rel06.1-uc005-groups.md) | [srd043-groups](specs/software-requirements/srd043-groups.md) | groups exercises group membership lookup for current and named users. | Full — all srd043-groups requirement groups (R1-R3) are traced from the test suite. |

<!-- field: coverage_gaps -->
## Coverage gaps

Shared library SRDs (srd001-testutils, srd002-sys, srd003-format) have dedicated use cases
and test suites in rel00.0 (foundational infrastructure). They are also exercised indirectly
through the utility use cases that depend on them.

srd011-magefiles documents scaffold-provided build lifecycle targets and is covered
indirectly by rel00.0 use cases. srd059-version specifies the cmd/version binary
extracted from the original srd011.

ts (srd004-ts) is in rel15.0 with full specification coverage.
