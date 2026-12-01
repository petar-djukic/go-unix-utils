---
id: rel01.3-uc001-du
title: "Report recursive directory disk usage via du"
test_suite: test-rel01.3
---

<!-- field: summary -->
## Summary

The operator runs the Go du binary on a fixture directory to report disk usage. The
differential testing harness runs both the Go binary and the Homebrew reference binary
(gdu from coreutils) on the same directory on the same filesystem with the same arguments
and environment, and confirms that their outputs are identical byte-for-byte. Block counts
are deterministic when both binaries stat the same files on the same filesystem. All tests
use -k to pin output to 1024-byte blocks and eliminate platform block-size default variance.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd009-du.yaml) and shared component PRDs
(pkg/sys, pkg/format from rel00.0) and invokes do-work to produce a passing differential
test for cmd/du.

<!-- field: flow -->
## Flow

- F1: The operator runs the Go du binary on a fixture directory with known file sizes and directory structure. Example: ./bin/du -k testdata/du-fixture/
- F2: cmd/du traverses the directory tree using os.ReadDir, calling pkg/sys.Lstat on each entry for st_blocks (block counts) and st_dev/st_ino (hard-link deduplication). Depends on pkg/sys (rel00.0) for platform-correct stat fields.
- F3: cmd/du writes output in "SIZE\tPATH\n" format. With -h, sizes are formatted via pkg/format.HumanSize. Depends on pkg/format (rel00.0) for human-readable formatting.
- F4: The differential testing harness (pkg/testutils) executes both ./bin/du and gdu on the same fixture on the same filesystem. Both binaries stat the same files, so block counts are deterministic. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/du | recursive traversal, block accumulation, hard-link dedup, flag modes (srd009-du R1, R2, R3, R4, R5) |
| T2 | pkg/sys | Stat/Lstat for st_blocks, st_dev, st_ino, InstallSIGPIPEHandler |
| T3 | pkg/format | HumanSize for -h output |
| T4 | pkg/testutils | RunDiffTests, binary execution and comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for all flag combinations: default -k, -sk, -ak, -h,
-ck, -d 1, --apparent-size, and missing path. This validates the full cmd/du
implementation against gdu in a single test run.

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [AC1](../software-requirements/srd009-du.md#ac1)
- [srd009-du](../software-requirements/srd009-du.md) [AC2](../software-requirements/srd009-du.md#ac2)
- [srd009-du](../software-requirements/srd009-du.md) [AC3](../software-requirements/srd009-du.md#ac3)
- [srd009-du](../software-requirements/srd009-du.md) [AC5](../software-requirements/srd009-du.md#ac5)
- [srd009-du](../software-requirements/srd009-du.md) [AC7](../software-requirements/srd009-du.md#ac7)
- [srd009-du](../software-requirements/srd009-du.md) [AC9](../software-requirements/srd009-du.md#ac9)

<!-- sc: S2 -->
### S2

Hard-link deduplication works: a fixture with two directory entries pointing to the
same inode produces a total that counts the file's blocks only once, matching gdu.
This validates the cross-component integration between cmd/du and pkg/sys (st_dev,
st_ino from Stat).

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [AC4](../software-requirements/srd009-du.md#ac4)

<!-- sc: S3 -->
### S3

-h mode produces human-readable size strings matching gdu -h, confirming the
integration between cmd/du and pkg/format.HumanSize.

<!-- field: traces -->
#### Traces

- [srd009-du](../software-requirements/srd009-du.md) [AC3](../software-requirements/srd009-du.md#ac3)

<!-- field: out_of_scope -->
## Out of scope

- Cross-filesystem behavior (files on different mount points) is not tested in the differential harness; both binaries see the same single filesystem.
- SIGPIPE handling is specified in srd009-du R5.1 but is not directly testable in the differential harness.
- Sparse file creation depends on the filesystem; --apparent-size tests use a regular file with known size rather than a true sparse file.
