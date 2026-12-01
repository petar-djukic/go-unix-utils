#!/usr/bin/env python3
# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
"""Write go-unix-utils' planning hierarchy from its corpus (GH-5701).

One theme, one initiative, a foundation epic for the shared packages, and one
epic per utility, with its stories. Everything comes from the SRDs, the use
cases, the test suites, docs/utilities.yaml, and docs/road-map.yaml, so no
model drafts the documents one by one. The documents are Markdown with marker
tags, in the format of the templates the backlog-template word prints.

- A utility with an SRD gets one story per run of consecutive requirement
  groups of at most SPLIT_ITEMS items. A smaller SRD gets one story.
- A utility with no SRD gets one story, which writes its SRD, use case, and
  test suite.
- Stories are ranked foundation first, then in road-map release order, then
  the utilities with no SRD in catalog order.

The script rewrites docs/specs/{themes,initiatives,epics,stories} and removes
the planning documents it no longer writes, so a second run changes nothing.
It needs python3 and yq on PATH. Run it from anywhere in the repository:

    python3 scripts/plan-hierarchy.py
"""

import collections
import glob
import json
import os
import re
import subprocess

ROOT = subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
SPECS = os.path.join(ROOT, "docs", "specs")
AUTHOR = "petar-djukic"
OWNER = "technical program manager"
SPLIT_ITEMS = 12      # an SRD past SPLIT_ITEMS + 4 items splits into runs of groups
HORIZON = "2026-W49..2027-W13"
FOUNDATION_HORIZON = "2026-W49..2026-W50"
UTILITY_HORIZON = "2026-W50..2027-W13"
THEME = "th001-unix-utilities"
INITIATIVE = "in001-agent-built-parity"
FOUNDATION = "ep001-foundation"
# A story cites its SRD's requirement groups by URL pinned to a tag (design.md
# D9). cobbler-baseline is the first tag whose SRDs are Markdown.
CITE = "https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/%s.md#%s"
DUE = '"2027-04-02"'   # the end of HORIZON

# The shared SRDs, in the order the foundation builds them, and where each
# one's code goes.
SHARED = [
    ("testutils", "pkg/testutils"),
    ("sys", "pkg/sys"),
    ("format", "pkg/format"),
    ("hashutil", "pkg/hashutil"),
    ("sizeparse", "pkg/sizeparse"),
    ("encutil", "pkg/encutil"),
    ("version", "cmd/version"),
    ("magefiles", "magefiles"),
]
REPO_NAMES = {"coreutils": "GNU coreutils", "moreutils": "moreutils",
              "grep": "GNU grep", "findutils": "GNU findutils"}

HEADER = ("<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->\n"
          "<!-- SPDX-License-Identifier: MIT -->\n")


def yq_json(path):
    return json.loads(subprocess.check_output(["yq", "-o=json", ".", path], text=True))


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


def name_of(value):
    """A catalog name as written: yq reads true and false as booleans."""
    return str(value).lower() if isinstance(value, bool) else str(value)


def poss(s):
    return s + "'" if s.endswith("s") else s + "'s"


def front(text, key):
    m = re.search(r"^%s: *(.*)$" % key, text, re.M)
    return m.group(1).strip().strip('"') if m else ""


def points(items):
    for limit, p in ((3, 1), (6, 2), (10, 3), (16, 5)):
        if items <= limit:
            return p
    return 8


def quote(s):
    return '"' + s.replace("\\", "\\\\").replace('"', '\\"') + '"'


def span(groups):
    return groups[0][0] if len(groups) == 1 else "%s to %s" % (groups[0][0], groups[-1][0])


# ---------------------------------------------------------------- the corpus

def load_srds():
    """Each SRD but srd001-system, by name: its id, title, and groups."""
    srds = {}
    for path in sorted(glob.glob(os.path.join(SPECS, "software-requirements", "srd*.md"))):
        sid = os.path.basename(path)[:-3]
        name = re.sub(r"^srd\d+-", "", sid)
        if name == "system":
            continue
        text = read(path)
        groups = []
        for m in re.finditer(r"^<!-- req: (R\d+) -->\n## R\d+ - (.+)$", text, re.M):
            n = len(re.findall(r"<!-- req: %s\.\d+ -->" % m.group(1), text))
            groups.append((m.group(1), m.group(2).strip(), n))
        srds[name] = {"id": sid, "title": front(text, "title"), "groups": groups}
    return srds


