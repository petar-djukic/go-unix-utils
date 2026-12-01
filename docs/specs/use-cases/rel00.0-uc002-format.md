---
id: rel00.0-uc002-format
title: "Format output with columns, color, and human-readable sizes"
test_suite: test-rel00.0
---

<!-- field: summary -->
## Summary

The operator verifies that pkg/format produces correct column layouts, ANSI color
sequences, and human-readable size strings. The test exercises each formatting
capability in isolation: Columns distributes entries into a grid that fits the terminal
width, FileTypeColor returns the correct ANSI escape for each file type, the color
override mechanism works for --color=always and --color=never, and HumanSize converts
byte counts to human-readable strings matching GNU coreutils behavior.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD revision (srd003-format.yaml) and wants to verify
that pkg/format satisfies its requirements via unit tests.

<!-- field: flow -->
## Flow

- F1: The operator runs go test ./pkg/format/... which executes the unit tests for pkg/format. No reference binary exists; all validation is via unit tests.
- F2: The Columns and padding tests verify grid layout and string alignment. Columns depends on displayWidth (rune-aware width calculation) for correct column sizing.
- F3: The color tests verify FileTypeColor, SetColorEnabled, and ColorEnabled. The color override test depends on SetColorEnabled state to confirm suppression works.
- F4: The HumanSize test verifies binary (1024-based) and SI (1000-based) formatting. Independent of F2-F3 (no shared state with column or color APIs).

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | pkg/format | Columns, PadRight, PadLeft, displayWidth (srd003-format R1) |
| T2 | pkg/format | FileTypeColor, Reset, ColorEnabled, SetColorEnabled, ResetColorEnabled (srd003-format R2) |
| T3 | pkg/format | HumanSize (srd003-format R3) |
| T4 | pkg/sys | IsTerminal, called internally by ColorEnabled |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

go test ./pkg/format/... passes, validating all three API surfaces (column layout,
color control, human-readable sizes) in a single test run.

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [AC1](../software-requirements/srd003-format.md#ac1)
- [srd003-format](../software-requirements/srd003-format.md) [AC2](../software-requirements/srd003-format.md#ac2)
- [srd003-format](../software-requirements/srd003-format.md) [AC3](../software-requirements/srd003-format.md#ac3)
- [srd003-format](../software-requirements/srd003-format.md) [AC4](../software-requirements/srd003-format.md#ac4)
- [srd003-format](../software-requirements/srd003-format.md) [AC5](../software-requirements/srd003-format.md#ac5)
- [srd003-format](../software-requirements/srd003-format.md) [AC6](../software-requirements/srd003-format.md#ac6)

<!-- sc: S2 -->
### S2

ColorEnabled returns false for pipe writers and SetColorEnabled(false) suppresses
all ANSI output, confirming the color subsystem interacts correctly with pkg/sys.IsTerminal.

<!-- field: traces -->
#### Traces

- [srd003-format](../software-requirements/srd003-format.md) [AC3](../software-requirements/srd003-format.md#ac3)
- [srd003-format](../software-requirements/srd003-format.md) [AC5](../software-requirements/srd003-format.md#ac5)

<!-- field: out_of_scope -->
## Out of scope

- LS_COLORS environment variable parsing is explicitly excluded from pkg/format.
- Terminal hyperlinks are not in scope.
- East-asian full-width character width computation is deferred.
