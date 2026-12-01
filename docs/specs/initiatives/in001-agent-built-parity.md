---
id: in001-agent-built-parity
title: "Coding agents build every utility at byte-for-byte parity with GNU, through the issue orchestrator, and the runs compare agents and models"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W49..2027-W13
- parent: th001-unix-utilities

<!-- field: problem -->
## Problem

Cobbler generated the earlier code; it is retired, and its output is kept at the tag cobbler-baseline. The code is now built from the specifications by CLI coding agents that mesh-intelligence/examples' issue-orchestrator runs on one admitted issue at a time, on a model the run names. The merge checks (go build, go vet, and go test, whose differential tests compare each utility with its GNU g-binary) are the only judge of an agent's work, so the same issues measure what each agent and model can build.

<!-- field: goals -->
## Goals

- G1: Every catalog utility matches GNU byte for byte, built by coding agents from its SRD.
- G2: Each orchestrator run records the agent, the model, the outcome, and the tokens, so agents and models can be compared on the same epics.

<!-- req: R1 -->
## R1 - Parity

<!-- field: applicability | form: "tree" -->
### Applicability

- due: "2027-04-02"

<!-- req: R1.1 -->
### R1.1

The foundation epic, ep001-foundation, builds the shared packages first.

<!-- req: R1.2 -->
### R1.2

Each of the 127 utilities has an epic, whose stories trace its SRD, use case, and test suite.

<!-- req: R2 -->
## R2 - The agents

<!-- field: applicability | form: "tree" -->
### Applicability

- due: "2027-04-02"

<!-- req: R2.1 -->
### R2.1

Each story's issues are admitted and carry its Implements line, so the orchestrator lists them by story or by epic in rank order.

<!-- req: R2.2 -->
### R2.2

The merge checks alone decide what an agent's branch merges.

<!-- field: non_goals -->
## Non-goals

- Hand-written Go: a person writes the specifications, and the agents write the code.
- Reading the cobbler-baseline code while building.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

Every epic's stories are merged, and go test ./... passes against the GNU binaries.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

Each orchestrator run's report names the agent, the model, the outcome, and the tokens of each issue.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- field: tests -->
#### Tests

- issue-orchestrator report

<!-- field: applicability -->
#### Applicability

local
