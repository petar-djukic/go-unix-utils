# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
#
# The site's views of the timeline facts (st018, sdlc-manager#98): the
# gantt charts and the self-contained HTML timeline (srd048 R5), the
# architecture pages (R9), the backlog (R10), and the overview (GH-128), as
# internal/site's gantt.go, html.go, architecture.go, backlog.go, and
# overview.go drew them.
include "site";
include "pages";
include "hierarchy";

# --- gantt (srd048 R5) ---

def mermaid_text: gsub(":"; " -") | gsub("#"; " ") | gsub(";"; ",") | gsub("\n"; " ");
def mermaid_id: "t_" + gsub("[^A-Za-z0-9_]"; "_");
def day_after: (day_seconds + 86400 | seconds_day);

def drawable: [.[] | select(.planned != null and (.planned.start // "") != "" and (.planned.end // "") != "")];

def tick_weeks($releases; $sections):
  ([($releases[] | select(.sprint != null and (.sprint.end // "") != "") | [.sprint.end, .sprint.end]), ($sections[].items[] | [.planned.start, .planned.end])]) as $spans
  | if ($spans | length) == 0 then 1
    else ([$spans[][0]] | min) as $first | ([$spans[][1]] | max) as $last
      | (((($last | day_seconds) - ($first | day_seconds)) / 86400 / 7 | floor) + 1) as $weeks
      | ([1, (($weeks + 11) / 12 | floor)] | max) end;

def gantt($title; $releases; $sections):
  ([$sections[] | .title | mermaid_text | length] | max // 0) as $width
  | "```mermaid\n---\nconfig:\n  gantt:\n    leftPadding: \([[75, 7 * $width + 20] | max, 320] | min)\n---\ngantt\n"
  + "    title \($title | mermaid_text)\n    dateFormat YYYY-MM-DD\n    axisFormat %G-W%V\n    tickInterval \(tick_weeks($releases; $sections))week\n    weekday monday\n"
  + ([$releases[] | select(.sprint != null and (.sprint.end // "") != "")] as $ms
     | if ($ms | length) > 0 then "    section Releases\n" + ([$ms[] | "    \("Release " + .version | mermaid_text) :milestone, \("release " + .version | mermaid_id), \(.sprint.end), 0d\n"] | join("")) else "" end)
  + ([$sections[] | "    section \(.title | mermaid_text)\n" + ([.items[] | "    \(.id + " " + .title | mermaid_text) :\(if .status == "done" then "done, " elif .status == "active" then "active, " else "" end)\(.id | mermaid_id), \(.planned.start), \(.planned.end | day_after)\n"] | join(""))] | join(""))
  + "```\n";

# charts(title; releases; sections): the sections as charts of at most 30
# tasks each, a section kept in one chart where it fits (charts).
def charts($title; $releases; $sections):
  (reduce $sections[] as $s ({groups: [], cur: [], rows: 0};
     reduce range(0; 1000) as $_ (. + {items: ($s.items | drawable)};
       if (.items | length) == 0 then .
       else (if .rows > 0 and .rows + (.items | length) > 30 then .groups += [.cur] | .cur = [] | .rows = 0 else . end)
         | ([(.items | length), 30 - .rows] | min) as $take
         | .cur += [{title: $s.title, items: .items[:$take]}] | .rows += $take | .items = .items[$take:]
         | if .rows == 30 then .groups += [.cur] | .cur = [] | .rows = 0 else . end end)
     | del(.items))
   | if (.cur | length) > 0 then .groups + [.cur] else .groups end) as $groups
  | if ($groups | length) == 0 then "Nothing on the timeline has planned days yet.\n"
    else [$groups | to_entries[] | (if ($groups | length) > 1 then "\n## Part \(.key + 1) of \($groups | length)\n\n" else "" end)
           + gantt(if ($groups | length) > 1 then "\($title), part \(.key + 1) of \($groups | length)" else $title end; $releases; .value)] | join("") end;

def gantt_open:
  embed("timeline"; "The program's interactive timeline")
  + "\nThe [interactive timeline](program.html) above draws every item, with the plan as it stood at each corpus tag to compare; the charts below are the forge's view of the same plan.\n\n";

def gantt_pages($f):
  generated("gantt"; "the timeline facts") as $gen
  | ([$f.items[] | select(.kind == "initiative")]) as $initiatives
  | (reduce $f.items[] as $it ({}; if ($it.parent // "") != "" then .[$it.parent] += [$it] else . end)) as $children
  | {"site/timeline/gantt/program.md": ($gen + "# Program timeline\n\nEach initiative's planned days on the sprint axis, with each release at the end of its sprint. Done, active, and future items are drawn as such; each initiative's own page draws its epics, features, and stories.\n\n"
      + gantt_open + charts("Initiatives"; $f.releases; [{title: "Initiatives", items: $initiatives}])
      + (if ($initiatives | length) > 0 then "\n## Initiatives\n\n" else "" end)
      + ([$initiatives[] | "- [\(.id)](\(.id).md): \(.title)\n"] | join("")))}
  + ([$initiatives[] as $in
      | def walk($id): ($children[$id] // [])[] | ., walk(.id);
        {key: "site/timeline/gantt/\($in.id).md", value: ($gen + "# \($in.title)\n\nThe planned days of \($in.id)'s epics, features, and stories on the sprint axis, each epic a section, with each release at the end of its sprint. [The program's timeline](program.md).\n\n"
          + gantt_open + charts($in.id; $f.releases; [($children[$in.id] // [])[] as $top | {title: $top.id, items: ([$top] + [walk($top.id)])}]))}]
     | from_entries);

# timeline_html(facts; plans; template): the interactive timeline, the
# plan now inlined and each corpus tag's plan named (TimelineHTML).
def timeline_html($f; $plans; $tmpl):
  ([$f.releases[] | select(.sprint != null and (.sprint.start // "") != "") | .sprint.start] | min // "") as $origin
  | {today: $f.today, origin: $origin, releases: $f.releases,
     items: [$f.items[] | {id, kind, title} + opt("parent"; .parent // "") + {status} + opt("release"; .release // "") + opt("planned"; .planned) + opt("actual"; .actual)
       + (if (.points // 0) != 0 then {points} else {} end) + (if (.points_done // 0) != 0 then {points_done} else {} end) + opt("rank"; .rank // "") + opt("url"; .url // "")
       + opt("selects"; .selects // []) + opt("depends_on"; .depends_on // []) + opt("due"; .due // [])],
     plans: $plans} as $data
  | fill($tmpl; {Title: "Program timeline", Data: ($data | go_json)}; false);

# --- architecture (srd048 R9) ---

def lifecycle:
  if .state == "actual" then (if (.tag // "") != "" then "actual as of " + .tag else "actual" end)
  elif .state == "in_transition" then (if (.release // "") != "" then "in transition, its work lands in release " + .release else "in transition" end)
  elif .state == "intended" then (if .deferred then "intended, deferred" else "intended" end)
  else "not declared by the system's ARCHITECTURE" end;

def subsystem_state:
  if any(.components[]; .state == "in_transition") then "in transition"
  else ([.components[] | select(.state == "actual" or .state == "intended")]) as $judged
    | if ($judged | length) > 0 and all($judged[]; .state == "actual") then "actual" else "intended" end end;

def contract_line($page; $held):
  if . == null then ""
  else (if (.team // "") != "" then "\(.team)'s \(.path)" else .path end) as $label
    | if (.path | startswith("docs/")) and (.team // "") == "" and corpus_has($held; .path | ltrimstr("docs/")) then "[\($label)](\(rel_link($page; "corpus/" + (.path | ltrimstr("docs/") | corpus_page_of))))"
      elif ((.source // "") | startswith("https://") or startswith("http://")) then "[\($label)](\(.source))"
      else $label end end;

def owner_line($page):
  if (.initiative // "") != "" then "Its repository is [\(.initiative)](\(rel_link($page; "hierarchy/" + .initiative + ".md")))'s, an initiative's: its epics and features are on the plan under it."
  elif (.team // "") != "" then "The scrum owning it is [\(.team)](\(rel_link($page; "scrums/" + .team + ".md")))."
  else "" end;

def cites_component($c): (.kind as $k | hierarchy_kinds | index([$k])) and any((.architecture // [])[]; (contains("://") | not) and (component_key == ($c | component_key)));

def doc_line($page): "\(badge(.kind)) [\(.title)](\(rel_link($page; "hierarchy/" + .id + ".md"))): \(.status)" + (if .points > 0 then ", \(.points_done) of \(.points) points" else "" end);

# cited_by(page; component; facts): the planning documents whose
# architecture citations name the component (citedBy).
def cited_by($page; $component; $f):
  [$f.items[] | select(cites_component($component))] as $cited
  | "## Cited by\n\n" + if ($cited | length) == 0 then "No planning document cites it yet.\n\n" else ([$cited[] | "- " + doc_line($page) + "\n"] | join("")) + "\n" end;

# work_section(page; component; facts): each planning document whose
# issues land in the component, its issues beneath it, then the issues
# implementing no document the plan holds (GH-2928).
def work_section($page; $component; $f):
  ([$f.items[] | select(.kind as $k | hierarchy_kinds | index([$k])) | {key: .id, value: .}] | from_entries) as $docs
  | (reduce ($f.items[] | select(.kind == "issue" and (.component // "") != "" and ((.component | component_key) == ($component | component_key)))) as $it ({};
      (if $docs[$it.parent // ""] != null then $it.parent else "" end) as $p | .[$p] += [$it])) as $by_doc
  | "## Work\n\n" + if ($by_doc | length) == 0 then "No issue lands in it yet.\n"
    else ([($by_doc | keys | sort)[] | select(. != "") as $id | "- " + ($docs[$id] | doc_line($page)) + "\n" + ([$by_doc[$id][] | "  - \(item_link): \(.status)\n"] | join(""))] | join(""))
      + (if ($by_doc[""] // [] | length) > 0 then "- Issues implementing no story the plan holds\n" + ([$by_doc[""][] | "  - \(item_link): \(.status)\n"] | join("")) else "" end) + "\n" end;

def architecture_pages($f; $held):
  generated("architecture"; "the timeline facts") as $gen
  | {"site/architecture/index.md": ($gen + "# Architecture\n\nThe system's subsystems and their components, as the registry's subsystem SRDs declare them: each component with its lifecycle state and its contract, the component SRD its repository holds. The plan says what is being built; these pages say what it is built into, and the citations join them.\n\n"
      + "## The system\n\n"
      + (if $held["ARCHITECTURE.md"] then "- [ARCHITECTURE](../corpus/ARCHITECTURE.md): the intended state, whose components these pages place\n\n" else "- ARCHITECTURE: the system repository holds none the site copies\n\n" end)
      + "## Subsystems\n\n"
      + (if (($f.architecture // []) | length) == 0 then "No subsystem SRD declares one yet.\n"
         else [$f.architecture[] as $sub | "- [\($sub.id)](\($sub.id).md)" + (if ($sub.owner // "") != "" then ": " + $sub.owner else "" end) + "\n"
                + ([$sub.components[] | "  - [\(.id)](\($sub.id)/\(.id).md): \(lifecycle)\n"] | join(""))] | join("")
           + (if (($f.system // []) | length) > 0 then "\n## System components\n\nThe components the system's ARCHITECTURE declares that no subsystem SRD registers, so no scrum owns them yet.\n\n"
                + ([$f.system[] | "- [\(.id)](system/\(.id).md): \(lifecycle)\n"] | join("")) else "" end) end))}
  + ([($f.architecture // [])[] as $sub | ("architecture/" + $sub.id + ".md") as $page
      | {key: ("site/" + $page), value: ($gen + "<div class=\"crumbs\">\n\n[Architecture](\(rel_link($page; "architecture/index.md")))\n\n</div>\n\n# \($sub.id)\n\n"
          + (["subsystem", ($sub | subsystem_state)] + (if ($sub.owner // "") != "" then [$sub.owner] else [] end) | join(" · ")) + "\n\n"
          + ($sub | owner_line($page) | if . != "" then . + "\n\n" else "" end)
          + "## Contract\n\n" + ($sub.contract | contract_line($page; $held) | if . != "" then "- " + . + ": the subsystem SRD, declaring the subsystem, its owner, and its components\n\n" else "Its subsystem SRD is not read; the facts' notes say why.\n\n" end)
          + "## Components\n\n" + (if ($sub.components | length) == 0 then "Its SRD lists no component yet.\n" else "" end)
          + ([$sub.components[] | "- [\(.id)](\(rel_link($page; "architecture/" + $sub.id + "/" + .id + ".md"))): \(lifecycle)\n"] | join("")))}] | from_entries)
  + ([($f.architecture // [])[] as $sub | $sub.components[] as $c | ("architecture/" + $sub.id + "/" + $c.id + ".md") as $page
      | ([$f.items[] | select(cites_component($c.id))]) as $cited
      | {key: ("site/" + $page), value: ($gen + "<div class=\"crumbs\">\n\n[Architecture](\(rel_link($page; "architecture/index.md"))) › [\($sub.id)](\(rel_link($page; "architecture/" + $sub.id + ".md")))\n\n</div>\n\n# \($c.id)\n\n"
          + (["component", ($c | lifecycle)] + (if ($c.repository // "") != "" then ["in " + $c.repository] else [] end) | join(" · ")) + "\n\n"
          + "## Up\n\n- [\($sub.id)](\(rel_link($page; "architecture/" + $sub.id + ".md"))), its subsystem\n\n"
          + ($sub | owner_line($page) | if . != "" then . + "\n\n" else "" end)
          + "## Contract\n\n" + ($c.contract | contract_line($page; {}) | if . != "" then "- " + . + ": the component SRD, whose items its stories cite\n\n" else "Its repository holds no component SRD yet; its software requirements still sit in a subsystem SRD, which a story cites where they live.\n\n" end)
          + cited_by($page; $c.id; $f) + work_section($page; $c.id; $f))}]
     | from_entries)
  + ([($f.system // [])[] as $c | ("architecture/system/" + $c.id + ".md") as $page
      | {key: ("site/" + $page), value: ($gen + "<div class=\"crumbs\">\n\n[Architecture](\(rel_link($page; "architecture/index.md"))) › System\n\n</div>\n\n# \($c.id)\n\n"
          + "component · \($c | lifecycle) · declared by the system's ARCHITECTURE\n\n"
          + "## Up\n\n- [Architecture](\(rel_link($page; "architecture/index.md"))): no subsystem SRD registers it, so no scrum owns it yet\n\n"
          + "## Contract\n\n" + (if $held["ARCHITECTURE.md"] then "- [ARCHITECTURE](\(rel_link($page; "corpus/ARCHITECTURE.md"))): the system's, declaring it\n\n" else "- docs/ARCHITECTURE.yaml in the system repository, declaring it\n\n" end)
          + cited_by($page; $c.id; $f) + work_section($page; $c.id; $f))}]
     | from_entries);

# --- backlog (srd048 R10) ---

def days_between($from; $to):
  if ($from | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}$") | not) or ($to | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}$") | not) then ""
  else ((($to | day_seconds) - ($from | day_seconds)) / 86400 | floor) as $d
    | if $d <= 0 then "under a day" elif $d == 1 then "1 day" else "\($d) days" end end;

def backlog_rows($f):
  ($f.items | map({key: .id, value: .}) | from_entries) as $by
  | ($f.releases | map({key: .version, value: .}) | from_entries) as $release
  | [$f.items[] | select((.ledger // []) | length > 0) as $it
     | (reduce range(0; 64) as $_ ({cur: $it, found: null, stop: false};
          if .stop or .found != null then . elif .cur.kind == "epic" then .found = .cur elif (.cur.parent // "") == "" or $by[.cur.parent] == null then .stop = true else .cur = $by[.cur.parent] end) | .found) as $epic
     | (($release[$it.release // ""] // null) as $r | if $r != null and $r.sprint != null and ($r.sprint.end // "") != "" then "release \($r.version), by \($r.sprint.end)" else "" end) as $projected
     | $it.ledger[]
     | {ref} + opt("url"; .url // "") + opt("title"; .title // "") + {repository: (.ref | split("#")[0])} + opt("who"; .who // [])
       + opt("opened"; .opened // "") + opt("closed"; .closed // "") + {state: (.state // "")}
       + (if (.closed // "") != "" then opt("days"; days_between(.opened // ""; .closed)) else opt("days"; days_between(.opened // ""; $f.today)) + opt("projected"; $projected) end)
       + {story: (if $it.kind != "epic" then $it.id else "" end), story_title: (if $it.kind != "epic" then $it.title else "" end)}
       + (if $epic != null then {epic: $epic.id, epic_title: $epic.title} else {} end)]
  | sort_by((if .state != "closed" then 0 else 1 end), .ref);

def backlog_index($rows; $f):
  ([$rows[] | select((.closed // "") == "")]) as $open | ([$rows[] | select((.closed // "") != "")]) as $closed
  | def cell: (if (.url // "") != "" then "[\(.ref)](\(.url))" else .ref end) as $issue
    | (if .story != "" then "[\(.story_title)](../hierarchy/\(.story).md)" else "none" end) as $story
    | (if (.epic // "") != "" then "[\(.epic_title)](../hierarchy/\(.epic).md)" else "" end) as $epic
    | [$issue, $story, $epic];
  generated("backlog"; "the timeline facts") + "# Backlog\n\n"
  + "As the planning documents held it on \($f.today), when this page was generated.\n\n"
  + (if (($f.unread // []) | length) > 0 then "No checkout of \($f.unread | join(", ")) here, so what they hold may be missing; sdlc-manager checkouts lays them down.\n\n" else "" end)
  + (if ($rows | length) == 0 then "No issue is recorded yet. An issue appears here once it names a story or epic in an Implements line and the record has been written, which the merge and site skills do, and sdlc-manager backlog record does by hand.\n\n" else "" end)
  + "Every issue the stories and epics record (srd045 R4.4), across the program's repositories, open and closed, read from the checkouts, never the tracker. The board's columns are the record: to do is open with nobody on it, in progress is open with someone, done is closed; it filters by repository, state, and who, and the tables are the forge's view of the same record.\n\n"
  + "<iframe class=\"timeline\" src=\"backlog/backlog.html?embed=1\" title=\"The backlog board, filterable\"></iframe>\n"
  + "\n## Open\n\n"
  + (if ($open | length) == 0 then "No recorded issue is open.\n"
     else "| issue | title | who | opened | open for | projected | story | epic |\n| --- | --- | --- | --- | --- | --- | --- | --- |\n"
       + ([$open[] | cell as $c | "| \($c[0]) | \(.title // "") | \((.who // []) | join(", ")) | \(.opened // "") | \(.days // "") | \(.projected // "") | \($c[1]) | \($c[2]) |\n"] | join("")) end)
  + "\n## Closed\n\n"
  + (if ($closed | length) == 0 then "No recorded issue has closed.\n"
     else "| issue | title | who | opened | closed | took | story | epic |\n| --- | --- | --- | --- | --- | --- | --- | --- |\n"
       + ([$closed[] | cell as $c | "| \($c[0]) | \(.title // "") | \((.who // []) | join(", ")) | \(.opened // "") | \(.closed // "") | \(.days // "") | \($c[1]) | \($c[2]) |\n"] | join("")) end)
  + (if ($rows | length) == 0 then "\nA story records its issues once sdlc-manager backlog record runs in its scrum repository (srd045 R4.4).\n" else "" end);

def backlog_pages($f; $tmpl):
  backlog_rows($f) as $rows
  | {"site/backlog/index.md": backlog_index($rows; $f),
     "site/backlog/backlog.html": fill($tmpl; {Title: "Backlog", Data: ({today: $f.today, rows: $rows} | go_json)}; false)};

# --- overview (GH-128) ---

def tile($nodes):
  ([.children[] | select($nodes[.].kind == "epic")] | length) as $epics
  | (if .points > 0 then (.points_done * 100 / .points | floor) else 0 end) as $pct
  | "<a class=\"tile state-\(.status | esc)\" href=\"\(.page)\">\n<span class=\"tile-kind\">\(badge("initiative"))</span>\n<span class=\"tile-title\">\(.title | esc)</span>\n<span class=\"tile-state\">\(.status | shown)</span>\n"
    + "<span class=\"tile-bar\"><span style=\"width:\($pct)%\"></span></span>\n<span class=\"tile-points\">\(.points_done) of \(.points) points</span>\n"
    + "<span class=\"tile-facts\">\([(.horizon // ""), release_text, "\($epics) epics"] | map(select(. != "") | esc) | join(" · "))</span>\n</a>\n";

def overview_page($f; $name; $vision):
  nodes($f) as $nodes
  | generated("overview"; "the timeline facts") + "# \($name)\n\n"
  + (if $vision != "" then "\($vision) — [the program's vision](corpus/VISION.md).\n\n" else "" end)
  + "As of \($f.today). [Status](status/index.md) · [Road map](status/road-map.md) · [Plan](hierarchy/index.md) · [Scrums](scrums/index.md) · [People](people/index.md) · [Timeline](timeline/index.md) · [Requirement history](history/index.md)\n\n"
  + "## Timeline\n\n" + embed("timeline"; "The program's interactive timeline") + "\n"
  + "[Open the interactive timeline](timeline/gantt/program.html) on its own page, with the plan as it stood at each corpus tag to compare.\n\n"
  + "## Initiatives\n\n"
  + ([($nodes | sorted_ids)[] | $nodes[.] | select(.kind == "initiative")] as $ins
     | if ($ins | length) == 0 then "No initiative yet.\n\n" else "<div class=\"tiles\">\n" + ([$ins[] | tile($nodes)] | join("")) + "</div>\n\n" end)
  + "## Releases\n\n"
  + (if ($f.releases | length) == 0 then "No release on the road map yet.\n"
     else "| release | status | sprint | tag |\n| --- | --- | --- | --- |\n" + ([$f.releases[] | "| \(.version) | \(.status) | \(if .sprint then .sprint.start + " to " + .sprint.end else "" end) | \(.tag // "") |\n"] | join("")) end);