def load_use_cases():
    """Each use case's id, release, and the SRD it names most."""
    cases = {}
    for path in sorted(glob.glob(os.path.join(SPECS, "use-cases", "*.md"))):
        uid = os.path.basename(path)[:-3]
        named = collections.Counter(re.findall(r"\b(srd\d{3}-[a-z0-9-]*[a-z0-9])\b", read(path)))
        cases[uid] = {"release": uid.split("-")[0], "srd": named.most_common(1)[0][0] if named else ""}
    return cases


def load_suites():
    """The test suites by release."""
    suites = collections.defaultdict(list)
    for path in sorted(glob.glob(os.path.join(SPECS, "test-suites", "*.md"))):
        suites[front(read(path), "release")].append(os.path.basename(path)[:-3])
    return suites


# ----------------------------------------------------------- the documents

def context(fields):
    out = ['<!-- field: context | form: "tree" -->', "## Context", ""]
    for key, value in fields:
        if isinstance(value, list):
            if value:
                out.append("- %s:" % key)
                out += ["  1. " + v for v in value]   # the tree form numbers each item 1.
        elif value != "":
            out.append("- %s: %s" % (key, value))
    return "\n".join(out) + "\n"


def cites(srd, part):
    return [CITE % (srd, g[0].lower()) for g in part]


def document(doc_id, title, ctx, problem, goals, groups, non_goals, criteria, due=None):
    """groups: [(title, [item text])]; criteria: [(text, [req ids], [tests])]."""
    out = ["---", "id: " + doc_id, "title: " + quote(title), "status: to_be_agreed",
           "authors: " + AUTHOR, "---", HEADER, context(ctx),
           "<!-- field: problem -->", "## Problem", "", problem, "",
           "<!-- field: goals -->", "## Goals", ""]
    out += ["- G%d: %s" % (i + 1, g) for i, g in enumerate(goals)]
    out.append("")
    for g, (gtitle, items) in enumerate(groups, 1):
        out += ["<!-- req: R%d -->" % g, "## R%d - %s" % (g, gtitle), ""]
        if due:
            out += ['<!-- field: applicability | form: "tree" -->', "### Applicability", "", "- due: " + due, ""]
        for i, item in enumerate(items, 1):
            out += ["<!-- req: R%d.%d -->" % (g, i), "### R%d.%d" % (g, i), "", item, ""]
    out += ["<!-- field: non_goals -->", "## Non-goals", ""]
    out += ["- " + n for n in non_goals]
    out += ["", "<!-- field: acceptance_criteria -->", "## Acceptance criteria", ""]
    for a, (text, traces, tests) in enumerate(criteria, 1):
        out += ["<!-- ac: AC%d -->" % a, "### AC%d" % a, "", text, "",
                "<!-- field: traces -->", "#### Traces", ""]
        out += ["- [%s](#%s)" % (t, t.lower().replace(".", "")) for t in traces]
        out += ["", "<!-- field: tests -->", "#### Tests", ""]
        out += ["- " + t for t in tests]
        out += ["", "<!-- field: applicability -->", "#### Applicability", "", "local", ""]
    return "\n".join(out).rstrip("\n") + "\n"


