---
id: st105-chgrp
title: "chgrp meets srd090-chgrp R1 to R3: Group ownership change; Recursive and symlink handling; Output control and exit codes"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep082-chgrp
- as_a: user of GNU coreutils' chgrp
- i_want: a Go chgrp that behaves as gchgrp does for Group ownership change; Recursive and symlink handling; Output control and exit codes
- so_that: the Go chgrp replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 105
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd090-chgrp.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd090-chgrp.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd090-chgrp.md#r3

<!-- field: problem -->
## Problem

srd090-chgrp specifies chgrp R1 to R3, and the use case and test suite (rel10.1-uc002-chgrp, test-rel10.1) give the flow and the differential cases. This story builds cmd/chgrp to meet srd090-chgrp R1 to R3, and its tests compare it with gchgrp.

<!-- field: goals -->
## Goals

- G1: cmd/chgrp matches gchgrp byte for byte on srd090-chgrp R1 to R3.

<!-- req: R1 -->
## R1 - srd090-chgrp R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/chgrp meets srd090-chgrp R1: Group ownership change (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/chgrp meets srd090-chgrp R2: Recursive and symlink handling (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/chgrp meets srd090-chgrp R3: Output control and exit codes (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd090-chgrp leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/chgrp's differential tests for srd090-chgrp R1 pass against gchgrp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chgrp/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/chgrp's differential tests for srd090-chgrp R2 pass against gchgrp.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/chgrp/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/chgrp's differential tests for srd090-chgrp R3 pass against gchgrp.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/chgrp/...

<!-- field: applicability -->
#### Applicability

local
