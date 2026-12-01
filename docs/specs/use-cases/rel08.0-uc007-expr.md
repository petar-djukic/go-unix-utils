---
id: rel08.0-uc007-expr
title: "Evaluate expressions via expr"
test_suite: test-rel-08.0
---

<!-- field: summary -->
## Summary

The operator invokes the Go expr binary to evaluate arithmetic, comparison, and string
expressions. The differential testing harness runs both the Go binary and the Homebrew
reference binary (gexpr from coreutils) with the same arguments, then compares stdout
and exit codes byte-for-byte. expr output is deterministic so exact comparison is used.

<!-- field: actor -->
## Actor

Human Operator

<!-- field: trigger -->
## Trigger

The operator has completed the PRD (srd066-expr.yaml) and invokes do-work to produce
a passing differential test for cmd/expr.

<!-- field: flow -->
## Flow

- F1: The operator exercises expr with integer arithmetic (all operators), numeric and string comparisons, logical operators (| and &), string operations (match, substr, index, length), parentheses grouping, + token escaping, division by zero, and missing operand errors.
- F2: The differential testing harness (pkg/testutils) executes both ./bin/expr and gexpr with the same arguments. Requires F1 (binary must be built). The harness compares stdout byte-for-byte and exit codes.

<!-- field: touchpoints -->
## Touchpoints

| id | target | reason |
| --- | --- | --- |
| T1 | cmd/expr | arithmetic, comparisons, logical ops, string ops, precedence (srd066-expr R1, R2, R3, R4) |
| T2 | pkg/testutils | RunDiffTests, stdout and exit code comparison |

<!-- field: success_criteria -->
## Success criteria

<!-- sc: S1 -->
### S1

The differential test passes for integer arithmetic, comparisons, logical operators,
string operations, parentheses, + escaping, division by zero, and missing operand
errors, confirming byte-for-byte stdout and exit code parity with gexpr.

<!-- field: traces -->
#### Traces

- AC1
- AC2
- AC3
- AC4
- AC5
- AC6

<!-- field: out_of_scope -->
## Out of scope

- Extended regular expressions are not tested; only BRE with \\( \\) grouping is supported.
- Integer overflow behavior at the int64 boundary is not tested differentially because GNU expr uses GMP for arbitrary precision.
