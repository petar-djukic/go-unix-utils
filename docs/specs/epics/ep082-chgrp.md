---
id: ep082-chgrp
title: "chgrp matches GNU coreutils' chgrp byte for byte"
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

GNU coreutils' chgrp: Change group ownership of files. go-unix-utils' chgrp is specified by srd090-chgrp, with rel10.1-uc002-chgrp, test-rel10.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/chgrp's stdout, stderr, and exit code match gchgrp's on every case srd090-chgrp specifies.

<!-- req: R1 -->
## R1 - chgrp

<!-- req: R1.1 -->
### R1.1

cmd/chgrp meets srd090-chgrp R1 to R3 (st105-chgrp): Group ownership change; Recursive and symlink handling; Output control and exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd090-chgrp leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/chgrp/... passes against gchgrp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chgrp/...

<!-- field: applicability -->
#### Applicability

local
