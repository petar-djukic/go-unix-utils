---
id: eng28-implementation-phases
title: Implementation phases
---

<!-- field: introduction -->
## Introduction

The phases the vision laid out for building go-unix-utils, each with its focus and deliverables. They moved here from VISION when the corpus became Markdown, as the vision schema has no field for them (GH-5693); the road map holds the releases.

<!-- section: phase-1 -->
## Phase 1

Focus: Foundation: pipeline infrastructure, first utility (ts), shared pkg/ skeleton.

Deliverables: Differential testing harness in pkg/testutils/, pkg/sys/ and pkg/format/ initial implementations, cmd/ts/ with SRD and passing differential tests.

<!-- section: phase-2 -->
## Phase 2

Focus: Moreutils: remaining moreutils tools (sponge, vidir, pee, chronic).

Deliverables: SRD and Go implementation for sponge, vidir, pee, and chronic. Differential tests for each moreutils utility.

<!-- section: phase-3 -->
## Phase 3

Focus: Coreutils: high-complexity coreutils tools (ls, cat, cp, mv, wc, du).

Deliverables: SRD and Go implementation for each coreutils utility. Shared formatting and syscall logic promoted to pkg/.

<!-- section: phase-4 -->
## Phase 4

Focus: Search Utilities: grep, egrep, fgrep (grep package) and find, xargs (findutils).

Deliverables: SRD and Go implementations for all grep and findutils tools. Full differential test coverage for the search utility suite.

<!-- field: references -->
## References

- docs/VISION.yaml -- The vision these phases build toward
- docs/road-map.yaml -- The releases that carry the phases out
