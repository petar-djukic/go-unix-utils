---
id: ep061-expr
title: "expr matches GNU coreutils' expr byte for byte"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W50..2027-W13
- parent: in001-agent-built-parity

<!-- field: problem -->
## Problem

GNU coreutils' expr: Evaluate arithmetic, string, and regex expressions; print result. go-unix-utils' expr is specified by srd066-expr, with rel08.0-uc007-expr, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/expr's stdout, stderr, and exit code match gexpr's on every case srd066-expr specifies.

<!-- req: R1 -->
## R1 - expr

<!-- req: R1.1 -->
### R1.1

cmd/expr meets srd066-expr R1 to R4 (st084-expr): Arithmetic and comparison operators; String operations; Special tokens and precedence; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd066-expr leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/expr/... passes against gexpr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/expr/...

<!-- field: applicability -->
#### Applicability

local
