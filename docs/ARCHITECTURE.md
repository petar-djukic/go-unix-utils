---
id: go-unix-utils-architecture
title: "go-unix-utils Architecture"
---

<!-- field: overview -->
## Overview

<!-- field: summary -->
### Summary

go-unix-utils is a pipeline from C-source-derived specifications to verified Go
binaries. Each utility follows the same four-stage flow: extract, specify, synthesize,
verify. The synthesis stage is driven by mage-claude-orchestrator, an automated code
generation system. Specification development is human-guided. A shared pkg/ library
accumulates common logic as utilities are added.

<!-- field: lifecycle -->
### Lifecycle

For each utility a human operator clones the C source repository, analyzes flags and
edge cases, and uses the make-work and do-work Claude Code skills to produce two
specification artifacts: a SRD (numbered requirements and acceptance criteria covering
all flags, exit codes, and stream behaviors) and a use case (concrete end-to-end
execution path through the system). The SRD is the primary input to code generation.
Once the spec artifacts are complete, the human invokes the mage-claude-orchestrator
via mage targets; the orchestrator drives a Claude agent to generate Go code in
cmd/<utility>/ and runs the differential testing harness. If tests fail, the operator
refines the SRD and the orchestrator re-generates.

Shared library components (pkg/sys, pkg/format, pkg/testutils) may also have SRDs
when their requirements are non-trivial and span multiple utilities.

<!-- field: coordination_pattern -->
### Coordination pattern

The human operator owns the specification phase. The mage-claude-orchestrator owns
the synthesis and verification phases. Mage targets (magefiles/orchestrator.go)
expose the boundary between them: the operator calls mage targets to hand off to
the orchestrator after the spec is ready. The differential testing harness in
pkg/testutils/ is the shared acceptance criterion for both phases.

<!-- field: interfaces -->
## Interfaces

<!-- interface: Data Structures -->
### Data Structures

Specified in docs/interfaces/ifc-data-structures.yaml.

<!-- interface: Events -->
### Events

Specified in docs/interfaces/ifc-events.yaml.

<!-- field: components -->
## Components

<!-- component: Human Operator -->
### Human Operator

Guides specification development for each utility. Clones the C source, analyzes
flags and edge cases, and uses the make-work and do-work Claude Code skills to
produce a SRD and a use case. Decides when the spec artifacts are complete enough
to hand off to the orchestrator. Refines SRDs when orchestrator-generated code
fails differential tests. Also authors SRDs for shared pkg/ components when their
requirements warrant it. References: .claude/commands/.

<!-- field: capabilities -->
#### Capabilities

- make-work skill breaks a utility into specification issues
- do-work skill works through individual specification issues
- C source analysis via cloned coreutils/moreutils/grep/findutils repositories

<!-- component: Specification Repository -->
### Specification Repository

Holds the formal per-utility SRDs and use cases alongside this documentation suite.
Serves as the source of truth for synthesis and verification. Shared library
components (pkg/) may also have SRDs. References: docs/.

<!-- field: capabilities -->
#### Capabilities

- One SRD per utility under docs/specs/software-requirements/ (plus SRDs for shared pkg/ components as needed)
- One use case per utility under docs/specs/use-cases/
- VISION.yaml and ARCHITECTURE.yaml project-level docs
- Test suites under docs/specs/test-suites/

<!-- component: cmd/ -->
### cmd/

Holds the Go implementation of each utility. Each sub-package compiles to a
standalone binary and contains its differential tests alongside the implementation.
cmd/ grows as utilities are implemented following road-map.yaml. The full catalog
of 123 target utilities (coreutils, moreutils, grep, findutils) is in
docs/utilities.yaml; stdbuf is the only utility in those repos that is explicitly
excluded (LD_PRELOAD injection not possible in pure Go). References: cmd/.

<!-- field: capabilities -->
#### Capabilities

- One package per utility, named cmd/<utility>/
- Each package contains main.go (implementation) and <utility>_test.go (differential tests)
- Active roadmap in road-map.yaml for current release and use case status
- Full catalog in docs/utilities.yaml for difficulty, memory model, and implementation profile of each utility

<!-- component: pkg/sys/ -->
### pkg/sys/

Wraps Darwin and Linux syscalls and signal handling. Provides a stable interface
that cmd/ packages use to avoid platform-specific code in utility implementations.
Only syscalls that have platform divergence between Darwin and Linux, or that Go's
standard library does not expose cleanly, belong here. References: pkg/sys/.

