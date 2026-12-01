---
id: eng01-spec-extraction
title: "Extracting Specifications from Existing Software"
---

<!-- field: introduction -->
## Introduction

A specification extracted from source code or a running binary is more reliable than one
derived from documentation. Documentation describes intent; source code describes behavior.
The two often diverge on edge cases, flag interactions, error paths, and exit codes — exactly
the things that matter when building a compatible re-implementation.

This guideline describes the process we use in go-unix-utils: reading C and Perl source to
produce numbered SRD requirements that an agent can implement and a differential test harness
can verify. The process applies to any target software for which you have source, a reference
binary, or both.

<!-- section: source-tiers -->
## Source tiers

Not all reference material is equally authoritative. We work from the best source
available and note the tier in sources.yaml.

Tier 1 — Source code. The highest-fidelity source. You can read flag parsing, exit
codes, default values, error messages, and signal handling directly. In go-unix-utils
the reference repositories are coreutils, moreutils, grep, and findutils.

Tier 2 — Reference binary plus man page. When source is unavailable, run the binary
exhaustively: every flag combination, every error condition, every boundary input. Capture
stdout, stderr, and exit code for each run. The man page supplies intent; the binary runs
supply truth. Treat discrepancies between the man page and the binary as the binary being
right.

Tier 3 — Man page or documentation only. Weakest. Use only as a starting point for
Tier 2 experiments. Never ship a SRD derived solely from documentation without binary
verification.

Record which tier you used in sources.yaml under the utility's entry so readers know
the confidence level of each SRD.

<!-- section: before-you-read-code-build-a-surface-map -->
## Before you read code: build a surface map

Before reading any source file, build a map of the surface you need to cover. The surface
map drives what you look for and becomes the skeleton of the SRD requirements groups.

Run the binary with --help or no arguments to get the flag list. For each flag, record
its short form, long form, argument type (bool/string/int), and default value. This
becomes your R2 group (flag behavior) later.

Run the binary under several conditions and note what goes to stdout vs stderr. Many
utilities write errors to stderr and results to stdout; some mix them. Count the distinct
exit codes you can provoke: at minimum 0 (success), 1 (minor error), and often 2 (usage
error). These exit codes must each appear in the SRD.

Identify whether the utility reads files, reads stdin, writes files, or writes stdout.
If it writes files, note whether writes are atomic (via a temp file) or in-place. This
determines which shared packages (pkg/sys, pkg/format) it will need.

The surface map takes 30 minutes for a simple utility (wc) and several hours for a
complex one (ls). Do not skip it. Discovering a new flag interaction mid-implementation
is far more expensive than finding it here.

<!-- section: reading-c-source-the-extraction-sequence -->
## Reading C source: the extraction sequence

Work through C source in a fixed order. Skipping steps produces incomplete SRDs.

Step 1 — Locate main(). The comment at the top of main() often describes what the
program does in one sentence. Use it as the SRD problem statement seed. Note the main()
line number in sources.yaml (e.g., srd004-ts records main_line: 550 for cat.c).

