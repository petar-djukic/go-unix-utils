#!/usr/bin/env python3
# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
"""File one admitted issue per story, in rank order (GH-5701).

Each issue carries its story's problem, requirements, and acceptance criteria,
and the line `Implements: <story id>`, so issue-list, and the issue
orchestrator through it, finds the issue by story or by epic. The issue-file
word files each one; admission puts it in the active sprint's milestone. A
story that an issue already implements, open or closed, is skipped, so a
second run files nothing.

The issues go to the repository the checkout's origin names (`git remote
get-url origin`), so a clone of a build repository files into that one;
`--project owner/name` overrides it.

Run it from the main checkout, on main, after the stories have merged, with a
token that can write the repository:

    GH_TOKEN=$(gh auth token --user petar-djukic) python3 scripts/file-story-issues.py [--dry-run] [--limit N] [--project owner/name]
"""

import argparse
import glob
import json
import os
import re
import subprocess
import tempfile

ROOT = subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
WORD = ["agent-kernel", "--profile", ".sdlc-manager/agents/issue-file/profile.yaml",
        "--core-root", ".sdlc-manager/agent-core", "--directory", "."]


def section(text, field):
    m = re.search(r"<!-- field: %s[^>]*-->\n## [^\n]+\n\n(.*?)(?=\n<!-- (?:field|req|ac):|\Z)" % field, text, re.S)
    return m.group(1).strip() if m else ""


def story(path):
    text = open(path, encoding="utf-8").read()
    sid = os.path.basename(path)[:-3]
    title = re.search(r'^title: "(.*)"$', text, re.M).group(1).replace('\\"', '"')
    rank = int(re.search(r"^- rank: (\d+)$", text, re.M).group(1))
    reqs = re.findall(r"<!-- req: R\d+\.\d+ -->\n### [^\n]+\n\n(.+?)\n", text)
    criteria = []
    for m in re.finditer(r"<!-- ac: AC\d+ -->\n### AC\d+\n\n(.+?)\n.*?#### Tests\n\n- (.+?)\n.*?#### Applicability\n\n(\S+)", text, re.S):
        criteria.append("%s (test: %s; environment: %s)" % (m.group(1).strip().rstrip("."), m.group(2).strip(), m.group(3)))
    code = re.search(r"^(cmd/[a-z0-9-]+|pkg/[a-z0-9-]+|magefiles)\b", " ".join(reqs)) or \
        re.search(r"\b(cmd/[a-z0-9-]+|pkg/[a-z0-9-]+|magefiles)\b", text)
    return {"id": sid, "title": title, "rank": rank, "problem": section(text, "problem"),
            "parent": re.search(r"^- parent: (\S+)$", text, re.M).group(1),
            "reqs": reqs, "criteria": criteria,
            "spec": "has an SRD, a use case, and a test suite" in title,
            "path": code.group(1) if code else ""}


def specs(text):
    """The specification files the story's problem names, as paths."""
    paths = []
    for m in re.finditer(r"\b(srd\d{3}-[a-z0-9-]*[a-z0-9]|rel\d+\.\d+-uc\d+-[a-z0-9-]*[a-z0-9]|test-rel\d+\.\d+(?:-[a-z0-9]+)?)\b", text):
        ref = m.group(1)
        kind = "software-requirements" if ref.startswith("srd") else "test-suites" if ref.startswith("test-") else "use-cases"
        path = "docs/specs/%s/%s.md" % (kind, ref)
        if os.path.exists(path) and path not in paths:
            paths.append(path)
    return paths


def body(s):
    lines = ["## Description", "", s["problem"], ""]
    if specs(s["problem"]):
        lines += ["The specifications: " + ", ".join("`%s`" % p for p in specs(s["problem"])) + ".", ""]
    lines += ["The story's epic is %s." % s["parent"], "",
             "Implements: %s" % s["id"], "", "## Requirements", ""]
    lines += ["%d. %s" % (i, r) for i, r in enumerate(s["reqs"], 1)]
    lines += ["", "## Acceptance Criteria", ""]
    lines += ["%d. %s" % (i, c) for i, c in enumerate(s["criteria"], 1)]
    return "\n".join(lines) + "\n"


def origin_project():
    """owner/name from the checkout's origin, an https or ssh GitHub URL."""
    url = subprocess.check_output(["git", "remote", "get-url", "origin"], cwd=ROOT, text=True).strip()
    m = re.search(r"github\.com[:/]([^/]+/[^/]+?)(?:\.git)?/?$", url)
    if not m:
        raise SystemExit("origin %r names no GitHub repository; pass --project owner/name" % url)
    return m.group(1)


def implemented(project):
    out = subprocess.check_output(["gh", "issue", "list", "-R", project, "--state", "all", "--limit", "2000",
                                   "--search", "Implements in:body", "--json", "number,body"], text=True)
    done = {}
    for issue in json.loads(out):
        for m in re.finditer(r"^Implements:\s*(\S+)\s*$", issue["body"] or "", re.M):
            done[re.sub(r"\.(md|yaml)$", "", m.group(1).split("/")[-1])] = issue["number"]
    return done


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--dry-run", action="store_true", help="print each request and file nothing")
    ap.add_argument("--limit", type=int, default=0, help="file at most N issues")
    ap.add_argument("--project", default="", help="owner/name to file into; default the origin's")
    args = ap.parse_args()
    project = args.project or origin_project()
    os.chdir(ROOT)
    stories = sorted((story(p) for p in glob.glob("docs/specs/stories/st*.md")), key=lambda s: s["rank"])
    done = {} if args.dry_run else implemented(project)
    filed = 0
    for s in stories:
        if s["id"] in done:
            continue
        if args.limit and filed >= args.limit:
            break
        request = {"project": project, "title": s["title"], "body": body(s)}
        if s["spec"]:
            request["path"] = ["docs/specs/software-requirements", "docs/specs/use-cases", "docs/specs/test-suites"]
        else:
            request["path"] = [s["path"]]
            request["kind"] = "build"
        if args.dry_run:
            print(json.dumps(request, indent=1))
            filed += 1
            continue
        with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
            json.dump(request, f)
        run = subprocess.run(WORD + ["--request", f.name], capture_output=True, text=True)
        os.unlink(f.name)
        report = run.stdout.strip().splitlines()
        result = next((l for l in report if l.startswith("{")), "")
        iid = re.search(r'"iid":(\d+)', result)
        admitted = re.search(r'"admitted":(true|false)', result)
        print("%s #%s admitted=%s%s" % (s["id"], iid.group(1) if iid else "-", admitted.group(1) if admitted else "-",
                                        "" if run.returncode == 0 else " FAILED: " + (run.stderr.strip().splitlines() or [""])[-1][:200]))
        filed += 1
    print("filed %d issue(s)%s" % (filed, " (dry run)" if args.dry_run else ""))


if __name__ == "__main__":
    main()