<!-- field: capabilities -->
#### Capabilities

- Terminal size queries (TIOCGWINSZ ioctl)
- Signal handling (SIGPIPE, SIGHUP, SIGWINCH)
- File metadata (stat, lstat; abstracts st_mtimespec/st_mtim and st_blocks divergence)
- Process group management (setpgid, killpg) for timeout and xargs -P
- Process priority (setpriority) for nice and renice

<!-- component: pkg/format/ -->
### pkg/format/

Provides output formatting shared across utilities including table alignment,
ANSI color output, and human-readable unit conversion (bytes to K/M/G). References: pkg/format/.

<!-- field: capabilities -->
#### Capabilities

- Column alignment for tabular output (ls -l style)
- ANSI color codes for file types and permissions
- Human-readable size formatting

<!-- component: pkg/testutils/ -->
### pkg/testutils/

The differential testing harness. Executes a Go binary and a reference GNU binary
with the same inputs and compares stdout, stderr, and exit code byte-for-byte or
with configured normalization. References: pkg/testutils/.

<!-- field: capabilities -->
#### Capabilities

- Execute two binaries with identical stdin, arguments, and environment
- Compare stdout, stderr, and exit code
- Report divergence with the input, expected output, and actual output
- Support normalization hooks for known acceptable differences (e.g., timestamps)

<!-- component: magefiles/ -->
### magefiles/

Mage build targets for the project. Wraps build, lint, test, stats, and analyze
operations. Delegates to the mage-claude-orchestrator library, which drives Claude
agents for code generation. This is the boundary between the human-guided spec
phase and the automated synthesis phase. References: magefiles/.

<!-- field: capabilities -->
#### Capabilities

- mage build compiles all binaries
- mage lint runs golangci-lint
- mage stats:loc prints LOC and doc word counts
- mage analyze runs cross-artifact consistency checks
- mage init initializes the project
- mage credentials extracts Claude credentials from macOS Keychain
- mage cobbler:measure and mage cobbler:stitch run the orchestrator generation cycle

<!-- field: design_decisions -->
## Design decisions

<!-- decision: 1 -->
### 1 - C source as the specification source of truth

We derive specs from the C source code of coreutils, moreutils, grep, and findutils
rather than from man pages or documentation alone.

<!-- field: benefits -->
#### Benefits

- Captures edge cases and flag interactions not documented in man pages
- Eliminates ambiguity about intended behavior
- Enables completeness verification against the actual implementation

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- Man-page-only specs: insufficient detail for edge cases and exit codes
- Behavioral-only extraction: slower, misses implementation intent for unexposed paths

<!-- decision: 2 -->
### 2 - Differential testing as the primary verification mechanism

We verify Go implementations by running them side by side with the Homebrew GNU
reference binary and comparing outputs, not by writing unit tests against expected
constants.

<!-- field: benefits -->
#### Benefits

- Tests against the actual reference, not a human's interpretation of it
- Discovers regressions automatically when spec or code changes
- Scales to any number of inputs without manual expected-output authoring

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- Unit tests with hardcoded expectations: brittle, based on documentation assumptions
- Integration tests against a fixed corpus: does not verify against live GNU behavior

<!-- decision: 3 -->
### 3 - Shared pkg/ library for Unix primitives

Common logic (syscalls, formatting, I/O patterns) is promoted to pkg/ rather than
duplicated across cmd/ packages.

<!-- field: benefits -->
#### Benefits

- Reduces duplication and inconsistency between utilities
- Builds a reusable Go library of Unix primitives
- Makes each cmd/ package focused on utility-specific logic

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- Per-utility internal packages: promotes duplication across cmd/
- External formatting libraries: reduces control, increases supply-chain surface

<!-- decision: 4 -->
### 4 - Homebrew GNU binaries as reference, not macOS built-ins

On macOS we use gls, gts, and other g-prefixed Homebrew binaries as the reference,
not the BSD-derived macOS built-ins.

<!-- field: benefits -->
#### Benefits

- GNU behavior is well-defined and derived from the same C source we clone
- Avoids testing against BSD variants with different flag sets and semantics
- Homebrew binaries are the same version as the cloned source

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- macOS built-ins: BSD-derived, significant flag and behavior differences from GNU
- Building from source ourselves: adds complexity without benefit

<!-- decision: 5 -->
### 5 - Human-guided specification, automated synthesis

