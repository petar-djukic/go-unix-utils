---
id: ep077-stat
title: "stat matches GNU coreutils' stat byte for byte"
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

GNU coreutils' stat: Display detailed file or filesystem status; printf-style format strings. go-unix-utils' stat is specified by srd082-stat, with rel10.0-uc001-stat, test-rel10.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/stat's stdout, stderr, and exit code match gstat's on every case srd082-stat specifies.

<!-- req: R1 -->
## R1 - stat

<!-- req: R1.1 -->
### R1.1

cmd/stat meets srd082-stat R1 to R7 (st100-stat): Default file status; File listing options; Format strings; Printf and terse output; Filesystem status; Filesystem format directives; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd082-stat leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/stat/... passes against gstat.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local
