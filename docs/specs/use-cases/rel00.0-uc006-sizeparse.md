---
id: rel00.0-uc006-sizeparse
title: "Shared size string parsing with unit suffixes via sizeparse"
test_suite: test-rel-00.0
---

<!-- field: summary -->
## Summary

The pkg/sizeparse library provides a single parser for size strings with unit
suffixes (K, M, G, KB, MB, etc.) used by eight cmd/ utilities (head, tail, split,
truncate, numfmt, du, sort, od). Each utility imports this package instead of
reimplementing suffix multiplication logic.

<!-- field: actor -->
## Actor

Stitch Agent

<!-- field: trigger -->
## Trigger

The stitch agent implements a utility PRD that requires parsing size strings with
unit suffixes.

<!-- field: flow -->
## Flow

- F1: The stitch agent reads the sizeparse PRD and implements Parse and ParseWithOptions functions supporting the full GNU coreutils suffix set.
- F2: The stitch agent writes unit tests covering binary (IEC) suffixes, decimal (SI) suffixes, sign prefixes, default units, and error cases.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | pkg/sizeparse | size string parsing with unit suffixes (srd087-sizeparse R1, R2, R3) |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

Unit tests pass for Parse and ParseWithOptions with binary suffixes, decimal
suffixes, sign prefixes, default units, overflow, and invalid input.

<!-- field: traces -->
#### Traces

- AC1
- AC2
- AC3
- AC4
- AC5

<!-- field: out_of_scope -->
## Out of scope

- Size formatting for output (handled by pkg/format.HumanSize).
- Floating-point size parsing.
