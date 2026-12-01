<!-- managed:begin: the init and onboard profiles write the text down to managed:end and refresh it on a rerun; write your own notes outside it -->
# Agent instructions

This is a program's system repository, run with agent-kernel and the AI-native
scrum process's profiles, vendored in .sdlc-manager. Read README.md first:
it says what the repository holds, how the planning hierarchy nests, and
which skill serves each step of the process.

## Rules

- Every change starts as an issue: file it with the specify skill, take it with the pop or implement skill, and deliver it with the merge skill. Never commit to main directly.
- A change under docs/ is a change of intent: the corpus gate must pass before it merges.
- Run a workflow through its skill: each runs agent-kernel over its profile in .sdlc-manager, and the profile's words fetch the facts and write the tracker. Never read or edit tracker files by hand. The words do the workflow, and the model writes only language (docs/constitutions/design.md D10).
- Every planning document and SRD is Markdown with marker tags, in the format of the release docs/external-pins.yaml pins, and reads back within its schema in .sdlc-manager/schemas, with the fields docs/constitutions/design.md lists for it. Only the tracking database is YAML, each file passing its schema: control/, status/, docs/road-map.yaml, and the issues records under status/issues. After taking a new release, run the upgrade profile to vendor it, add missing files, repair the format, and refresh the skills; the check skill reports what drifted.
- Every figure is Mermaid in a fenced code block inside the Markdown document that shows it. Put no generated image file, and no other diagram source, under docs/.
- When control/trackers.yaml names a tracker_branch of this repository, it is a program of one repository: the tracker lives on that branch. Never check it out, merge it, or base a branch on it.
<!-- managed:end -->

## Building the utilities

Coding agents build go-unix-utils from its specifications, through the issue orchestrator, one admitted issue at a time. The merge checks in control/policy.yaml (`go build ./...`, `go vet ./...` and `go test ./...`) judge the work. The cobbler-generated code it replaces stays at the tag `cobbler-baseline`. Build from the specifications, and do not read that tag.

- `cmd/<name>/` holds one utility: main.go and `<name>_test.go`. The shared packages are under `pkg/`: testutils, sys, format, hashutil, sizeparse, encutil and version. `magefiles/` is the build (srd011).
- Each requirement, use case and test suite is under `docs/specs/`. The issue's story names them.
- Build and test inside the module. Never write Go outside the repository, because `testutils.BuildBinary(t, ".")` builds only packages in the module. Build binaries with `-o bin/<name>`; bin/ is ignored.
- Each cmd/ package's test compares the Go binary with the Homebrew GNU reference (`gcat`, `gls` and so on) through `pkg/testutils.RunDiffTests`. The test calls `exec.LookPath("g<name>")` and `t.Skip`s when the binary is missing, so the tests pass on a machine without the GNU binaries.
- A test that needs a package not yet built skips, so the tree passes its checks as the code arrives.
- Each cmd/ utility that writes to stdout calls `sys.InstallSIGPIPEHandler()` first, as GNU coreutils does when a consumer closes the pipe early.
