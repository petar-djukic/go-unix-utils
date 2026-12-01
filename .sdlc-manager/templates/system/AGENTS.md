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
