# go-unix-utils

Go reimplementations of 123 Unix utilities (coreutils, moreutils, grep, findutils), generated from formal specifications and verified against GNU reference binaries through differential testing.

## Architectural Thesis

Man pages are ambiguous. Unit tests with hardcoded expectations encode a human's interpretation of behavior, not the behavior itself. We take a different approach: derive specifications directly from the C source code, then verify the Go implementation by running it side-by-side with the GNU binary and comparing outputs byte-for-byte. The specification and the verification are the product; the Go binaries are a byproduct.

This project is a stress test for spec-driven AI code generation. The human writes the spec. An AI orchestrator generates the code. A differential testing harness decides whether the code is correct.

## Pipeline

```mermaid
graph LR
    A["C/Perl Source<br>(coreutils, moreutils,<br>grep, findutils)"] -->|Extract + Specify| B["PRD + Use Case<br>(formal spec)"]
    B -->|Synthesize| C["Go Source<br>(cmd/utility/)"]
    C -->|Verify| D["Differential<br>Test Harness"]
    D -->|Fail: refine spec| B
```

## Scope and Status

Specifications cover 8 releases across 11 use cases. Seven generation runs have produced code at v1 tags; the working branch carries specifications only. The most recent successful generation (run 7, eng14) produced 892 production LOC and 1,054 test LOC for foundational infrastructure packages in a single measure+stitch cycle.

| Metric | Count |
| ------ | ----: |
| Target utilities | 123 |
| PRDs written (utility) | 7 (wc, cat, sponge, du, ls core, ls extended, ts) |
| PRDs written (shared components) | 4 (pkg/testutils, pkg/sys, pkg/format, magefiles) |
| Use cases | 11 |
| Test suites | 8 (one per release) |
| Releases | 8 (5 active, 3 deferred) |
| Generation runs documented | 7 (eng04 through eng14) |
| v0 spec tags | 16 |
| v1 generation tags | 25 |

17 releases implemented: rel00.0 (infrastructure), rel01.1 (cat), rel01.2 (sponge), rel01.3 (du), rel02.0 (true, false, yes, basename, dirname), rel02.1 (tee), rel02.2 (head, seq), rel03.0 (wc), rel04.0 (ls), rel05.0 (echo, tac, nl, fold), rel05.1 (expand, unexpand), rel05.2 (cut, paste), rel05.3 (uniq, comm), rel05.4 (md5sum, sha1sum, sha256sum, sha512sum), rel05.5 (ts), rel06.0 (mkdir, rmdir, mktemp, ln, unlink), rel06.1 (env, printenv, id, whoami, groups). See [road-map.yaml](docs/road-map.yaml) for status.

## Methodology

Extract. We clone the C or Perl source repository (GNU coreutils, moreutils, grep, findutils) and read the source -- not the man page -- to catalog every flag, exit code, signal handler, and edge case. The source is the specification authority.

Specify. We write a product requirements document (PRD) with numbered requirements, acceptance criteria, and design decisions for each utility. We write a use case describing a concrete end-to-end execution path. We write a test suite with explicit inputs and expected structural outputs. Shared components (syscall abstractions, output formatting, the test harness itself) get their own PRDs when their requirements span multiple utilities.

Synthesize. Coding agents read the SRD, use case and test suite and write the Go, each working one admitted issue that mesh-intelligence/examples' issue-orchestrator hands them. The merge checks decide what lands. The human does not write Go, and the agents do not write specs. This separation measures specification quality apart from generation quality, and lets us compare agents and models on the same issues. The cobbler pipeline that generated the earlier code is retired; its output stays at the tag `cobbler-baseline`.

Verify. A differential testing harness executes both the Go binary and the Homebrew GNU reference binary (e.g., `gwc`, `gdu`, `gcat`) with identical arguments, environment, and stdin. It compares stdout, stderr, and exit code. Normalization hooks handle acceptable differences (e.g., mtime fields in `ls -l` output). If the outputs diverge, the harness reports the triggering input, both raw outputs, and both exit codes.

## Repository Structure

