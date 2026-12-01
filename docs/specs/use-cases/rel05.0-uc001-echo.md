---
id: rel05.0-uc001-echo
title: "Print arguments to stdout via echo"
test_suite: test-rel05.0
---

<!-- field: summary -->
## Summary

The operator runs the Go echo binary with various argument and flag combinations. The
binary writes its arguments to stdout, optionally suppressing the trailing newline or
interpreting backslash escape sequences. The differential testing harness then runs both
the Go binary and the Homebrew reference binary (gecho from coreutils) with identical
inputs and confirms that their outputs are identical byte-for-byte.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd020-echo.yaml) and invokes do-work to produce
a passing differential test for cmd/echo.

<!-- field: flow -->
## Flow

- F1: The operator exercises echo in default, -n, -e, -E, and combined-flag modes. -e changes the processing model from literal passthrough to escape-sequence interpretation; \\c within -e terminates output immediately.
- F2: The operator tests arguments starting with "-" that are not recognized flags, confirming they are treated as literal text.
- F3: The differential testing harness (pkg/testutils) executes both ./bin/echo and gecho with the same args and environment. Requires F1 (binary must be built).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/echo | argument joining, newline suppression, escape sequence interpretation (srd020-echo R1, R2, R3) |
| T2 | pkg/testutils | RunDiffTests, binary execution and byte-for-byte comparison |
| T3 | pkg/sys | InstallSIGPIPEHandler for graceful SIGPIPE handling |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for no arguments, single/multiple arguments, -n,
-e with all escape sequences, -e with \\c, -E, combined -n -e, and arguments
starting with "-", confirming full parity with gecho.

<!-- field: traces -->
#### Traces

- [srd020-echo](../software-requirements/srd020-echo.md) [AC1](../software-requirements/srd020-echo.md#ac1)
- [srd020-echo](../software-requirements/srd020-echo.md) [AC2](../software-requirements/srd020-echo.md#ac2)
- [srd020-echo](../software-requirements/srd020-echo.md) [AC3](../software-requirements/srd020-echo.md#ac3)
- [srd020-echo](../software-requirements/srd020-echo.md) [AC4](../software-requirements/srd020-echo.md#ac4)
- [srd020-echo](../software-requirements/srd020-echo.md) [AC5](../software-requirements/srd020-echo.md#ac5)
- [srd020-echo](../software-requirements/srd020-echo.md) [AC6](../software-requirements/srd020-echo.md#ac6)

<!-- field: out_of_scope -->
## Out of scope

- Interactive shell built-in echo behavior is not tested; only the standalone binary is covered.
- --help and --version output matching is not required.
