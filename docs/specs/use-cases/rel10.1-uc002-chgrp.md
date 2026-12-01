---
id: rel10.1-uc002-chgrp
title: "Change group ownership via chgrp"
test_suite: test-rel10.1
---

<!-- field: summary -->
## Summary

The operator runs the Go chgrp binary to change file group ownership. The differential
testing harness runs both the Go binary and the Homebrew reference binary (gchgrp from
coreutils) with identical inputs and confirms behavior parity.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd090-chgrp.yaml) and invokes do-work to produce
a passing differential test for cmd/chgrp.

<!-- field: flow -->
## Flow

- F1: The operator exercises chgrp with group names and GIDs, recursive mode (-R), symlink handling (-h, -H, -L, -P), and output control (-v, -c).
- F2: The operator tests --reference mode, multiple files, and error cases.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/chgrp and gchgrp with the same inputs and compares exit codes and stderr.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/chgrp | group ownership change, recursive traversal, symlink handling (srd090-chgrp R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for group name/GID, recursive changes, symlink
handling, reference mode, and error cases, confirming full parity with gchgrp.

<!-- field: traces -->
#### Traces

- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [AC1](../software-requirements/srd090-chgrp.md#ac1)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [AC2](../software-requirements/srd090-chgrp.md#ac2)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [AC3](../software-requirements/srd090-chgrp.md#ac3)
- [srd090-chgrp](../software-requirements/srd090-chgrp.md) [AC4](../software-requirements/srd090-chgrp.md#ac4)

<!-- field: out_of_scope -->
## Out of scope

- --preserve-root is not implemented.