```text
go-unix-utils/
├── docs/
│   ├── VISION.md                    Project goals, risks, boundaries
│   ├── ARCHITECTURE.md              Components, design decisions, tech choices
│   ├── SPECIFICATIONS.md            PRD, use case, and test suite index
│   ├── utilities.yaml               Full 123-utility catalog
│   ├── road-map.yaml                Release schedule and use case status
│   ├── specs/
│   │   ├── software-requirements/   Per-utility and shared component SRDs
│   │   ├── use-cases/               Concrete end-to-end execution paths
│   │   └── test-suites/             Explicit inputs and expected outputs
│   └── engineering/                 Engineering guidelines and generation run reports
├── magefiles/                       Build targets (srd011)
├── cmd/                             One package per utility, as agents build them
└── pkg/                             Shared libraries (testutils, sys, format, ...)
```

## Technology Choices

Go for the implementations. Go's constrained type system and lack of implicit behavior make it predictable input for AI code generation. A Claude agent producing Go introduces fewer subtle bugs than one producing C++ or Rust, because there are fewer ways to express the same logic.

Differential testing against Homebrew GNU binaries rather than unit tests with expected constants. Both binaries stat the same files on the same filesystem, so block counts, inode numbers, and file sizes are deterministic. The test is "does the Go binary produce the same output as the GNU binary?" not "does the Go binary produce the output I think is correct?"

`golang.org/x/sys` as the only external dependency. Platform-divergent syscall field names (`st_mtimespec` on Darwin vs. `st_mtim` on Linux), ioctl constants, and signal mask operations require it. Everything else is standard library. `golang.org/x/text/collate` is the planned addition when locale-sensitive utilities are scheduled.

## Build and Test

```bash
mage build          # Compile all utilities to bin/
go test ./...       # Run all tests (including differential tests)
mage lint           # Lint
```