We split responsibility at the spec boundary. The human operator owns the SRD
via make-work and do-work skills. The mage-claude-orchestrator owns code generation
and testing from that point forward. The operator does not write Go; the orchestrator
does not write SRDs.

<!-- field: benefits -->
#### Benefits

- Isolates the experiment variable so orchestrator quality is evaluated independently of spec quality
- Human judgment is applied where it adds most value (behavioral analysis of C source)
- Orchestrator failure modes are observable without confounding spec quality

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- Fully automated pipeline (orchestrator writes specs too) conflates two failure modes
- Fully manual pipeline (human writes Go) does not test the orchestrator at all

<!-- decision: 7 -->
### 7 - Generation scope excludes scaffolded and human-authored paths

The code generation pipeline (measure + stitch) must not propose or execute
tasks for the following paths. These are either scaffolded by cobbler-scaffold
or human-authored content that the pipeline reads but does not write.

magefiles/ -- provided by cobbler-scaffold's orchestrator library.
orchestrator.go is auto-generated. The only code generation target in
srd011-magefiles is cmd/version, which lives in cmd/version/.

configuration.yaml -- consumed by cobbler-scaffold. Not a generation target.

.cobbler/ -- scaffold working directory. Not a generation target.

.claude/ -- Claude Code configuration. Not a generation target.

docs/ -- specifications are human-authored. The pipeline reads docs/ as input
but does not write to it.

The generation pipeline targets only cmd/ and pkg/ directories.

<!-- field: benefits -->
#### Benefits

