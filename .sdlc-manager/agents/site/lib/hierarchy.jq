# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
#
# The hierarchy word's pages (srd048 R8; st018, sdlc-manager#98): a page per
# planning document, the plan as boards, a page per sprint, per scrum, and
# per person, every epic and story on a filterable list, and the site's
# navigator, drawn from the timeline facts, as internal/site's
# hierarchy.go, sprints.go, scrums.go, people.go, lists.go, and nav.go drew
# them.
include "site";
include "pages";

# team_doc(tm; name): the team's docs/NAME in the form the team holds,
# Markdown when its facts say so, else YAML (GH-251).
def team_doc($tm; $name): "docs/\($name).\(if ($tm.form // "") == "md" then "md" else "yaml" end)";

def initiative_repo($tm):
  if ($tm.url // "") == "" then "Its epics and features live in \($tm.scrum), its repository.\n\n"
  else ($tm.url + "/blob/HEAD/") as $blob
    | "Its epics and features live in [\($tm.scrum)](\($tm.url)), its repository, whose [ARCHITECTURE](\($blob)\(team_doc($tm; "ARCHITECTURE"))) says how they are built\(if $tm.vision then " and whose [VISION](\($blob)\(team_doc($tm; "VISION"))) says why" else "" end).\n\n" end;

def source_name: if (.path // "") != "" then .path else .id end;

# issue_components(nodes; tracked): the components the issues of a node and
# of every node under it land in, each once, in the order the plan reaches
# them (GH-2928).
def issue_components($nodes; $tracked):
  def walk: . as $m | (.issues[] | $tracked[.].component // "" | select(. != "")), (.children[] | $nodes[.] | walk);
  reduce walk as $c ({seen: {}, out: []}; ($c | component_key) as $k | if .seen[$k] then . else .seen[$k] = true | .out += [$c] end) | .out;

# node_page(n; nodes; tracked; held; inits; arch): one planning document's
# page (nodePage).
def node_page($nodes; $tracked; $held; $inits; $arch):
  . as $n
  | ($n | issue_components($nodes; $tracked)) as $inferred
  | def link($id): $nodes[$id] as $c | "\(badge($c.kind)) [\($c.title)](\(rel_link($n.page; $c.page))): \($c.status)" + (($c | points_text) as $p | if $p != "" then ", " + $p else "" end);
    def list($title; $none; $ids): "## \($title)\n\n" + (if ($ids | length) == 0 then $none + "\n\n" else ([$ids[] | $tracked[.] | "- \(item_link): \(.status)\n"] | join("")) + "\n" end);
  generated("hierarchy"; "the timeline facts") + ($n | crumbs($nodes)) + "# \($n.title)\n\n"
  + ([badge($n.kind) + " `" + $n.id + "`", $n.status] + [($n.horizon // ""), ($n | release_text), ($n | points_text), ($n.owner // "") | select(. != "")] | join(" · ")) + "\n\n"
  + (if ($n.statement // "") != "" then "> \($n.statement)\n\n" else "" end)
  + (if $n.kind == "epic" then people_line($n.page; $n.people // []) else "" end)
  + ($n | mirror_line) + ($n | authors_line($n.page)) + ($n | reviewer_line($n.page))
  + (if $inits[$n.id] then initiative_repo($inits[$n.id]) else "" end)
  + "## Up\n\n"
  + (if $nodes[$n.parent // ""] != null then "- " + link($n.parent) + "\n\n"
     else "Nothing above it in the plan.\n\n" end)
  + (if $n.kind != "story" then "## Down\n\n" + (if ($n.children | length) == 0 then "Nothing under it yet.\n\n" else ([$n.children[] | "- " + link(.) + "\n"] | join("")) + "\n" end)
     else "" end)
  + list("Sprint Goals"; "No Sprint Goal has selected it or a story under it."; $n.sprint_goals)
  + (if $n.kind == "story" then list("Issues"; "No issue implements it yet."; $n.issues) else "" end)
  + (if $n.kind == "story" or (($n.cites // []) | length) > 0 then
       "## Requirements\n\n" + (if (($n.cites // []) | length) == 0 then "Cites no requirement yet.\n\n" else ([$n.cites[] | "- " + cite_link(.; $n.page; $held) + "\n"] | join("")) + "\n" end)
     else "" end)
  + (if (($n.architecture // []) | length) > 0 or ($inferred | length) > 0 then
       def component($name; $suffix): ($arch[$name | component_key] // null) as $p
         | if $p != null and ($name | contains("://") | not) then "- [\($name)](\(rel_link($n.page; $p)))\($suffix)\n" else "- \($name)\($suffix)\n" end;
       ([($n.architecture // [])[] | component_key] | map({key: ., value: true}) | from_entries) as $seen
       | "## Components\n\n" + ([($n.architecture // [])[] | component(.; "")] + [$inferred[] | select($seen[component_key] | not) | component(.; " (from its issues)")] | join("")) + "\n"
     else "" end)
  + "## Source\n\n"
  + ([(if ($n.source // "") != "" then "- [\($n | source_name)](\($n.source)) on the forge\n" else empty end),
      (($n.path // "") as $p | if ($p | startswith("docs/")) and ($n.id | contains("/") | not) and corpus_has($held; $p | ltrimstr("docs/")) then "- [The site's copy](\(rel_link($n.page; "corpus/" + ($p | ltrimstr("docs/") | corpus_page_of))))\n" else empty end)]
     | if length == 0 then "No forge to link: the repository's origin is not one a browser opens.\n" else join("") end);

# tree_page(nodes): the plan as boards (treePage).
def tree_page($nodes):
  generated("hierarchy"; "the timeline facts") + "# Plan\n\nEvery theme, initiative, epic, feature, and story, each under the document it serves, with its state and points. A team's documents are named for its repository.\n\n"
  + legend + "\n"
  + if ($nodes | length) == 0 then "No planning document yet.\n"
    else (reduce ($nodes | sorted_ids)[] as $id ({text: "", loose: []};
        $nodes[$id] as $n
        | if $nodes[$n.parent // ""] != null then .
          elif $n.kind == "theme" then .text += band($n; $n.children; $nodes) + "\n"
          else .loose += [$id] end)) as $t
      | $t.text
        + (if ($t.loose | length) > 0 then band(null; $t.loose; $nodes) + "\n" else "" end)
    end;

# sprints(facts): the program's sprints, one per release with a sprint
# (sprintsOf).
def iso_week_of: day_seconds | [strftime("%G"), strftime("%V")];
def sprint_weeks($start; $end):
  ($start | iso_week_of) as $s | ($end | iso_week_of) as $e
  | if $s[0] == $e[0] then "W\($s[1])–\($e[1])" else "\($s[0])-W\($s[1])–\($e[0])-W\($e[1])" end;
def sprints($f): [$f.releases[] | select(.sprint != null and (.sprint.start // "") != "" and (.sprint.end // "") != "") | {release: ., page: ("sprints/" + .version + ".md"), title: ("Sprint " + sprint_weeks(.sprint.start; .sprint.end) + ", release " + .version)}];

def points_cell: if .points == 0 then "" else "\(.points_done) of \(.points)" end;
def span_cell: if . == null then "" else "\(.start) to \(.end // "")" end;

def epic_of($nodes): . as $n | (reduce range(0; 64) as $_ ({id: $n.parent, found: null}; if .found != null or $nodes[.id // ""] == null then . elif $nodes[.id].kind == "epic" then .found = $nodes[.id] else .id = $nodes[.id].parent end) | .found);

def sprint_pages($f; $nodes):
  generated("hierarchy"; "the timeline facts") as $head
  | sprints($f) as $sps
  | ($nodes | sorted_ids) as $order
  | def link: "[\(.title)](../\(.page))";
  {"site/sprints/index.md": ($head + "# Sprints\n\nEach sprint of the program, three weeks ending in a release, with the epics and stories planned into it and the Sprint Goals committed for its release.\n\n"
      + (if ($sps | length) == 0 then "No release has a sprint yet.\n" else "| sprint | days | release | status |\n| --- | --- | --- | --- |\n" end)
      + ([$sps[] | .release as $r | "| [\(.title)](\($r.version).md) | \($r.sprint.start) to \($r.sprint.end) | \($r.version) | \($r.status) |\n"] | join("")))}
  + ([$sps[] | . as $sp | .release as $r
      | [$order[] | $nodes[.] | select(.kind == "story" and ((.planned != null and (.planned.start // "") != "" and (.planned.end // "") != "" and .planned.start >= $r.sprint.start and .planned.end <= $r.sprint.end) or (.release // "") == $r.version))] as $stories
      | (reduce $stories[] as $s ({}; ($s | epic_of($nodes)) as $e | if $e != null then .[$e.id] += 1 else . end)) as $in
      | [$order[] | $nodes[.] | select(.kind == "epic" and ((.planned != null and (.planned.start // "") != "" and (.planned.end // "") != "" and .planned.start <= $r.sprint.end and .planned.end >= $r.sprint.start) or ($in[.id] // 0) > 0))] as $epics
      | [$f.items[] | select(.kind == "sprint_goal" and (.release // "") == $r.version)] as $goals
      | {key: ("site/" + $sp.page), value: (
          $head + "# \($sp.title)\n\n\($r.sprint.start) to \($r.sprint.end). Release \($r.version), \($r.status)" + (if ($r.tag // "") != "" then ", tag \($r.tag)" else "" end)
          + ". [The program's timeline](../timeline/index.md) draws it among the others.\n\n"
          + "## Epics\n\n" + (if ($epics | length) == 0 then "No epic is planned in this sprint.\n\n"
              else "| epic | state | points | planned | stories in this sprint |\n| --- | --- | --- | --- | --- |\n" + ([$epics[] | "| \(link) | \(.status) | \(points_cell) | \(.planned | span_cell) | \($in[.id] // 0) |\n"] | join("")) + "\n" end)
          + "## Stories\n\n" + (if ($stories | length) == 0 then "No story is planned into this sprint yet.\n\n"
              else "| story | epic | state | points |\n| --- | --- | --- | --- |\n" + ([$stories[] | "| \(link) | \(epic_of($nodes) | if . == null then "" else link end) | \(.status) | \(points_cell) |\n"] | join("")) + "\n" end)
          + "## Sprint Goals\n\n" + (if ($goals | length) == 0 then "No Sprint Goal is committed for this release yet.\n"
              else "| Sprint Goal | state | stories |\n| --- | --- | --- |\n" + ([$goals[] | "| \(item_link) | \(.status) | \([(.selects // [])[] | if $nodes[.] then ($nodes[.] | link) else . end] | join(", ")) |\n"] | join("")) end))}]
     | from_entries);

# sidebar(nodes; repos; facts; vision): the navigator (sidebarPage).
def sidebar($nodes; $repos; $f; $vision):
  def walk($id; $depth): $nodes[$id] as $n
    | ([range(0; $depth)] | map("  ") | join("")) + "- [\(nav_badge($n.kind))\($n.title)](/\($n.page) \($n.title | tojson))\n"
      + ([$n.children[] | walk(.; $depth + 1)] | join(""));
  generated("hierarchy"; "the timeline facts and the checkouts beside the reports checkout")
  + "- [Overview](/overview.md)\n- [About](/index.md)\n- Program\n"
  + (if $vision then "  - [Vision](/corpus/VISION.md)\n" else "" end)
  + "  - [Status](/status/index.md)\n  - [Road map](/status/road-map.md)\n  - [Requirement history](/history/index.md)\n  - [Corpus](/corpus/index.md)\n"
  + "- [Timeline](/timeline/index.md)\n"
  + (sprints($f) as $sps | if ($sps | length) > 0 then "  - [Sprints](/sprints/index.md)\n" + ([$sps[] | "    - [\(.title)](/\(.page))\n"] | join("")) else "" end)
  + "- [Epics](/epics/index.md)\n- [Stories](/stories/index.md)\n- [Plan](/hierarchy/index.md)\n"
  + ([($nodes | sorted_ids)[] | select($nodes[$nodes[.].parent // ""] == null) | walk(.; 1)] | join(""))
  + ([($f.teams // [])[] | select((.initiative // "") == "")] as $scrums
     | if ($scrums | length) > 0 then "- [Scrums](/scrums/index.md)\n" + ([$scrums[] | "  - [<span class=\"kb kb-scrum\" title=\"Scrum\">S</span> \(.name)](/scrums/\(.name).md \(.name | tojson))\n"] | join("")) else "" end)
  + "- [People](/people/index.md)\n- [Backlog](/backlog/index.md)\n"
  + (if (($f.architecture // []) | length) > 0 then "- [Architecture](/architecture/index.md)\n" + ([$f.architecture[] as $sub | "  - [\($sub.id)](/architecture/\($sub.id).md \($sub.id | tojson))\n" + ([$sub.components[] | "    - [\(.id)](/architecture/\($sub.id)/\(.id).md \(.id | tojson))\n"] | join(""))] | join(""))
       + (if (($f.system // []) | length) > 0 then "  - System\n" + ([$f.system[] | "    - [\(.id)](/architecture/system/\(.id).md \(.id | tojson))\n"] | join("")) else "" end) else "" end)
  + (if ($repos | length) > 0 then "- Repositories\n" + ([$repos[] | if (.url // "") != "" then "  - [\(.name)](\(.url))\n" else "  - \(.name)\n" end] | join("")) else "" end);

# scrums(facts; nodes): each team with what it works on (scrumsIn).
def under($id; $nodes): . as $n | reduce range(0; 64) as $_ ({p: $n.parent, seen: {}, found: false};
  if .found or $nodes[.p // ""] == null or .seen[.p] then . elif .p == $id then .found = true else .seen[.p] = true | .p = $nodes[.p].parent end) | .found;

def scrums($f; $nodes):
  ($nodes | sorted_ids) as $order
  | [($f.teams // [])[] | select((.initiative // "") == "") | . as $t
     | ([$t.repositories[] | repository_name($f.group // "")]) as $names
     | def owns: . as $id | any($names[]; . as $nm | $id | startswith($nm + "/"));
       ([$order[] | select(owns)]) as $own
     | $own as $mine
     | ([$mine[] | select($nodes[.].kind == "story" or $nodes[.].kind == "feature")] | sort_by_rank($nodes)) as $docs
     | ([$mine[] | $nodes[.] | select(.kind == "story")]) as $stories
     | (reduce $mine[] as $id ([]; ($nodes[$id] | if .kind == "epic" then . else epic_of($nodes) end) as $e | if $e != null and (index([$e.id]) | not) then . + [$e.id] else . end) | sort_by_rank($nodes)) as $epics
     | ([$f.items[] | select(.kind == "sprint_goal" and ((.id | split("#")[0]) as $p | $t.repositories | index([$p])))]
        | isort(.[0] as $a | .[1] as $b | if ($a.status == "done") != ($b.status == "done") then $a.status != "done" else ($a.release // "") > ($b.release // "") end)) as $goals
     | $t + {page: ("scrums/" + $t.name + ".md"),
             people: [($f.people // [])[] | select((.scrums // []) | index([$t.name])) | .username],
             reviewer: (last(($f.people // [])[] | select((.reviews // []) | index([$t.name])) | .username) // ""),
             docs: $docs, goals: $goals, epics: $epics, stories: ($stories | length),
             points: ([$stories[].points] | add // 0),
             done: ([$stories[] | select(.status == "done") | .points] | add // 0)}];

def plurals($n; $one): if $n == 1 then "1 " + $one else "\($n) \($one | plural)" end;

def area_links($arch): . as $s | [$s.components[] | . as $c | ($arch[$c | component_key] // null) as $p | if $p != null then "[\($c)](\(rel_link($s.page; $p)))" else $c end] | join(", ");

def scrum_section($board; $empty): if ($board | contains("class=\"board-empty\"")) then $empty + "\n\n" else "<section class=\"scrum-section\">\n" + $board + "</section>\n\n" end;

def scrum_tile:
  . as $s
  | ([$s.goals[] | select(.status != "done")] | length) as $open
  | (if $s.points > 0 then "<span class=\"tile-bar\"><span style=\"width:\($s.done * 100 / $s.points | floor)%\"></span></span>" else "" end) as $bar
  | {work: [plurals($open; "open Sprint Goal"), plurals($s.epics | length; "epic"), plurals($s.stories; "story")], class: "tile-scrum", chip: scrum_badge} as $k
  | "<a class=\"tile \($k.class)\" href=\"\($s.name | esc).md\">\n<span class=\"tile-kind\">\($k.chip)</span>\n<span class=\"tile-title\">\($s.name | esc)</span>\n"
    + "<span class=\"tile-facts\">\(meta(["Product Owner: " + $s.owner]))</span>\n<span class=\"tile-facts\">\(meta([if ($s.people | length) > 0 then "People: " + ($s.people | join(", ")) else "No people recorded" end]))</span>\n"
    + "<span class=\"tile-facts\">\(meta(["Area: " + ($s.components | join(", "))]))</span>\n<span class=\"tile-facts\">\(meta([$k.work | join(" · ")]))</span>\n"
    + "<span class=\"tile-points\">\(if $s.points > 0 then "\($s.done) of \($s.points) points done" else "" end | esc)</span>\($bar)\n</a>\n";

def goals_section($nodes; href):
  . as $s
  | ([$s.goals[] | select(.status != "done")]) as $open
  | (($s.goals | length) - ($open | length)) as $closed
  | "## Sprint Goals\n\n"
    + ([$open[] | "### \(item_link)\n\n" + ([(.status | shown)] + (if (.release // "") != "" then ["release " + .release] else [] end) | join(" · ")) + "\n\n"
        + scrum_section(board_from([(.selects // [])[] | select($nodes[.] != null)]; $nodes; href); "Its Sprint Backlog selects no story yet.")] | join(""))
    + (if ($open | length) == 0 then "No open Sprint Goal in its repositories.\n\n" else "" end)
    + (if $closed > 0 then "Closed:\n\n" + ([$s.goals[($open | length):][] | "- \(item_link), release \(.release)\n"] | join("")) + "\n" else "" end);

def scrum_reviewer_line($from; $reviewer): if $reviewer == "" then "" else "**Reviewer:** \([$reviewer] | person_links($from)).\n\n" end;

def team_page($nodes; $head; $arch):
  . as $s
  | (if ($s.url // "") != "" then "[\($s.scrum)](\($s.url))" else $s.scrum end) as $repo
  | ([$s.repositories[] | select(. != $s.scrum or ($s.apart | not))]) as $code
  | def href: rel_link($s.page; .page) | esc;
  $head + "<div class=\"crumbs\">\n\n[Scrums](\(rel_link($s.page; "scrums/index.md")))\n\n</div>\n\n# \($s.name)\n\n"
  + ([scrum_badge, "Product Owner: " + $s.owner, "subsystem `" + $s.subsystem + "`"] | join(" · ")) + "\n\n"
  + people_line($s.page; $s.people) + scrum_reviewer_line($s.page; $s.reviewer)
  + (if $s.apart then "**Plans in** \($repo): its stories, Sprint Goals, sprint-end summaries, status reports, and team rollup. **Code in** \($code | join(", ")).\n\n"
         else "**Plans and codes in** \($repo)" + (if ($code | length) > 1 then ", with code also in \($code[1:] | join(", "))" else "" end) + ".\n\n" end)
  + "**Area:** \($s | area_links($arch)). A story of this scrum names only these components in its architecture; backlog check warns when one strays outside them.\n\n"
  + (if $s.vision then (if ($s.url // "") != "" then "**Vision:** its [VISION](\($s.url)/blob/HEAD/\(team_doc($s; "VISION"))) says why the team builds what it builds.\n\n" else "**Vision:** its \(team_doc($s; "VISION")) says why the team builds what it builds.\n\n" end) else "" end)
  + (if $s.points > 0 then "\($s.done) of \($s.points) story points done across \(plurals($s.stories; "story")).\n\n" else "" end)
  + ($s | goals_section($nodes; href))
  + "## Epics\n\nThe epics this scrum's features and stories serve, its own and the cross-team epics in the system repository.\n\n"
  + scrum_section(board_from($s.epics; $nodes; href); "No feature or story of this scrum serves an epic yet.")
  + (if ($s.epics | length) > 0 then "| epic | owner | its stories | its points done | the epic's points done |\n| --- | --- | --- | --- | --- |\n"
       + ([$s.epics[] as $id | $nodes[$id] as $e | [$s.docs[] | $nodes[.] | select(.kind == "story" and under($id; $nodes))] as $st
           | "| [\($e.title)](\(rel_link($s.page; $e.page))) | \($e.owner // "") | \($st | length) | \([$st[] | select(.status == "done") | .points] | add // 0) of \([$st[].points] | add // 0) | \($e | points_text) |\n"] | join("")) + "\n" else "" end)
  + "## Stories\n\nThe scrum's own features and stories, in its repository, by state.\n\n"
  + scrum_section(board_from($s.docs; $nodes; href); "No feature or story in its repository yet.");

def scrum_pages($f; $nodes):
  generated("hierarchy"; "the timeline facts and the subsystem SRDs") as $head
  | scrums($f; $nodes) as $scrums
  | arch_pages($f.architecture; $f.system) as $arch
  | {"site/scrums/index.md": ($head + "# Scrums\n\nEach team owns an area of the system, a subsystem and the components its SRD lists, and works the stories in its own repository. Planned work is a separate tree: an epic may span several scrums, each writing the stories for its part. Each scrum's page shows what it works on now.\n\n"
      + (if ($scrums | length) == 0 then "No subsystem SRD declares a team yet.\n" else "<div class=\"tiles\">\n" + ([$scrums[] | scrum_tile] | join("")) + "</div>\n" end))}
  + ([$scrums[] | {key: ("site/" + .page), value: team_page($nodes; $head; $arch)}] | from_entries);

# waiting_on(user; facts): the open issues the planning documents' issues
# records name that the person signs off on and did not write (waitingOn).
def waiting_on($u; $f):
  [$f.items[] as $it | ($it.ledger // [])[] | (if (.reviewer // "") != "" then .reviewer else ($it.reviewer // "") end) as $who
   | select($who == $u and .state != "closed" and ((.who // []) | index([$u]) | not))
   | (if (.url // "") != "" then "[\(.ref)](\(.url))" else .ref end) + ": " + (.title // "")];

def people_pages($f; $nodes):
  generated("hierarchy"; "the timeline facts and control/people.yaml") as $head
  | "people/index.md" as $index
  | ([($f.teams // [])[] | {key: .name, value: true}] | from_entries) as $scrum_names
  | def scrum_links($from): map("[\(.)](\(rel_link($from; "scrums/" + . + ".md")))") | join(", ");
    def epic_links($from): map($nodes[.] as $n | "[\($n.title)](\(rel_link($from; $n.page)))") | join(", ");
    def review_links($from): map(if $scrum_names[.] then "[\(.)](\(rel_link($from; "scrums/" + . + ".md")))" elif $nodes[.] then "[\($nodes[.].title)](\(rel_link($from; $nodes[.].page)))" else "`\(.)`" end) | join(", ");
    def or_none: if . == "" then "none" else . end;
  {($index | "site/" + .): ($head + "# People\n\nWho is on each scrum and epic, as control/people.yaml in the system repository names them. Being named here assigns no one an issue.\n\n"
      + (if (($f.people // []) | length) == 0 then "No one is recorded yet. `sdlc-manager people allocate` names a person on a scrum or an epic.\n" else "| person | scrums | epics | reviews |\n| --- | --- | --- | --- |\n" end)
      + ([($f.people // [])[] | (.username | person_page) as $page
          | "| [\(.username)](\(rel_link($index; $page))) | \((.scrums // []) | scrum_links($index) | or_none) | \((.epics // []) | epic_links($index) | or_none) | \((.reviews // []) | review_links($index) | or_none) |\n"] | join("")))}
  + ([($f.people // [])[] | (.username | person_page) as $page | waiting_on(.username; $f) as $waiting
      | {key: ("site/" + $page), value: ($head + "<div class=\"crumbs\">\n\n[People](\(rel_link($page; $index)))\n\n</div>\n\n# \(.username)\n\n"
          + "**Scrums:** \((.scrums // []) | scrum_links($page) | or_none).\n\n**Epics:** \((.epics // []) | epic_links($page) | or_none).\n\n**Reviews:** \((.reviews // []) | review_links($page) | or_none).\n"
          + "\n**Wrote:** \((.wrote // []) | review_links($page) | or_none).\n"
          + (if ($waiting | length) > 0 then "\n## Waiting on your sign-off\n\nOpen issues you sign off on, as the issues records in the planning documents hold them.\n\n" + ([$waiting[] | "- " + . + "\n"] | join("")) else "" end))}]
     | from_entries);

# list_rows(kind; nodes): one level's documents for its list (listRows).
def doc_repository: if (.id | contains("/")) then (.id | dir) else ((.source // "") | url_ref) as $r | if $r != null and $r.project != "" then ($r.project | base) else "system" end end;

def walk_issues($nodes): (.ledger // [])[], (.children[] | $nodes[.] | walk_issues($nodes));

def list_rows($kind; $nodes):
  [$nodes[] | select(.kind == $kind)]
  | isort(.[0] as $a | .[1] as $b | ($a | doc_repository) as $ra | ($b | doc_repository) as $rb | if $ra != $rb then $ra < $rb else rank_less($a; $b) end)
  | map(. as $n | [$n | walk_issues($nodes)] as $issues
      | ((($n.people // []) + [$issues[] | (.who // [])[]]) | unique) as $who
      | ($n | if .kind == "epic" then . else epic_of($nodes) end) as $e
      | {id: $n.id, title: $n.title, repository: ($n | doc_repository), state: $n.status} + opt("release"; $n.release // "") + opt("horizon"; $n.horizon // "")
        + opt("owner"; $n.owner // "") + opt("who"; $who) + {points: $n.points, points_done: $n.points_done} + opt("below"; $n | below($nodes))
        + opt("statement"; $n.statement // "") + {open_issues: ([$issues[] | select(.state != "closed")] | length), closed_issues: ([$issues[] | select(.state == "closed")] | length)}
        + (if $e != null and $e.id != $n.id then {epic: $e.id, epic_title: $e.title} else {} end));

# go_json: a value as Go's json.Marshal writes it, compact, <, >, and &
# escaped.
def go_json: tojson | go_escape;

def list_index($folder; $kind; $title; $rows; $f):
  (levels[$kind].label | ascii_downcase) as $noun
  | generated("hierarchy"; "the timeline facts") + "# \($title)\n\n"
  + "As the planning documents held them on \($f.today), when this page was generated.\n\n"
  + (if (($f.unread // []) | length) > 0 then "No checkout of \($f.unread | join(", ")) here, so what they hold may be missing; sdlc-manager checkouts lays them down.\n\n" else "" end)
  + (if ($rows | length) == 0 then "No \($noun) yet. A \($noun) appears here once its document is in a repository with a checkout beside the system's, and the timeline word has read it.\n\n" else "" end)
  + "Every \($noun) of the plan, read from the checkouts, never the tracker. The board's columns are the plan's states: future, active, and done. Open is anything not done, closed is done, and it filters by repository, state, release, owner, and who; the tables are the forge's view of the same rows.\n\n"
  + "<iframe class=\"timeline\" src=\"\($folder)/\($folder).html?embed=1\" title=\"The \($title | ascii_downcase), filterable\"></iframe>\n"
  + ([[["Open", "No \($noun) is open.", [$rows[] | select(.state != "done")]], ["Closed", "No \($noun) is closed.", [$rows[] | select(.state == "done")]]][] as [$heading, $none, $rs]
     | "\n## \($heading)\n\n"
       + if ($rs | length) == 0 then $none + "\n"
         else "| \($noun) | state | repository | release | owner | points | issues | " + (if $kind == "story" then "epic |\n" else "under it |\n" end) + "| --- | --- | --- | --- | --- | --- | --- | --- |\n"
           + ([$rs[] | (if $kind == "story" then (if (.epic // "") != "" then "[\(.epic_title)](\(rel_link($folder + "/index.md"; "hierarchy/" + .epic + ".md")))" else "" end) else (.below // "") end) as $last
               | "| [\(.title)](\(rel_link($folder + "/index.md"; "hierarchy/" + .id + ".md"))) | \(.state) | \(.repository) | \(.release // "") | \(.owner // "") | \(.points_done) of \(.points) | \(.open_issues) open, \(.closed_issues) closed | \($last) |\n"] | join(""))
         end] | join(""));

# fill(template; fields): a page's template with its fields in place, as
# text/template fills {{.Name}}, and its one {{- if .Stories}} block kept
# or dropped.
def fill($tmpl; $fields; $stories):
  ($tmpl | if $stories then gsub("\n\\{\\{- if \\.Stories\\}\\}(?<k>(.|\n)*?)\n\\{\\{- end\\}\\}"; .k) else gsub("\n\\{\\{- if \\.Stories\\}\\}(.|\n)*?\n\\{\\{- end\\}\\}"; "") end) as $t
  | reduce ($fields | to_entries[]) as $e ($t; split("{{." + $e.key + "}}") | join($e.value));

def list_pages($folder; $kind; $title; $nodes; $f; $tmpl):
  list_rows($kind; $nodes) as $rows
  | {("site/\($folder)/index.md"): list_index($folder; $kind; $title; $rows; $f),
     ("site/\($folder)/\($folder).html"): fill($tmpl; {Title: $title, Noun: ($title | ascii_downcase), Data: ({today: $f.today, kind: $kind, rows: $rows} | go_json)}; $kind == "story")};

# hierarchy_pages(facts; repos; held; templates): every page the hierarchy
# word writes, keyed by its path under the reports checkout, and the
# nodes' facts (HierarchyPages, ScrumPages, PeoplePages, ListPages).
def hierarchy_pages($f; $repos; $held; $lists):
  nodes($f) as $nodes
  | tracked($f) as $tracked
  | ([($f.teams // [])[] | select((.initiative // "") != "") | {key: .initiative, value: .}] | from_entries) as $inits
  | arch_pages($f.architecture; $f.system) as $arch
  | {pages: (([$nodes[] | {key: ("site/" + .page), value: node_page($nodes; $tracked; $held; $inits; $arch)}] | from_entries)
       + {"site/hierarchy/index.md": tree_page($nodes)}),
     sprints: sprint_pages($f; $nodes),
     scrums: scrum_pages($f; $nodes),
     people: people_pages($f; $nodes),
     epics: list_pages("epics"; "epic"; "Epics"; $nodes; $f; $lists),
     stories: list_pages("stories"; "story"; "Stories"; $nodes; $f; $lists),
     sidebar: sidebar($nodes; $repos; $f; ($held["VISION.md"] // false)),
     data: [($nodes | sorted_ids)[] | $nodes[.] | (del(.page, .children, .sprint_goals, .issues, .people)) + {page: $nodes[.id].page, children: $nodes[.id].children, sprint_goals: $nodes[.id].sprint_goals, issues: $nodes[.id].issues} + opt("people"; $nodes[.id].people // [])]};