Requires Go 1.21+, [Mage](https://magefile.org/), and Homebrew GNU coreutils/moreutils (`brew install coreutils moreutils`).

## Documentation

- [VISION.md](docs/VISION.md) -- Project goals, success criteria, risks, and boundaries
- [ARCHITECTURE.md](docs/ARCHITECTURE.md) -- Component descriptions, design decisions, technology choices
- [SPECIFICATIONS.md](docs/SPECIFICATIONS.md) -- PRD, use case, and test suite index with traceability
- [Engineering guidelines](docs/engineering/) -- Conventions, generation run reports, and practices above the code

## Tagging Scheme

The repository uses a two-prefix versioning convention to distinguish human-written specifications from AI-generated code.

`v0.YYYYMMDD.N` tags mark specification-only releases. The repository at a v0 tag contains PRDs, use cases, test suites, architecture documents, and build infrastructure -- everything a human wrote. No Go implementation code is present. These tags represent the input to the generation pipeline.

`v1.YYYYMMDD.N` tags mark generation releases. The repository at a v1 tag contains everything from the corresponding v0 baseline plus the Go source code that the cobbler pipeline produced. Each v1 tag is the output of a complete generation run: one or more measure+stitch cycles that read the specifications and wrote the implementations.

The intended lifecycle: a human writes specifications and tags v0, the pipeline generates code and tags v1, then the generated code is removed from the working branch so that the next specification edit starts from a clean v0 state. This separation makes it possible to re-generate all code from any v0 tag, compare v1 tags across generation runs, and measure specification quality independently of generation quality.

Seven generation runs are documented in [engineering reports](docs/engineering/) (eng04 through eng14). These tags are cobbler's and are frozen. `cobbler-baseline` marks the last main commit with cobbler's generated code; from there agents build the code on main, issue by issue, and sdlc-manager's release tags take over.

## Model Comparison Runs

Runs that compare agents and models on the same issues do not work in this repository. Each one works an arm, a private copy of this repository cut from one baseline tag with the same issues. The arms, each run's request, report and telemetry, and the statistics are in the private repository [petar-djukic/go-unix-utils-runs](https://github.com/petar-djukic/go-unix-utils-runs). This repository takes work only from the arm a person chooses to keep.

An arm is cut from a tag of this repository, its baseline. `arm-baseline-ep002-cat` marks `main` before the first ep002-cat merge, for arms that work that epic. The runs repository's `scripts/cut-arm.sh` cuts an arm, and its README says how to choose a baseline.

Its `scripts/run-arm.sh` runs the issue orchestrator on an arm. Each run sends agent-kernel's telemetry and the coding agent's to one OpenTelemetry Collector, a local process built with go, and the run's record keeps the export beside the request and the report.

A run's statistics are read from that export: model calls, tokens, cost, and the seconds in the model, in tools, and in pop and merge, for each issue. The runs repository sets runs of one epic side by side, one column per arm. The cobbler-era cost scripts under `analysis/scripts/` are not part of this: they read Claude Code's transcripts, which a run on opencode does not write.

The first comparison is of two arms on ep002-cat: opencode with ollama-cloud/glm-5.3-flash, and opencode with ollama/qwen3.8:27b-mlx on the same machine. The first merged all three issues for $0.2759; the second merged none, because reading each prompt took longer than opencode waits for an answer. The runs repository's `comparisons/ep002-cat.md` holds the figures side by side, what a read of the merged code found, and the report against in022-sdlc-token-use R3.1. Its README names each provider tried and the login it needs.

Why the local arm stopped was looked into after it. Ollama 0.40.19's MLX runner drops its prompt cache when the machine is short of memory, so at 40,300 tokens three calls in a row each read the whole prompt, in 320, 264 and 255 s, and opencode's wait of 300 s for an answer ran out. That wait can be raised, and without the cache an issue would still take three to five hours. No second qwen run was made: the local fix failed its trial, Ollama Cloud has no qwen under the stored login, and there is no OpenRouter account to use. The runs repository's README has the measurements under "Why the local arm stopped".

A merge says the gates passed, and a run's quality says how close the merged utility is to the GNU one. The runs repository's `scripts/run-quality.py` builds a run's merged utility and runs it beside the GNU utility on stored command lines, a file for each utility under `cases/`. A line counts when the output, the exit status and the message are all equal, the program's name set aside. For ep002-cat, on 28 command lines beside GNU cat 9.12, the glm arm's cat equals it on 15 and the real repository's on 27; the qwen arm merged no cat and has no number. The count is in each run's statistics and in a row of `comparisons/ep002-cat.md`.

Two more arms of ep002-cat came from the logins already on this machine. Three candidates were checked at their sources and tried with one prompt that needs a tool call: ollama-cloud/deepseek-v4.1-flash, ollama-cloud/kimi-k2.7-code and Cohere's north-mini-code-1.0. All three passed, and so did nine of opencode's ten free models. deepseek-v4.1-flash became the second arm and north-mini-code-1.0 the third; kimi-k2.7-code would have cost about $1.85 for the epic, over an arm's budget of $0.50. In one run each, the deepseek arm merged all three issues for $0.1261, and its cat equals GNU cat on 28 of the 28 command lines. The Cohere arm merged none: two sessions ended on an error from Cohere's API and the merge's checks refused the third. Cohere serves that model free within its rate limits, so its run has no cost. Cohere's key reaches a run through the environment only, and the runs repository's `scripts/check-key.sh` searches the stored files for its value. The runs repository's README has each candidate's price, trial and login under "Providers tried".

The Cohere arm ran a second time after the issue orchestrator learned to give an agent further attempts after a provider error and to stop an agent that repeats one tool call. The run worked a freshly cut arm from the same baseline, since the first arm's open issues keep the first run's branches and worktrees. It allowed two further attempts for each issue and stopped an agent at five identical tool calls in a row. It merged none of the three issues again. The first issue's code did not compile. On the second, the repeat limit stopped one attempt and Cohere's error ended the next, each was followed by a new attempt that worked on, and the merge's checks refused what the third had committed. That third attempt and the third issue were ended from outside: the run was held to about 450 model calls, because Cohere allows the model 1,000 a month, and the orchestrator has no limit on calls. Both guards worked as designed. The runs repository's `comparisons/ep002-cat.md` has each attempt and the evidence.

<!-- managed:begin: the init and onboard profiles write the text down to managed:end and refresh it on a rerun; write your own notes outside it -->
# Program system repository

This is the program's system repository. The technical program manager
owns it. It holds the program's intent: the vision, the architecture, the
release road map, and the top of the planning hierarchy. The work that
delivers that intent happens in the teams' subsystem repositories, which
point back here. A program of one team can be a program of one
repository: when control/trackers.yaml names a tracker_branch of this
repository, this repository is the system and its only component, and the
tracker lives on that branch, which is never merged.

## Getting started

Cloning this repository is the first step. To work in it, install agent-kernel, the engine, and sdlc-manager, the release whose profiles this repository vendors in .sdlc-manager. Neither installs from a public repository, so a maintainer of the program gives you access to both; then get the program's other repositories and the skills:

```bash
agent-kernel --profile .sdlc-manager/agents/setup/profile.yaml --core-root .sdlc-manager/agent-core --directory .
```

agent-kernel must be on your `PATH`.

Then ask your coding agent to run the pop skill. With no issue named it lists what you can take; once you choose, it opens a worktree for the issue, and work continues there from the same session, on a remote host as on a local one.

## Read it in this order

1. docs/VISION.md: what the program is for, and what it is not.
2. docs/specs/themes/: the strategic areas the program serves.
3. docs/specs/initiatives/: the outcomes the program commits to, each under a theme.
4. docs/specs/epics/: the large bodies of work that deliver an initiative and span teams.
5. docs/ARCHITECTURE.md: the subsystems and how they fit together.
6. docs/engineering/: how the system is built, in the detail the architecture has no room for.
7. docs/road-map.yaml: the releases, and what each one proves.

Each folder under docs/specs/, and docs/engineering/, has a README that says what its documents are.

## The planning hierarchy

| Level | What it is | Timeframe | Owner | Parent | Lives in |
| --- | --- | --- | --- | --- | --- |
| Theme | A strategic area: the why | Months to years | Technical program manager | none | this repository |
| Initiative | An outcome several teams deliver: the program's Product Goal | Several quarters | Technical program manager | a theme | this repository |
| Epic | A large body of work under an initiative | One to three months | A Product Owner | an initiative | here when it spans teams, else the team's repository |
| Feature (optional) | A capability inside an epic | Two to four sprints | A Product Owner | an epic | the team's repository |
| Story | The unit of value a team finishes in one sprint | One sprint | The team's Product Owner | a feature or an epic | the team's repository |

The chain from intent to evidence runs initiative, epic, story, issue,
merge, release. Progress is computed from the story points of done
stories, so no one types a percentage. Each sprint, every team gets a
Sprint Goal issue that cites the initiative items it serves.

## The process

One release cycle, and the skill that serves each step:

1. Plan the next release, its items, and its dated period (the plan and plan-push skills).
2. File one Sprint Goal per team, citing the initiative items it serves (the tasks skill).
3. Draft the epics, features, stories, and requirements (the draft skill).
4. At Sprint Planning, choose the stories that fit the team's velocity (the plan skill).
5. Break each story into issues (the tasks skill).
6. Take, work, review, and merge each issue (the specify, pop, implement, and merge skills).
7. Release a version behind its gate.
8. Close the period against the Sprint Goals' ledgers (the sprint-end skill).

The Sprint Goal is the ledger: planned, evidence, met. The check skill is
the repository's check, the one CI runs.

Reviewers approve a branch with the approve skill and a release with the
peer-read skill; the release skill gates and tags an artifact. The status,
status-issues, and aggregate skills run the weekly status. The admit,
recur, comment, close, and labels skills keep issues in order on GitHub.
issue-file files any issue,
a recurring one included, and the model skills name a model-free profile
for each of their words, for an agent working without a model; doctor
repairs the drift the check skill reports.

What exists, what is being built, and what is planned is in
docs/architecture-status.md, which the architecture-status skill
regenerates: each ARCHITECTURE component actual as of the latest release,
in transition through the agreed documents that cite it in their
architecture item, or intended with no plan yet. ARCHITECTURE is the
intended state and each release tag the actual one, so the plan is the
difference between them, as the plan-vs-architecture guide of the
release docs/external-pins.yaml pins explains.

## Where to go next

- AGENTS.md: the skills that work on this repository, and the rules for changing it.
- docs/constitutions/design.md: the format every document here follows.
- The program's site, in the reports repository's site/ folder: the status, timeline, requirement history, and corpus as pages the forge renders, generated by the site skill, so a reader who knows no git can see what exists, what is being built and when it lands, and what is planned beyond.
<!-- managed:end -->