Step 2 — Find flag parsing. In GNU coreutils this is getopt_long(); in moreutils it
is Perl's GetOptions(). Read every case in the switch statement. For each flag: record
the short and long name, any argument it takes, what variable it sets, and any
mutually-exclusive combinations. Mutual exclusivity is almost never documented in man
pages but is always enforced in code (e.g., -i and -s in ts.c cause an error_msg and
exit). These become individual R requirements (e.g., "Must exit non-zero when -i and
-s are both given").

Step 3 — Find exit code logic. Search for exit() calls and return statements in main().
In coreutils, a common pattern is "return ok ? EXIT_SUCCESS : EXIT_FAILURE". Note the
line number. Read every condition that sets ok = false or sets a status variable to
EXIT_FAILURE. Each condition is a distinct exit-code requirement in the SRD.

Step 4 — Find default values. Before the getopt_long loop, look for boolean flags
initialized to true or false. These are the defaults. They matter: GNU wc initializes
print_lines, print_words, and print_bytes to false and then sets them all to true only
if no flags were given — this is why the default output is lines + words + bytes. If
you miss this initialization, you will get the flag logic right but the default behavior
wrong.

Step 5 — Find the processing loop. This is the utility's core: the loop that reads
stdin or files and produces output. Note what triggers a flush (fflush in C, Flush in
Go). Note what constitutes a "line" or a "record". Note any locale-sensitive operations
(isspace(), strcoll(), mblen()). Each locale-sensitive operation needs a corresponding
note in the SRD: the differential test must set LC_ALL=C to neutralize locale divergence
between the Go and reference binary outputs.

Step 6 — Find signal handling. Search for signal() or sigaction() calls. In ls, a
SIGPIPE handler suppresses broken-pipe errors when piping to head. A SIGWINCH handler
re-queries terminal width on resize. Each signal handler translates to a requirement in
the SRD for pkg/sys (or wherever signal handling lives). Missing a signal handler means
the re-implementation exits noisily in conditions where the original exits silently.

Step 7 — Find error messages. Search for fprintf(stderr, ...) and perror() calls.
The exact error message text matters less than the conditions that trigger it. Capture
when errors go to stderr vs stdout, and whether an error causes immediate exit or
deferred exit after processing remaining inputs (GNU wc continues processing remaining
files after a read error on one file).

<!-- section: reading-perl-source-the-extraction-sequence -->
## Reading Perl source: the extraction sequence

Perl utilities in moreutils (ts, vidir, chronic) use GetOptions for flag parsing and
die for error exit. The sequence mirrors the C sequence but with Perl idioms.

Use GetOptions to find flags just as you would getopt_long. Note which flags set scalar
variables, which set array variables, and which trigger subroutine callbacks.

die and exit statements are the Perl equivalent of C's exit(). die exits non-zero
by default. Check for eval{} blocks that catch die — these indicate the program
continues after some errors rather than exiting.

Pay attention to use statements. ts uses Time::HiRes for sub-second timestamps and
Date::Parse for -r mode. Each Perl module is a dependency your Go implementation must
replicate using stdlib or a specific algorithm. Document what each module provides and
which SRD requirements it serves. For ts, Time::HiRes::gettimeofday maps to
time.Now().UnixMicro() in Go; Date::Parse maps to a set of timestamp regexes you must
replicate exactly (the regex patterns in the Perl source become literal requirements in
R6.2 of srd004-ts).

Perl's string operations are character-based by default; Go's are byte-based. Any
Perl code that splits on whitespace or counts characters is locale-sensitive. Note these
in the SRD and constrain differential tests to LC_ALL=C.

<!-- section: what-man-pages-do-not-tell-you -->
## What man pages do not tell you

Man pages describe the happy path. Source code reveals the rest. The following
categories almost always require source reading to get right.

Mutually exclusive flag combinations. ls -C and -l conflict; wc -c and -m coexist but
-m takes precedence in output; ts -i and -s are mutually exclusive. Man pages note some
of these; source code notes all of them.

Output column ordering. wc always prints line count before word count before byte count
regardless of the order the user passes -l -w -c. This fixed ordering is in wc.c at
lines 237-247. If you infer the order from the flag order in the man page, you will
get it wrong for combined flags.

Partial-line handling. What happens when stdin ends without a trailing newline? ts
passes partial lines through with a timestamp prefix. wc counts the partial line as one
line. These behaviors are in the processing loop; man pages rarely mention them.

Error continuation vs. error abort. GNU wc continues processing remaining files after
a read error on one file and exits 1 at the end. GNU cat aborts the current file on
read error and moves to the next. These are different behaviors that look identical in
the man page ("exits with status 1 on error").

SIGPIPE silence. Every utility that writes to stdout should suppress SIGPIPE. GNU tools
do this via sigaction; Go programs must do the equivalent via pkg/sys. Without it,
piping to head produces a "broken pipe" error message that the reference binary
suppresses.

Environment variable sensitivity. ts respects TZ for wall-clock timestamps but forces
TZ=GMT internally for elapsed-time formatting in -i and -s modes. grep respects
LC_ALL for character class matching. These environment interactions must be requirements
in the SRD and constraints in the differential test setup.

<!-- section: structuring-the-srd -->
## Structuring the SRD

Once you have completed the extraction sequence, you have raw notes. The SRD structures
them into a numbered, verifiable form. The mapping from raw notes to SRD sections is
mechanical.

The problem field is one paragraph: what gap this utility fills, and what the
re-implementation must achieve. Be specific: "The Go implementation must match the
Homebrew reference binary byte-for-byte on all flag combinations, verified by
differential testing."

Goals (G1, G2, ...) are the major capability areas, each in one sentence starting with
a verb. One goal per flag group is a good starting point. srd004-ts has five goals, one
per flag mode (-i, -s, -m, -r, and default).

Requirements groups (R1, R2, ...) map to the sections of your surface map: default
behavior, flag behavior, output format, error handling, exit codes, environment, and
differential testing. Each group has numbered items (R1.1, R1.2, ...). Each item starts
with "Must" or "Must not" and describes one observable behavior. Avoid compound
requirements: split "must do X and Y" into two items so each can be traced to a test
independently.

Cite source line numbers in requirements when the behavior is non-obvious. srd005-wc
cites wc.c:862 for the default flag initialization and wc.c:237-247 for the output
column ordering. These citations let the next reader verify the requirement without
re-reading the whole source file.

non_goals are equally important as requirements. Every behavior you choose not to
implement should appear here. srd004-ts excludes file input, egrep-style colorization,
and localized date parsing. Without explicit non-goals, implementers will guess and
often guess wrong.

acceptance_criteria (AC1, AC2, ...) are the final gate. Each criterion must be
runnable without ambiguity: an AC for ts says "echo 'hello' | go run ./cmd/ts produces
a line matching '<month> <day> <HH:MM:SS> hello'." If you cannot write a runnable AC
for a requirement, the requirement is too vague — rewrite it.

<!-- section: identifying-shared-library-requirements -->
## Identifying shared library requirements

Some utilities share low-level capabilities: terminal width queries, extended stat
fields, SIGPIPE handling. These capabilities belong in shared packages (pkg/sys,
pkg/format) rather than in each cmd/. During extraction, flag each capability that
appears in more than one utility and file a shared-package SRD.

The signal for a shared capability is repeated source patterns. Every GNU utility that
writes to stdout calls signal(SIGPIPE, SIG_IGN) or installs a sigaction handler.
ls, du, find, cat, and wc all do this. Rather than documenting it in each utility's
SRD, we document it once in srd002-sys under R3 (SIGPIPE handling) and reference it
from each utility SRD.

Similarly, struct stat field divergence between Darwin and Linux (st_mtimespec vs
st_mtim, st_blocks interpretation) appears in every utility that touches file metadata.
srd002-sys R2 covers this once. Each utility SRD references the shared requirement with
a note like "Utility context — ls (ls.c:213): ls needs st_nlink, st_uid, st_gid for -l
format."

Include these utility-context notes in the shared SRD, not in the utility SRD. The
utility SRD remains focused on behavior; the shared SRD shows why the shared capability
exists and which utilities drive each requirement.

<!-- section: difficulty-and-memory-model-classification -->
## Difficulty and memory model classification

After writing the SRD, classify the utility along two axes. These classifications feed
the utility catalog (docs/utilities.yaml) and inform release sequencing.

Difficulty captures implementation effort, which depends on: the number of flags and
their interactions, locale sensitivity, algorithm complexity, and gaps in the target
language's standard library.

Trivial utilities (single syscall, printf output) need no planning. Easy utilities
(line-oriented I/O, simple flags) need a SRD but no shared-library work. Medium
utilities involve non-trivial flag combinations or moderate algorithms but have direct
stdlib support. Hard utilities need custom layout logic or complex state machines.
Very-hard utilities require capabilities that Go's stdlib does not provide: locale-aware
collation (sort, join), external merge sort (sort), fork/exec orchestration with
process groups (xargs -P), or shared-library injection (stdbuf — excluded from our
roadmap entirely for this reason).

Memory model captures how data flows: streaming (constant memory), windowed (bounded
buffer), accumulating (all input in memory), spill-capable (accumulates but spills
to disk), or filesystem-walk (proportional to tree size). Accumulating and spill-capable
utilities need explicit design attention: you must decide the buffer strategy up front
rather than discovering an OOM in testing.

Record both classifications in docs/utilities.yaml under the profile block. They feed
release planning: batch easy streaming utilities together (rel01.1: wc, cat, sponge);
defer very-hard utilities until shared libraries are validated.

<!-- section: differential-testing-as-specification-verification -->
## Differential testing as specification verification

A SRD requirement is not verified until a test fails when the requirement is violated.
Differential testing — running the Go binary and the reference binary on the same inputs
and comparing their outputs — is the most reliable verification mechanism for
re-implementations because it does not require the test author to know the correct output
in advance.

The test harness (pkg/testutils) runs both binaries with identical args, stdin, env,
and working directory. It captures stdout, stderr, and exit code from each and compares
them byte-for-byte after normalization. A test failure reports the triggering input and
both outputs side by side.

During extraction, design the test inputs concurrently with the SRD requirements. For
each requirements group, identify at least one concrete input that exercises it. For ts
R2.3 (subsecond extensions), the test input is a format string like "%.S" and a single
line of stdin; the expected behavior is a timestamp with microsecond precision. Capture
this as a test case in the test suite YAML before implementation begins.

Normalization handles non-determinism. ts output contains wall-clock timestamps that
differ between runs. The TimestampNormalizer in pkg/testutils replaces them with a
fixed placeholder before comparison. When extracting a new utility, identify all
non-deterministic output fields (timestamps, PIDs, random numbers, absolute paths) and
design normalization functions for them. Undiscovered non-determinism causes flaky tests
that obscure real failures.

Set the differential test environment correctly. Locale-sensitive utilities (wc -m,
grep character classes) must run with LC_ALL=C. Timezone-sensitive utilities (ts wall
clock) must run with a fixed TZ. Record these constraints in the test suite YAML under
preconditions so the test is reproducible without knowing the extraction history.

<!-- section: checklist-from-source-to-srd -->
## Checklist: from source to SRD

The following checklist summarizes the full extraction process. Complete every item
before submitting a SRD for review.

Source reading
  - Recorded source repository, commit hash, and source file in sources.yaml
  - Located and read main() entry point
  - Enumerated all flags from getopt_long or GetOptions; noted mutually exclusive pairs
  - Noted all exit() and return paths in main() with their conditions
  - Read the default-value initializations before the flag-parsing loop
  - Read the core processing loop for flush points, partial-line behavior, and
    locale-sensitive operations
  - Searched for signal() and sigaction() calls; noted each signal and its handler
  - Searched for fprintf(stderr) calls; noted error conditions and whether they abort
    or continue
  - Identified any external library or module dependencies (e.g., Time::HiRes,
    Date::Parse) and mapped each to a Go equivalent

Surface map
  - Listed all flags with short form, long form, argument type, and default value
  - Listed all distinct exit codes with their triggering conditions
  - Noted stdin/stdout/stderr usage pattern and flush behavior
  - Identified locale-sensitive operations
  - Identified environment variables read at runtime

SRD
  - problem states the gap and the verification goal
  - Goals (G1...) cover all major flag groups and behavior modes
  - Requirements (R1.1...) start with "Must" or "Must not" and are non-compound
  - Source line numbers cited for non-obvious behaviors
  - Shared capabilities referenced to their shared-package SRD, not duplicated
  - non_goals list every explicit omission
  - acceptance_criteria are runnable without ambiguity

Classification
  - Difficulty assigned (trivial/easy/medium/hard/very_hard) with rationale
  - Memory model assigned (streaming/windowed/accumulating/spill_capable/filesystem_walk)
  - Utility entry in docs/utilities.yaml updated with profile block

Test design
  - At least one test case per requirements group
  - Non-deterministic output fields identified; normalization functions planned
  - Differential test environment constraints (LC_ALL, TZ, PATH) recorded in
    preconditions

<!-- field: references -->
## References

- docs/specs/product-requirements/srd002-sys.yaml — shared syscall library SRD; shows how shared capabilities are extracted and documented separately from utility SRDs.
- docs/specs/product-requirements/srd004-ts.yaml — example SRD extracted from Perl source (ts from moreutils); illustrates Perl-specific extraction patterns and subsecond timestamp handling.
- docs/specs/product-requirements/srd005-wc.yaml — example SRD extracted from C source (wc from coreutils); illustrates column-ordering extraction and locale constraints.
- docs/specs/sources.yaml — catalog of reference repositories; records commit hash, source file, flag-parsing location, and exit-code logic location for each utility.
- docs/utilities.yaml — full utility catalog with difficulty and memory model classifications derived from this extraction process.