- Prevents measure from proposing tasks for scaffolded infrastructure
- Avoids stitch timeouts caused by rewriting files that conflict with cobbler-scaffold
- Single authoritative list of exclusions in the architecture document

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- Per-component provided_by field: rejected by cobbler-scaffold ArchComponent schema (see cobbler-scaffold #430)
- Top-level generation_non_goals field: rejected by cobbler-scaffold ArchitectureDoc schema
- Include all SRDs in measure context to let non_goals speak for themselves: increases prompt size

<!-- decision: 6 -->
### 6 - Locale handling deferred; LC_ALL=C for the current roadmap

Go's standard library has no strcoll() equivalent. Utilities that require locale-aware
string collation (sort, join, comm, uniq with locale ordering; ls sort order under
non-C locales; grep character classes under LC_COLLATE) cannot be implemented with
full POSIX locale semantics using only the Go standard library.

For the current roadmap (rel01.0 through rel02.1), all implementations target
LC_ALL=C behavior only. Every differential test that touches string comparison or
character classification sets LC_ALL=C so the Go and reference binary outputs agree.
This constraint is recorded as a precondition in each affected test suite.

When locale-sensitive utilities are scheduled beyond rel02.1, we will evaluate
golang.org/x/text/collate as the implementation path. If approved, the external
dependency policy (currently golang.org/x/sys only) will be updated to permit
golang.org/x/* packages. No other locale library will be considered; building CLDR
tables in-house is out of scope.

<!-- field: benefits -->
#### Benefits

- Unblocks the current roadmap without requiring a policy change or new dependency
- Makes the constraint explicit and testable rather than discovered mid-implementation
- golang.org/x/text is the same vendor and trust tier as golang.org/x/sys

<!-- field: alternatives_rejected -->
#### Alternatives rejected

- Implement strcoll in-house using CLDR tables: out of scope, maintenance burden
- Allow any locale library: increases supply-chain surface beyond what the project accepts
- Silently test only LC_ALL=C without documenting the gap: hides a behavioral difference

<!-- field: technology_choices -->
## Technology choices

| component | technology | purpose |
| --- | --- | --- |
| Language | Go | Idiomatic systems programming language with strong standard library for I/O and OS operations. |
| Build | Mage | Go-native build tool; targets are plain Go functions, no DSL to learn or maintain. |
| Lint | golangci-lint | Comprehensive linting for idiomatic Go; integrated with the mage lint target. |
| Syscalls | golang.org/x/sys | The only external Go dependency in the current roadmap. Provides stable Darwin and Linux syscall coverage for Stat_t field access (field names diverge between platforms), ioctl constants (TIOCGWINSZ), and signal mask operations. pkg/sys wraps this into a single internal API; cmd/ packages do not import golang.org/x/sys directly. golang.org/x/text/collate is the planned addition when locale-sensitive utilities are scheduled (see DD6). |
| Reference binaries | Homebrew (GNU coreutils, moreutils, grep, findutils) | Provides the reference binaries (gls, gts, etc.) used in differential testing. |
| Source extraction | Git (coreutils, moreutils, grep, findutils mirrors) | Source repositories for C implementations used as spec extraction input. |
| Code generation | mage-claude-orchestrator (mesh-intelligence) | Drives Claude agents for code generation from the SRD; provides the cobbler measure/stitch generation cycle. |
| Specification workflow | make-work / do-work (Claude Code skills) | Human operator uses these skills to break utilities into specification issues and work through them systematically. |

<!-- field: project_structure -->
## Project structure

| path | role |
| --- | --- |
| docs/ | Specification and documentation suite (VISION, ARCHITECTURE, SRDs, use cases, test suites) |
| docs/VISION.md | Project goals, success criteria, risks, and explicit boundaries |
| docs/ARCHITECTURE.md | Component descriptions, design decisions, and technology choices |
| docs/utilities.yaml | Full catalog of 123 target utilities with difficulty, memory model, and implementation profiles |
| docs/road-map.yaml | Release schedule; maps use cases to releases with status |
| docs/specs/software-requirements/ | Per-utility SRDs; also SRDs for shared pkg/ components |
| docs/specs/use-cases/ | Per-utility use cases (concrete execution paths through the system) |
| docs/specs/test-suites/ | Per-use-case test suites with explicit inputs and expected outputs |
| docs/engineering/ | Engineering guidelines (conventions, practices, patterns above the code) |
| cmd/ | Go implementation of each utility, one package per utility; grows with road-map.yaml |
| pkg/sys/ | Darwin and Linux syscall abstractions |
| pkg/format/ | Shared output formatting (tables, colors, units) |
| pkg/testutils/ | Differential testing harness |
| magefiles/ | Mage build targets (build, lint, stats, analyze, credentials) |
| configuration.yaml | Orchestrator configuration |
| go.mod | Go module definition (module github.com/petar-djukic/go-unix-utils) |

<!-- field: implementation_status -->
## Implementation status

<!-- field: current_focus -->
### Current focus

The working branch contains specifications only. Generated Go code (4,586 LOC across
22 files) lives at the generation-merged tags from the first pipeline run: Gen A
(generation-2026-02-25-07-08-59-merged), Gen B (generation-2026-02-25-07-46-59-merged),
Gen C (generation-2026-02-25-08-44-27-merged). The combined code includes pkg/testutils,
cmd/ts, cmd/cat, cmd/wc, cmd/sponge, pkg/sys, and pkg/format. No generated code is
present on the working branch. See README Tagging Scheme and eng04 for details.

"spec complete" means SRD, use case, and code exist (code at v1 tag). "specs written"
means SRD, use case, and test suite exist but code generation has not run yet.
"pending" means no SRD yet. See road-map.yaml for the active release and
docs/utilities.yaml for the full catalog.

<!-- field: progress | form: "tree" -->
### Progress

1. - "pkg/testutils": spec complete (rel01.0), code at generation-merged tags
1. - "pkg/sys": spec complete (rel02.0), code at generation-merged tags
1. - "pkg/format": spec complete (rel02.0), code at generation-merged tags
1. - "cmd/ts": spec complete (rel01.0), code at generation-merged tags
1. - "cmd/wc": spec complete (rel01.1), code at generation-merged tags
1. - "cmd/cat": spec complete (rel01.1), code at generation-merged tags
1. - "cmd/sponge": spec complete (rel01.1), code at generation-merged tags
1. - "cmd/ls": specs written (rel02.0 core / rel02.1 extended) — SRD, use case, and test suite complete; code generation pending
1. - "cmd/du": specs written (rel02.0) — SRD, use case, and test suite complete; code generation pending
1. - "cmd/grep": pending
1. - "cmd/find": pending
1. - "cmd/xargs": pending
1. - "remaining 110 utilities": cataloged in docs/utilities.yaml, not yet scheduled

<!-- field: related_documents -->
## Related documents

| doc | purpose |
| --- | --- |
| docs/VISION.md | Project goals, success criteria, risks, and explicit boundaries. |
| docs/utilities.yaml | Full catalog of 123 target utilities with difficulty and memory model profiles. |
| docs/road-map.yaml | Release schedule; current release and use case status. |
| docs/engineering/eng01-spec-extraction.md | Engineering guideline for extracting specifications from C/Perl source. |
| configuration.yaml | Orchestrator configuration for build, analysis, and generation targets. |