def main():
    catalog = []
    for repo in yq_json(os.path.join(ROOT, "docs", "utilities.yaml"))["repositories"]:
        for u in repo["utilities"]:
            catalog.append({"name": name_of(u["name"]), "repo": repo["id"],
                            "brew": str(u.get("homebrew_binary") or "g" + name_of(u["name"])),
                            "description": (u.get("description") or "").strip()})
    road = yq_json(os.path.join(ROOT, "docs", "road-map.yaml"))
    srds, cases, suites = load_srds(), load_use_cases(), load_suites()
    shared = {name for name, _ in SHARED}
    by_srd_id = {s["id"]: name for name, s in srds.items()}
    known = {u["name"] for u in catalog}

    # The utilities with an SRD in road-map order; then any the road map
    # misses, in catalog order; then the utilities with no SRD.
    order, place = [], {}
    for rel in road["releases"]:
        for uc in rel.get("use_cases") or []:
            case = cases.get(uc["id"])
            name = by_srd_id.get(case["srd"]) if case else None
            if name and name not in shared:
                place.setdefault(name, []).append(uc["id"])
                if name not in order:
                    order.append(name)
    extra = [n for n in sorted(srds) if n not in shared and n not in order]
    order += [u["name"] for u in catalog if u["name"] in extra]
    order += sorted(n for n in extra if n not in known)
    unspecified = [u for u in catalog if u["name"] not in srds]
    info = {u["name"]: u for u in catalog}
    for name in order:
        info.setdefault(name, {"name": name, "repo": "coreutils", "brew": "g" + name,
                               "description": srds[name]["title"].split(":", 1)[-1].strip()})

    docs = {}   # path relative to docs/specs -> text
    stories = []  # (id, epic, kind, payload)

    def story_id(name, k=None):
        return "st%03d-%s%s" % (len(stories) + 1, name, "" if k is None else "-%d" % k)

    def related(name):
        ucs = place.get(name) or [u for u, c in sorted(cases.items()) if c["srd"] == srds[name]["id"]]
        rels = []
        for u in ucs:
            rels.append(u)
        for rel in sorted({cases[u]["release"] for u in ucs}):
            rels += suites.get(rel, [])
        return ucs, rels

    def runs(groups):
        if sum(g[2] for g in groups) <= SPLIT_ITEMS + 4:
            return [groups]
        out, cur = [], []
        for g in groups:
            if cur and sum(x[2] for x in cur) + g[2] > SPLIT_ITEMS:
                out.append(cur)
                cur = []
            cur.append(g)
        return out + [cur]

    # The foundation's stories.
    foundation_stories = []
    for name, where in SHARED:
        s = srds[name]
        parts = runs(s["groups"])
        prev = None
        for k, part in enumerate(parts, 1):
            sid = story_id(name, k if len(parts) > 1 else None)
            stories.append((sid, FOUNDATION, "shared", (name, where, part, prev, len(parts))))
            foundation_stories.append(sid)
            prev = sid

    # Each utility's epic and stories.
    epics = []
    for i, name in enumerate(order + [u["name"] for u in unspecified], 2):
        epics.append(("ep%03d-%s" % (i, name), name))
    epic_of = {name: eid for eid, name in epics}
    first_story = {}
    for name in order:
        s = srds[name]
        parts = runs(s["groups"])
        prev = None
        for k, part in enumerate(parts, 1):
            sid = story_id(name, k if len(parts) > 1 else None)
            stories.append((sid, epic_of[name], "utility", (name, part, prev, len(parts))))
            first_story.setdefault(name, sid)
            prev = sid
    for u in unspecified:
        sid = story_id(u["name"])
        stories.append((sid, epic_of[u["name"]], "spec", (u["name"],)))
        first_story[u["name"]] = sid
    rank = {sid: r for r, (sid, _, _, _) in enumerate(stories, 1)}
    by_epic = collections.defaultdict(list)
    for sid, eid, _, _ in stories:
        by_epic[eid].append(sid)

    # The theme.
    docs["themes/%s.md" % THEME] = document(
        THEME, "Unix utilities in Go, byte for byte with GNU",
        [("owner", OWNER), ("horizon", HORIZON)],
        "Scripts and pipelines lean on GNU coreutils, moreutils, grep, and findutils, whose behaviour is fixed by decades of use. go-unix-utils reimplements them in Go, and the only proof of a reimplementation is that it behaves as GNU does: the same stdout, stderr, and exit code on the same input. The specifications are written from the C and Perl sources, and the code is built from them by coding agents, so the program also measures which agents and models can build software from specifications alone.",
        ["Every utility in docs/utilities.yaml is a Go command that matches its GNU reference byte for byte."],
        [("The utilities", ["Each catalog utility's work is planned and delivered under this theme, through in001-agent-built-parity."])],
        ["Utilities outside the four source repositories the catalog names."],
        [("The planning hierarchy lists every catalog utility under an epic of the initiative.", ["R1.1"], ["backlog-list"])])

    # The initiative.
    n_utils = len(order) + len(unspecified)
    docs["initiatives/%s.md" % INITIATIVE] = document(
        INITIATIVE, "Coding agents build every utility at byte-for-byte parity with GNU, through the issue orchestrator, and the runs compare agents and models",
        [("owner", OWNER), ("horizon", HORIZON), ("parent", THEME)],
        "Cobbler generated the earlier code; it is retired, and its output is kept at the tag cobbler-baseline. The code is now built from the specifications by CLI coding agents that mesh-intelligence/examples' issue-orchestrator runs on one admitted issue at a time, on a model the run names. The merge checks (go build, go vet, and go test, whose differential tests compare each utility with its GNU g-binary) are the only judge of an agent's work, so the same issues measure what each agent and model can build.",
        ["Every catalog utility matches GNU byte for byte, built by coding agents from its SRD.",
         "Each orchestrator run records the agent, the model, the outcome, and the tokens, so agents and models can be compared on the same epics."],
        [("Parity", ["The foundation epic, %s, builds the shared packages first." % FOUNDATION,
                     "Each of the %d utilities has an epic, whose stories trace its SRD, use case, and test suite." % n_utils]),
         ("The agents", ["Each story's issues are admitted and carry its Implements line, so the orchestrator lists them by story or by epic in rank order.",
                         "The merge checks alone decide what an agent's branch merges."])],
        ["Hand-written Go: a person writes the specifications, and the agents write the code.",
         "Reading the cobbler-baseline code while building."],
        [("Every epic's stories are merged, and go test ./... passes against the GNU binaries.", ["R1.1", "R1.2"], ["go test ./..."]),
         ("Each orchestrator run's report names the agent, the model, the outcome, and the tokens of each issue.", ["R2.1", "R2.2"], ["issue-orchestrator report"])],
        due=DUE)

    # The foundation epic.
    shared_items = ["%s, %s, as %s specifies (%s)." % (w, srds[n]["title"].split(":", 1)[-1].strip().lower(), srds[n]["id"],
                    ", ".join(s for s in by_epic[FOUNDATION] if re.match(r"st\d+-%s(-\d+)?$" % n, s)))
                    for n, w in SHARED]
    docs["epics/%s.md" % FOUNDATION] = document(
        FOUNDATION, "The shared packages and the build every utility depends on",
        [("owner", OWNER), ("horizon", FOUNDATION_HORIZON), ("parent", INITIATIVE)],
        "Every utility's tests run through pkg/testutils' differential harness, and most utilities use pkg/sys and pkg/format; the checksum, size, and encoding utilities share pkg/hashutil, pkg/sizeparse, and pkg/encutil. They come first, so the utility epics build on them. The tree holds no code: the agents build these from their SRDs.",
        ["The shared packages, cmd/version, and the magefiles are built from their SRDs and pass the merge checks."],
        [("The shared packages", shared_items)],
        ["Any utility's own behaviour, which its epic holds."],
        [("go test ./pkg/... passes, and the build's targets run.", ["R1.%d" % i for i in range(1, len(SHARED) + 1)], ["go test ./pkg/..."])])

    # The utility epics.
    for eid, name in epics:
        u = info[name]
        ref = REPO_NAMES.get(u["repo"], u["repo"])
        desc = u["description"].rstrip(".")
        if name in srds:
            s = srds[name]
            ucs, rels = related(name)
            where = ", ".join(rels) if rels else s["id"]
            items = ["cmd/%s meets %s %s (%s): %s." % (name, s["id"], span(part), sid, "; ".join(g[1] for g in part))
                     for sid, (_, part, _, _) in [(x[0], x[3]) for x in stories if x[1] == eid]]
            docs["epics/%s.md" % eid] = document(
                eid, "%s matches %s %s byte for byte" % (name, poss(ref), name),
                [("owner", OWNER), ("horizon", UTILITY_HORIZON), ("parent", INITIATIVE)],
                "%s %s: %s. go-unix-utils' %s is specified by %s, with %s, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands." % (poss(ref), name, desc, name, s["id"], where),
                ["cmd/%s's stdout, stderr, and exit code match %s's on every case %s specifies." % (name, u["brew"], s["id"])],
                [(name, items)],
                ["What %s leaves out." % s["id"]],
                [("go test ./cmd/%s/... passes against %s." % (name, u["brew"]), ["R1.%d" % i for i in range(1, len(items) + 1)], ["go test ./cmd/%s/..." % name])])
        else:
            docs["epics/%s.md" % eid] = document(
                eid, "%s matches %s %s byte for byte" % (name, poss(ref), name),
                [("owner", OWNER), ("horizon", UTILITY_HORIZON), ("parent", INITIATIVE)],
                "%s %s: %s. go-unix-utils has no SRD for %s yet, so its first story writes the SRD, use case, and test suite from %s source; the stories that build it follow from the SRD." % (poss(ref), name, desc, name, poss(ref)),
                ["%s is specified from %s source and built to match %s byte for byte." % (name, poss(ref), u["brew"])],
                [(name, ["%s has an SRD, a use case, and a test suite (%s)." % (name, first_story[name]),
                         "cmd/%s meets its SRD, in stories drafted once the SRD exists." % name])],
                ["Behaviour the SRD leaves out."],
                [("The SRD, use case, and test suite pass the check.", ["R1.1"], ["check"]),
                 ("go test ./cmd/%s/... passes against %s." % (name, u["brew"]), ["R1.2"], ["go test ./cmd/%s/..." % name])])

    # The stories.
    for sid, eid, kind, payload in stories:
        if kind == "shared":
            name, where, part, prev, nparts = payload
            s = srds[name]
            ucs, rels = related(name)
            title = "%s meets %s %s: %s" % (where, s["id"], span(part), "; ".join(g[1] for g in part))
            docs["stories/%s.md" % sid] = document(
                sid, title,
                [("owner", OWNER), ("parent", eid),
                 ("as_a", "coding agent building a go-unix-utils utility"),
                 ("i_want", "%s built as %s %s specifies" % (where, s["id"], span(part))),
                 ("so_that", "the utilities build on one shared, tested implementation"),
                 ("points", points(sum(g[2] for g in part))), ("rank", rank[sid]),
                 ("cites", cites(s["id"], part)),
                 ("depends_on", [prev] if prev else [])],
                "%s (%s) is specified by %s%s. It has no code yet, and this story builds %s %s%s." % (
                    where, s["title"].split(":", 1)[-1].strip(), s["id"],
                    ", with the use case and test suite %s" % ", ".join(rels) if rels else "", s["id"], span(part),
                    "" if nparts == 1 else ", part of the package's %d stories" % nparts),
                ["%s meets %s %s." % (where, s["id"], span(part))],
                [("%s %s" % (s["id"], span(part)), ["%s meets %s %s: %s (%d items)." % (where, s["id"], g[0], g[1], g[2]) for g in part])],
                ["The requirement groups of %s outside %s, which the package's other stories hold." % (s["id"], span(part))] if nparts > 1 else ["What %s leaves out." % s["id"]],
                [("go test ./%s/... passes, covering %s %s." % (where, s["id"], g[0]), ["R1.%d" % i], ["go test ./%s/..." % where])
                 for i, g in enumerate(part, 1)])
        elif kind == "utility":
            name, part, prev, nparts = payload
            s, u = srds[name], info[name]
            ucs, rels = related(name)
            title = "%s meets %s %s: %s" % (name, s["id"], span(part), "; ".join(g[1] for g in part))
            docs["stories/%s.md" % sid] = document(
                sid, title,
                [("owner", OWNER), ("parent", eid),
                 ("as_a", "user of %s %s" % (poss(REPO_NAMES.get(u["repo"], u["repo"])), name)),
                 ("i_want", "a Go %s that behaves as %s does for %s" % (name, u["brew"], "; ".join(g[1] for g in part))),
                 ("so_that", "the Go %s replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes" % name),
                 ("points", points(sum(g[2] for g in part))), ("rank", rank[sid]),
                 ("cites", cites(s["id"], part)),
                 ("depends_on", [prev] if prev else [])],
                "%s specifies %s %s, and %s give the flow and the differential cases. This story %s cmd/%s to meet %s %s, and its tests compare it with %s." % (
                    s["id"], name, span(part), "the use case and test suite (%s)" % ", ".join(rels) if rels else "its use case and test suite",
                    "builds" if prev is None else "extends", name, s["id"], span(part), u["brew"]),
                ["cmd/%s matches %s byte for byte on %s %s." % (name, u["brew"], s["id"], span(part))],
                [("%s %s" % (s["id"], span(part)), ["cmd/%s meets %s %s: %s (%d items)." % (name, s["id"], g[0], g[1], g[2]) for g in part])],
                ["The requirement groups of %s outside %s, which %s's other stories hold." % (s["id"], span(part), name)] if nparts > 1 else ["What %s leaves out." % s["id"]],
                [("cmd/%s's differential tests for %s %s pass against %s." % (name, s["id"], g[0], u["brew"]), ["R1.%d" % i], ["go test ./cmd/%s/..." % name])
                 for i, g in enumerate(part, 1)])
        else:
            (name,) = payload
            u = info[name]
            ref = REPO_NAMES.get(u["repo"], u["repo"])
            docs["stories/%s.md" % sid] = document(
                sid, "%s has an SRD, a use case, and a test suite, written from %s source" % (name, poss(ref)),
                [("owner", OWNER), ("parent", eid),
                 ("as_a", "coding agent building go-unix-utils"),
                 ("i_want", "an SRD, a use case, and a test suite for %s, read from %s source" % (name, poss(ref))),
                 ("so_that", "%s can be built and tested against %s as the other utilities are" % (name, u["brew"])),
                 ("points", 3), ("rank", rank[sid])],
                "%s %s (%s) has no SRD in go-unix-utils. The utilities' specifications are written from the C or Perl source, not the man page, cataloguing every flag, exit code, signal, and edge case (README, Methodology)." % (poss(ref), name, u["description"].rstrip(".")),
                ["%s's behaviour is specified well enough to build and test it against %s." % (name, u["brew"])],
                [("The specification", [
                    "docs/specs/software-requirements/srdNNN-%s.md, at the next free SRD number, specifies %s from %s source, in the SRD format the other utilities' SRDs follow." % (name, name, poss(ref)),
                    "A use case gives %s's end-to-end flow, and a test suite gives its differential cases, each tracing the SRD's criteria." % name,
                    "The issue's comment proposes %s's road-map release: the road map is a person's to change." % name])],
                ["Building cmd/%s, which the stories drafted from the SRD hold." % name],
                [("The SRD, use case, and test suite pass the check.", ["R1.1", "R1.2"], ["check"]),
                 ("The issue names the proposed release.", ["R1.3"], ["review"])])

    # Write, and remove what this run no longer writes.
    for kind in ("themes", "initiatives", "epics", "stories"):
        os.makedirs(os.path.join(SPECS, kind), exist_ok=True)
        for path in glob.glob(os.path.join(SPECS, kind, "*.md")):
            rel = os.path.relpath(path, SPECS)
            if os.path.basename(path) != "README.md" and rel not in docs:
                os.remove(path)
    for rel, text in docs.items():
        path = os.path.join(SPECS, rel)
        if not os.path.exists(path) or read(path) != text:
            with open(path, "w", encoding="utf-8") as f:
                f.write(text)
    counts = collections.Counter(rel.split("/")[0] for rel in docs)
    print("wrote %s; %d utilities with an SRD, %d without" % (
        ", ".join("%d %s" % (counts[k], k) for k in ("themes", "initiatives", "epics", "stories")),
        len(order), len(unspecified)))


if __name__ == "__main__":
    main()
