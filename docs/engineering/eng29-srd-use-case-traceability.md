---
id: eng29-srd-use-case-traceability
title: SRD to use case traceability
---

<!-- field: introduction -->
## Introduction

Which SRD each use case exercises, why the use case needs it, and how far the use case covers it. This table moved here from SPECIFICATIONS when the corpus became Markdown, as the specifications schema has no field for it (GH-5693).

<!-- section: mapping -->
## Mapping

| Use case | SRD | Why required | Coverage |
| --- | --- | --- | --- |
| rel03.0-uc001-wc | srd005-wc | wc exercises multi-file output, column alignment, and locale handling. | Full — all srd005-wc requirement groups (R1-R6) are traced from the test suite. |
| rel01.1-uc001-cat | srd006-cat | cat exercises binary passthrough, non-printing display, and flag combinations. | Full — all srd006-cat requirement groups (R1-R5) are traced from the test suite. |
| rel01.2-uc001-sponge | srd007-sponge | sponge exercises file-state comparison in pkg/testutils and atomic write patterns. | Full — all srd007-sponge requirement groups (R1-R6) are traced from the test suite. |
| rel01.3-uc001-du | srd009-du | du exercises hard-link deduplication and recursive block accumulation. | Full — all srd009-du requirement groups (R1-R5) are traced from the test suite. |
| rel04.0-uc001-ls | srd008-ls | ls core exercises pkg/sys and pkg/format for the first time in the pipeline. | Full — all srd008-ls core requirement groups (R1-R4) are traced from the test suite. |
| rel04.0-uc002-ls-extended | srd008-ls | ls extended exercises sort modes, metadata display, classification, and recursive listing from the combined srd008-ls. | Full — all srd008-ls extended requirement items are traced from the test suite. |
| rel15.0-uc001-ts | srd004-ts | ts exercises timestamp prepending with multiple time modes and strftime formatting. | Full — all srd004-ts requirement groups (R1-R8) are traced from the test suite. |
| rel02.0-uc001-true | srd013-true | true is the simplest possible utility, validating the build pipeline for trivial binaries. | Full — all srd013-true requirement groups (R1-R4) are traced from the test suite. |
| rel02.0-uc002-false | srd014-false | false validates non-zero exit code handling in the differential testing harness. | Full — all srd014-false requirement groups (R1-R4) are traced from the test suite. |
| rel02.0-uc003-yes | srd012-yes | yes exercises infinite output, SIGPIPE handling, and buffered I/O patterns. | Full — all srd012-yes requirement groups (R1-R4) are traced from the test suite. |
| rel02.0-uc004-basename | srd015-basename | basename exercises path string manipulation and multi-argument flag processing. | Full — all srd015-basename requirement groups (R1-R4) are traced from the test suite. |
| rel02.0-uc005-dirname | srd016-dirname | dirname exercises path component extraction and trailing-slash edge cases. | Full — all srd016-dirname requirement groups (R1-R4) are traced from the test suite. |
| rel02.1-uc001-tee | srd017-tee | tee exercises simultaneous multi-destination I/O and append semantics. | Full — all srd017-tee requirement groups (R1-R4) are traced from the test suite. |
| rel02.2-uc001-head | srd018-head | head exercises line and byte counting, negative counts, and multi-file header formatting. | Full — all srd018-head requirement groups (R1-R4) are traced from the test suite. |
| rel06.0-uc001-mkdir | srd034-mkdir | mkdir exercises directory creation, parent chain creation, and permission mode setting. | Full — all srd034-mkdir requirement groups (R1-R4) are traced from the test suite. |
| rel06.0-uc002-rmdir | srd035-rmdir | rmdir exercises empty directory removal, ancestor chain removal, and error suppression. | Full — all srd035-rmdir requirement groups (R1-R4) are traced from the test suite. |
| rel06.0-uc003-mktemp | srd036-mktemp | mktemp exercises temp file creation with unique names and configurable templates. | Full — all srd036-mktemp requirement groups (R1-R4) are traced from the test suite. |
| rel06.0-uc004-ln | srd037-ln | ln exercises hard and symbolic link creation with force and safety flags. | Full — all srd037-ln requirement groups (R1-R4) are traced from the test suite. |
| rel06.0-uc005-unlink | srd038-unlink | unlink exercises the simplest file removal via the unlink(2) syscall. | Full — all srd038-unlink requirement groups (R1-R3) are traced from the test suite. |
| rel06.1-uc001-env | srd039-env | env exercises process spawning with modified environment variables. | Full — all srd039-env requirement groups (R1-R4) are traced from the test suite. |
| rel06.1-uc002-printenv | srd040-printenv | printenv exercises environment variable lookup and NUL-delimited output. | Full — all srd040-printenv requirement groups (R1-R3) are traced from the test suite. |
| rel06.1-uc003-id | srd041-id | id exercises user/group ID lookup with multiple output format flags. | Full — all srd041-id requirement groups (R1-R4) are traced from the test suite. |
| rel06.1-uc004-whoami | srd042-whoami | whoami exercises effective user lookup as the simplest identity utility. | Full — all srd042-whoami requirement groups (R1-R3) are traced from the test suite. |
| rel06.1-uc005-groups | srd043-groups | groups exercises group membership lookup for current and named users. | Full — all srd043-groups requirement groups (R1-R3) are traced from the test suite. |

<!-- field: references -->
## References

- docs/SPECIFICATIONS.yaml -- The index of SRDs, use cases, and test suites this table traces
