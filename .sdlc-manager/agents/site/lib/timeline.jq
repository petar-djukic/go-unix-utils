# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
#
# The timeline facts (srd048 R3; st018, sdlc-manager#96): one item per
# initiative, epic, feature, story, Sprint Goal, and issue on the sprint
# axis, computed from the sources the timeline word's sh glue reads, the
# YAML documents, the road map, the sprint-end summaries, the registry, and
# the tracker, as internal/timeline's Make and internal/site's Facts did.
include "site";
include "architecture";

# doc: a hierarchy document read from its YAML, with the fields the facts
# carry (hierarchy.Parse). Its id is <team>/<id> for a team's copy.
def doc:
  . as $src | ($src.data // {}) as $d | ($d.context // {}) as $c
  | ($src.rel | base | sub("\\.(md|yaml)$"; "")) as $file
  | {
      id: (if ($src.team // "") != "" then $src.team + "/" + ($d.id | str) else ($d.id | str) end),
      own_id: ($d.id | str),
      team: ($src.team // ""),
      kind: ($file | kind_of),
      title: ($d.title | str),
      status: ($d.status | str),
      owner: ($c.owner | str),
      issue: ($c.issue | str),
      issue_url: ($c.issue_url | str),
      reviewer: ($d.reviewer | str),
      authors: ($d.authors | names),
      horizon: ($c.horizon | str),
      parent: ($c.parent | str),
      links: ([("blocked_by", "depends_on", "relates_to", "duplicates") as $k | {key: $k, value: ($c[$k] | list)} | select(.value != [])] | from_entries),
      as_a: ($c.as_a | str), i_want: ($c.i_want | str), so_that: ($c.so_that | str),
      points: ($c.points | str), rank: ($c.rank | str),
      cites: ($c.cites | list),
      architecture: ($c.architecture | list),
      due: ([($d.requirements // {}) | to_entries[] | select((.value.applicability.due // "") | str | . != "") | {group: .key, date: (.value.applicability.due | str)}]
            | sort_by((.group | ltrimstr("R") | tonumber? // 0), .group)),
      issues: ($d.issues // {}),
      path: $src.path, rel: $src.rel, root: ($src.root // ""), origin: ($src.origin // "")
    };

def points_value: (.points | trim | tonumber? // 0) | if type == "number" and . == floor then . else 0 end;

# widen(a; b): the span covering both; an open end stays open.
def widen($a; $b):
  if $a == null then {start: $b.start} + opt("end"; $b.end)
  else ({start: (if $b.start < $a.start then $b.start else $a.start end)}
        + (if ($a.end // "") != "" and (($b.end // "") == "" or $b.end > $a.end) then opt("end"; $b.end) else opt("end"; $a.end) end))
  end;

def article: if . != "" and (.[0:1] | test("[aeiouAEIOU]")) then "an" else "a" end;

# deps: a planning document's depends_on and blocked_by links, as the facts
# name items (docDeps).
def deps:
  (.id | if contains("/") then dir else "" end) as $team
  | [(.links.depends_on // [])[], (.links.blocked_by // [])[]
     | trim | select(. != "")
     | if contains("://") then linked_id
       elif $team != "" and (contains("/") | not) then $team + "/" + .
       else . end]
  | uniq;

# span text helpers
def span_obj: if . == null then null else {start: .start} + opt("end"; .end) end;

# make: the timeline (timeline.Make) from {as_of, today, docs, releases,
# done, landed, goals, issues}.
def make:
  . as $in
  | ($in.releases // []) as $releases
  | ($releases | map({key: .version, value: .}) | from_entries) as $by_version
  | ($in.docs | map({key: .id, value: .}) | from_entries) as $by_id
  | (reduce $in.docs[] as $d ({}; if $by_id[$d.parent] != null then .[$d.parent] += [$d.id] else . end)) as $children
  | (reduce ($in.goals // [])[] as $g ({}; reduce ($g.stories // [])[] as $s (.; if has($s) then . else .[$s] = $g.release end))) as $selected
  | def horizon($id):
      (reduce range(0; 64) as $_ ({id: $id, seen: {}, found: null};
        if .found != null or .id == null or .id == "" or $by_id[.id] == null or .seen[.id] then .
        else ($by_id[.id].horizon | week_range) as $w
          | .seen[.id] = true
          | if $w != null then .found = $w else .id = $by_id[.id].parent end
        end) | .found);
    def lands_in($end): first($releases[] | select(.sprint != null and .sprint.end >= $end)) // null;
    def item($id; $seen):
      $by_id[$id] as $d
      | {id: $d.id, kind: $d.kind, title: $d.title, parent: $d.parent, status: "future",
         architecture: $d.architecture, cites: $d.cites, horizon: $d.horizon, owner: $d.owner, rank: $d.rank,
         source: ($in.sources[$d.id] // ""), path: ($in.paths[$d.id] // ""), depends_on: ($d | deps), due: $d.due,
         points: 0, points_done: 0, planned: null, actual: null, release: "", tag: ""}
      | if $d.kind == "story" and $d.i_want != "" then .statement = "As \($d.as_a | article) \($d.as_a), I want \($d.i_want), so that \($d.so_that)." else . end
      | if $seen[$id] then .
        elif $d.kind == "story" then
          .points = ($d | points_value)
          | ($selected[$d.id] // "") as $release0
          | ($in.done[$d.id] // null) as $v
          | (if $v != null then
               .status = "done" | .points_done = .points
               | (if $release0 == "" then $v else $release0 end) as $release
               | (($in.landed[$v] // "") | if . == "" and ($by_version[$v].sprint // null) != null then $by_version[$v].sprint.end else . end) as $end
               | (if ($by_version[$release].sprint // null) != null then .actual = ({start: $by_version[$release].sprint.start} + opt("end"; $end))
                  elif $end != "" then .actual = {start: $end, end: $end}
                  else . end)
               | .release_pick = $release
             else .release_pick = $release0 end)
          | (if $by_version[.release_pick] != null then .release = $by_version[.release_pick].version | .tag = ($by_version[.release_pick].tag // "") | .planned = $by_version[.release_pick].sprint else . end)
          | del(.release_pick)
          | (if .planned == null then .planned = horizon($d.id) else . end)
        else
          ($d.horizon | week_range) as $own
          | ($children[$d.id] // []) as $kids
          | reduce $kids[] as $k ({it: ., under: null, done: 0, agreed: 0};
              item($k; $seen + {($id): true}) as $c
              | .it.points += $c.points | .it.points_done += $c.points_done
              | (if $by_id[$k].status == "agreed" then .agreed += 1 | (if $c.status == "done" then .done += 1 else . end) else . end)
              | (if $c.planned != null then .under = widen(.under; $c.planned) else . end)
              | (if $c.actual != null then .it.actual = widen(.it.actual; $c.actual) else . end))
          | . as $r
          | $r.it
          | .planned = (if $own != null then $own elif $r.under != null then $r.under else horizon($d.id) end)
          | (if $r.agreed > 0 and $r.done == $r.agreed then .status = "done"
             elif .actual != null then .actual = {start: .actual.start} else . end)
          | (if .planned != null then (lands_in(.planned.end)) as $rel | (if $rel != null then .release = $rel.version | .tag = ($rel.tag // "") else . end) else . end)
        end
      | (($d.kind != "story") or (.release != "")) as $placed
      | if .status != "done" and $d.status == "agreed" and $placed and .planned != null and .planned.start <= $in.today then .status = "active" else . end;
    [$in.docs[] | item(.id; {})]
    + [($in.goals // [])[] as $g
       | {id: $g.ref, kind: "sprint_goal", title: $g.title, release: $g.release, status: "future", url: $g.url, selects: $g.stories,
          points: 0, points_done: 0, tag: "", planned: null, actual: null}
       | (if $by_version[$g.release] != null then .tag = ($by_version[$g.release].tag // "") | .planned = $by_version[$g.release].sprint else . end)
       | (if ($g.created // "") != "" then .actual = {start: $g.created[:10]} else . end)
       | if ($g.closed // "") != "" then .status = "done" | .actual = ((.actual // {start: ""}) + {end: $g.closed[:10]})
         elif .planned != null and .planned.start <= $in.today then .status = "active" else . end]
    + (($releases | reduce .[] as $r ({}; .[$r.version] = $r | if ($r.milestone // "") != "" then .[$r.milestone] = $r else . end)) as $by_milestone
       | [($in.issues // [])[] as $i
          | {id: $i.ref, kind: "issue", title: $i.title, parent: $i.story, status: "future", url: $i.url, depends_on: $i.depends_on, component: ($i.component // ""),
             points: 0, points_done: 0, release: "", tag: "", planned: null, actual: null}
          | (if $by_milestone[$i.milestone] != null then .release = $by_milestone[$i.milestone].version | .tag = ($by_milestone[$i.milestone].tag // "") | .planned = $by_milestone[$i.milestone].sprint else . end)
          | (if ($i.created // "") != "" then .actual = {start: $i.created[:10]} else . end)
          | if ($i.closed // "") != "" then .status = "done" | .actual = ((.actual // {start: ""}) + {end: $i.closed[:10]})
            elif .actual != null and .actual.start <= $in.today then .status = "active" else . end])
  | sort_by(.id);

# item_out: an item with Go's field order, the empty ones left out.
def item_out:
  {id, kind, title} + opt("parent"; .parent) + {status} + opt("architecture"; .architecture) + opt("component"; .component) + opt("cites"; .cites)
  + opt("release"; .release) + opt("tag"; .tag) + opt("planned"; .planned | span_obj) + opt("actual"; .actual | span_obj)
  + {points, points_done} + opt("url"; .url) + opt("horizon"; .horizon) + opt("owner"; .owner) + opt("rank"; .rank)
  + opt("statement"; .statement) + opt("source"; .source) + opt("path"; .path) + opt("selects"; .selects)
  + opt("depends_on"; .depends_on) + opt("ledger"; .ledger) + opt("issue"; .issue)
  + opt("issue_url"; .issue_url) + opt("authors"; .authors) + opt("reviewer"; .reviewer)
  + opt("approved_by"; .approved_by) + opt("approved_at"; .approved_at) + opt("due"; .due);

def release_out: {version, status} + opt("tag"; .tag) + opt("milestone"; .milestone) + opt("items"; .items) + opt("sprint"; .sprint | span_obj);

# releases(road_map; milestones): the road map's releases on the sprint
# axis, each sprint from the ISO weeks its milestone names, else the dates
# of the program's milestone of that title (Releases).
def releases($milestones):
  [(.releases // [])[]
   | {version: (.version | str), status: (.status | str), tag: (.release.publication.tag | str), milestone: (.release.publication.milestone | str), items: ((.deliverables // []) | map(str))}
   | . + {sprint: ((.milestone | week_range) // ($milestones[.milestone] // null))}];

# implemented(target; own; system; name): the story an issue's Implements
# line names, as the facts name it (implemented).
def implemented($target; $own; $system; $name):
  ($target | sub("#.*$"; "") | base | sub("\\.md$"; "")) as $id
  | ($target | url_ref) as $ref
  | if $ref == null or $ref.project == $own then (if $name == "" then $id else $name + "/" + $id end)
    elif $ref.project == $system then $id
    else ($ref.project | repository_name($system | dir)) + "/" + $id end;

# tracker(projects; group): the Sprint Goals and issues of each project's
# issues, as {goals, issues, notes}; the system's stories by their ids, a
# team's as <team>/<id>.
def tracker:
  . as $t
  | reduce ($t.issues // [])[] as $p ({goals: [], issues: [], notes: []};
      if ($p.error // "") != "" then .notes += ["\($p.project): \($p.error)"]
      else
        ($p.project) as $project
        | (if $p.index == 0 then "" else ($project | repository_name($t.group)) end) as $name
        | def story: if $name == "" then . else $name + "/" + . end;
          reduce ($p.issues | map(select(.pull_request == null)) | sort_by(.number))[] as $i (.;
            ($i.body // "") as $body
            | ($i.created_at // "") as $created
            | (if $i.state == "closed" then ($i.closed_at // "") else "" end) as $closed
            | ($body | sprint_goal) as $m
            | if $m != null then
                .goals += [{ref: "\($project)#\($i.number)", title: ($i.title // ""), release: $m.release, created: $created, closed: $closed,
                            url: ($i.html_url // ""), stories: ($body | sprint_backlog | map(story))}]
              else
                ($body | links) as $links
                # The component its work lands in: its component:: label, else
                # the one component the registry places in its project (GH-2928).
                | (first(($i.labels // [])[] | .name // "" | select(startswith("component::")) | ltrimstr("component::") | select(. != "")) //
                   ([($t.scrums // [])[] | .components[] | select((.repository | project_path) == $project) | .name] | uniq | if length == 1 then .[0] else "" end)) as $component
                | .issues += [{ref: "\($project)#\($i.number)", title: ($i.title // ""), milestone: ($i.milestone.title // ""), component: $component,
                    story: (reduce $links[] as $l (""; if $l.kind == "Implements" then implemented($l.target; $project; $t.projects[0]; $name) else . end)),
                    created: $created, closed: $closed, url: ($i.html_url // ""),
                    depends_on: [$links[] | select(.kind == "Depends-on" or .kind == "Blocked-by") | .target | trim | if startswith("#") then $project + . else . end]}]
              end)
      end);

# team_graph(teams; ours): the team sources' documents that serve this
# plan, each a copy named <team>/<id> with its parent named the same way
# (newTeamGraph, TeamDocs): a pin by URL is the document it names, a team
# repository's copy where the registry knows its repository; an initiative
# repository's top documents attach under its SRD's initiative.
def team_graph($teams; $ours):
  ($teams | map(select((.repository // "") != "") | {key: (.repository | project_path), value: .name}) | from_entries) as $by_project
  | ($teams | map({key: .name, value: .}) | from_entries) as $by_name
  | map(. as $d | ($by_name[$d.team].initiative // "") as $initiative
        | .parent = (if ($d.parent | contains("://")) then
                       (($d.parent | url_ref) as $r | if $r != null and $by_project[$r.project] != null then $by_project[$r.project] + "/" + ($d.parent | linked_id) else ($d.parent | linked_id) end)
                     elif $d.parent == "" and $initiative != "" then $initiative
                     elif $d.parent != "" then $d.team + "/" + $d.parent
                     else "" end))
  | (map({key: .id, value: .}) | from_entries) as $copies
  | map(select(. as $c | reduce range(0; 64) as $_ ({id: $c.id, seen: {}, serves: null};
        if .serves != null then .
        elif .seen[.id] or $copies[.id] == null then .serves = false
        elif $ours[$copies[.id].parent] then .serves = true
        else .seen[.id] = true | .id = $copies[.id].parent end) | .serves == true));

# done(ends; team_ends): each done story, the system's by its id and a
# team's as <team>/<id>, mapped to the release whose sprint-end summary
# records it, the latest release's last (sprintgoal.StoriesDone).
def done($ends; $team_ends):
  def story: if contains("#") then split("#")[1:] | join("#") else . end;
  ($ends | sort_by(.release | version_key) | reduce .[] as $e ({}; reduce ($e.stories_done // [])[] as $s (.; .[$s | story] = $e.release)))
  + ($team_ends | group_by(.team) | map(sort_by(.release | version_key) | reduce .[] as $e ({}; reduce ($e.stories_done // [])[] as $s (.; .[$e.team + "/" + ($s | story)] = $e.release))) | add // {});

# facts(s): the timeline facts of the corpus the sources read, the working
# tree's, with its team repositories' documents, or a tag's (Facts).
def facts($s):
  ($s.registry // {}) as $reg
  | ($s.docs | map(doc)) as $own
  | ($own | map({key: .id, value: true}) | from_entries) as $ours
  | (if $s.as_of == "" then ($s.team_docs | map(doc) | team_graph($s.teams; $ours)) else [] end) as $team
  | (if $s.as_of == "" and $s.arch_now != null then
       architecture_view({now: $s.arch_now, shipped: $s.arch_shipped, tag: $s.arch_tag, docs: $own,
         done: ([$s.ends[] | .stories_done[]? | if contains("#") then split("#")[1:] | join("#") else . end]),
         releases: ($s.road_map.releases // []),
         copies: ($s.team_docs | map(doc | .raw_parent = .parent)),
         sources: ($s.teams | map(.name as $n | {name, repository: (.repository // ""),
           done: [$s.team_ends[] | select(.team == $n) | .stories_done[]? | if contains("#") then split("#")[1:] | join("#") else . end]}))})
     else null end) as $view
  | ($own + $team) as $docs
  | ($s.issues | {issues: ., group: ($reg.group // ""), projects: ($reg.projects // [""]), scrums: ($reg.teams // [])} | tracker) as $t
  | ($s.road_map // {} | releases($s.milestones // {})) as $releases
  | (reduce $docs[] as $d ({sources: {}, paths: {}};
       if $d.root == "" then .
       else .paths[$d.id] = $d.rel | ($d.origin | blob_base($s.web_base)) as $b | if $b != "" then .sources[$d.id] = $b + $d.rel else . end end)) as $where
  | {as_of: $s.as_of, today: $s.today, docs: $docs, releases: $releases,
     done: (if $s.as_of == "" then done($s.ends; $s.team_ends) else done($s.ends; []) end),
     landed: ($s.ends | map({key: .release, value: .landed}) | map(select(.value != "")) | from_entries),
     goals: $t.goals, issues: $t.issues, sources: $where.sources, paths: $where.paths}
  | make as $items
  | ($docs | map(select(.kind == "story" or .kind == "epic") | {key: .id, value: .issues}) | from_entries) as $records
  | ($items | map(. + (if ($records[.id] // {}) | length > 0 then {ledger: ($records[.id] | to_entries | sort_by(.key) | map(
        (.value // {}) as $e | {ref: .key} + opt("url"; $e.url | str | trim) + opt("title"; $e.title | str | trim)
        + opt("who"; ($e.who | str | split(",") | map(trim) | map(select(. != ""))))
        + opt("reviewer"; $e.reviewer | str | trim) + opt("opened"; $e.opened | str | trim) + opt("closed"; $e.closed | str | trim) + opt("state"; $e.state | str | trim)))} else {} end))) as $items
  | if $s.as_of != "" then
      {as_of: $s.as_of, today: $s.today, releases: ($releases | map(release_out)), items: ($items | map(del(.ledger) | item_out)), notes: [], run_notes: $t.notes}
    else
      ($docs | map(.id) | map({key: ., value: true}) | from_entries) as $ids
      | ($reg.group // "") as $group
      # The scrums as the facts carry them (teamFacts), each named by its
      # scrum repository's path below the group.
      | ($s.teams | map(select(.vision) | (.repository // "" | project_path), .name) | map(select(. != "")) | map({key: ., value: true}) | from_entries) as $vision
      | ($s.teams | map(select(.form == "md") | (.repository // "" | project_path), .name) | map(select(. != "")) | map({key: ., value: true}) | from_entries) as $markdown
      | [($reg.teams // [])[] as $sub
         | ($sub.scrum | if . != "" then project_path else ($sub.components[0].repository // "" | project_path) end) as $scrum
         | select($scrum != "")
         | {name: ($scrum | repository_name($group)), subsystem: $sub.id, owner: $sub.owner,
            components: ($sub.components | map(.name)),
            repositories: (([$sub.scrum | select(. != "") | project_path] + [$sub.components[].repository | project_path | select(. != "")]) | uniq),
            scrum: $scrum, apart: ($sub.scrum != ""), initiative: $sub.initiative,
            url: (if $sub.scrum != "" then $sub.scrum else ($sub.components[0].repository // "") end | web_of)}
         | .vision = ($vision[.scrum] or $vision[.name] or $vision[.scrum | base])
         | .form = (if $markdown[.scrum] or $markdown[.name] or $markdown[.scrum | base] then "md" else "yaml" end)] as $teams
      | [$teams[] | select(.initiative != "" and ($ids[.initiative] | not))
         | "\(.subsystem): its initiative item names \(.initiative), which the system repository does not hold, so \(.name)'s epics and features attach nowhere"] as $team_notes
      # The architecture (architectureFacts): each subsystem of the registry
      # with its contract and its components, each with its lifecycle state.
      | {view: $view, contracts: ($s.contracts // {})} as $arch
      | ($arch.view.components // [] | map({key: (.id | ascii_downcase | gsub("_"; "-")), value: .}) | from_entries) as $states
      | (if ($reg.teams // []) | length == 0 then {facts: null, notes: []} else
          reduce ($reg.teams // [])[] as $sub ({facts: [], notes: []};
            ($s.srds | map(select(.id == $sub.id and .owner != "" and (.components | length) > 0)) | first // null) as $srd
            | ({id: $sub.id, owner: $sub.owner, initiative: $sub.initiative, components: []}
               + (($sub.scrum | if . != "" then project_path else ($sub.components[0].repository // "" | project_path) end) as $r | if $r != "" then {team: ($r | repository_name($group))} else {} end)
               + (if $srd != null then {contract: ({path: $srd.rel} + opt("source"; (($s.origin // "") | blob_base($s.web_base)) as $b | if $b == "" then "" else $b + $srd.rel end))} else {} end)) as $fact
            | (if $srd == null then .notes += ["\($sub.id): its subsystem SRD is not under docs/specs/software-requirements, so its contract is not linked"] else . end)
            | reduce $sub.components[] as $c (. + {fact: $fact};
                ($c.repository | project_path) as $repo
                | ($states[$c.name | ascii_downcase | gsub("_"; "-")] // null) as $st
                | ($arch.contracts[$repo] // null) as $where
                | ({id: $c.name}
                   + (if $st != null then {state: $st.state} + opt("tag"; $st.tag // "") + opt("release"; (
                        ([$st.documents // [] | .[] | .release // "" | select(. != "")]) as $named
                        | (first($releases[] | .version | select(. as $v | $named | index([$v]))) // ($named[0] // "")))) else {} end)
                   + opt("repository"; $repo)) as $cf
                | if $where == null or ($where.read | not) then
                    .notes += (if $where != null and ($where.note // "") != "" then [$where.note] else [] end) + ["\($sub.id): \($c.repository) is not read, so \($c.name)'s contract is unknown"]
                    | .fact.components += [$cf]
                  else
                    (($where.srds // []) | map(select((.component | ascii_downcase | gsub("_"; "-") | trim) == ($c.name | ascii_downcase | gsub("_"; "-") | trim) and .component != "")) | first // null) as $csrd
                    | .fact.components += [$cf + (if $csrd != null then {contract: ({path: $csrd.rel} + opt("source"; ($c.repository | web_of) as $w | if $w == "" then "" else $w + "/blob/HEAD/" + $csrd.rel end) + opt("team"; $where.team))} else {} end)]
                  end)
            | .facts += [.fact | {id} + opt("owner"; .owner) + opt("team"; .team) + opt("initiative"; .initiative) + opt("contract"; .contract)
                          + {components: (.components | map({id} + opt("state"; .state) + opt("tag"; .tag) + opt("release"; .release) + opt("repository"; .repository)
                                                          + opt("contract"; .contract | if . == null then null else {path} + opt("source"; .source) + opt("team"; .team) end)))}]
            | del(.fact))
        end) as $architecture
      # The components the system's ARCHITECTURE declares that no subsystem
      # SRD registers, with their states (GH-2928).
      | (if ($reg.teams // []) | length == 0 then [] else
          ([$architecture.facts[]?.components[] | .id | ascii_downcase | gsub("_"; "-")] | map({key: ., value: true}) | from_entries) as $registered
          | [($view.components // [])[] | select($registered[.id | ascii_downcase | gsub("_"; "-")] | not)
             | {id, state} + opt("tag"; .tag // "") + opt("release"; ([.documents // [] | .[] | .release // "" | select(. != "")]) as $named
                 | (first($releases[] | .version | select(. as $v | $named | index([$v]))) // ($named[0] // "")))]
         end) as $system
      # Who control/people.yaml names, each name resolved against the facts
      # (peopleFacts), then who signs off on each document and whether they
      # have, and who wrote it (reviewFacts).
      | ($s.people // null) as $people
      | ([$teams[] | select(.initiative == "") | .name]) as $scrum_names
      | ([$items[] | select(.kind == "epic") | .id]) as $epics
      | (reduce (($people.people // [])[]) as $p ({rows: [], notes: []};
          def resolved($what; $names; $known): reduce $names[] as $n ({ok: [], notes: []}; if ($known | index([$n])) then .ok += [$n] else .notes += ["control/people.yaml: \($p.username | str) is on \($what) \($n), which the program does not hold"] end);
          resolved("scrum"; $p.scrums | names; $scrum_names) as $sc
          | resolved("epic"; $p.epics | names; $epics) as $ep
          | resolved("reviewing"; $p.reviews | names; $scrum_names) as $rv
          | .rows += [{username: ($p.username | str), scrums: $sc.ok, epics: $ep.ok, reviews: $rv.ok, reviewed: ($p.reviews | names)}]
          | .notes += $sc.notes + $ep.notes + $rv.notes)) as $pf
      | ($s.policy.admission.default_reviewer // "" | str | trim) as $default
      | ($docs | map({key: .id, value: .}) | from_entries) as $by_doc
      | ($items | map({key: .id, value: .}) | from_entries) as $by_item
      | ([$teams[] | .name]) as $all_scrums
      | (reduce $items[] as $it ({items: [], named: (if $default != "" then {($default): true} else {} end), reviews: {}, wrote: {}};
          ($by_doc[$it.id] // null) as $d
          | ((($d.authors // []) | map(select(. != "your-tracker-username")))) as $authors
          | (reduce range(0; 8) as $_ ({id: $it.id, who: "", stop: false};
               if .stop then . elif ($by_doc[.id].reviewer // "") != "" then .who = $by_doc[.id].reviewer | .stop = true
               else ($by_item[.id] // null) as $at
                 | if $at == null or ($at.kind != "story" and $at.kind != "feature") then .stop = true else .id = $at.parent end end)
             | .who) as $own_chain
          | (if $own_chain != "" then $own_chain
             else ($it.id | if contains("/") then (sub("/[^/]*$"; "")) else null end) as $team
               | (if $team != null and ($all_scrums | index([$team])) then (first($pf.rows[] | select(.reviewed | index([$team])) | .username) // "") else "" end) as $sw
               | if $sw != "" then $sw else $default end end) as $reviewer
          | ($s.signoffs[$it.id] // null) as $so
          | .items += [$it + {authors: $authors, issue: ($d.issue // ""), issue_url: ($d.issue_url // ""), reviewer: $reviewer}
                       + (if $reviewer != "" and $so != null then {approved_by: $so.by, approved_at: $so.at} else {} end)]
          | reduce $authors[] as $w (.; .named[$w] = true | .wrote[$w] += [$it.id])
          | if $reviewer == "" then . else
              .named[$reviewer] = true
              | (if ($d.reviewer // "") != "" then .reviews[$d.reviewer] += [$it.id] else . end)
              | reduce (if $so != null then $so.by else [] end)[] as $w (.; .named[$w] = true)
            end)) as $rf
      | (reduce $s.srds[] as $srd ($rf;
          ($srd.rel | base | sub("\\.(md|yaml)$"; "")) as $id
          | (if ($srd.reviewer | str) != "" then .named[$srd.reviewer] = true | .reviews[$srd.reviewer] += [$id] else . end)
          | reduce ($srd.authors | names | map(select(. != "your-tracker-username")))[] as $w (.; .named[$w] = true | .wrote[$w] += [$id]))) as $rf
      | (reduce ($rf.items[] | .ledger // [] | .[] | .reviewer // "" | select(. != "")) as $w ($rf; .named[$w] = true)) as $rf
      | ($pf.rows + [$rf.named | keys[] | . as $u | select([$pf.rows[] | .username] | index([$u]) | not) | {username: .}]) as $rows
      | ($rows | map(.reviews = ((.reviews // []) + ($rf.reviews[.username] // [])) | .wrote = ($rf.wrote[.username] // []))
         | sort_by(.username) | map({username} + opt("scrums"; .scrums) + opt("epics"; .epics) + opt("reviews"; .reviews) + opt("wrote"; .wrote))) as $person_rows
      | {today: $s.today, releases: ($releases | map(release_out)), items: ($rf.items | map(item_out))}
        + opt("unread"; $s.unread // [])
        + opt("teams"; $teams | map({name, subsystem, owner, components, repositories, scrum} + (if .apart then {apart} else {} end) + opt("initiative"; .initiative) + opt("url"; .url) + (if .vision then {vision} else {} end) + (if .form == "md" then {form} else {} end)))
        + (if $people == null and $pf.rows == [] and $person_rows == [] then {} else opt("people"; $person_rows) end)
        + opt("architecture"; $architecture.facts)
        + opt("system"; $system)
        + opt("group"; $group)
        + {notes: ($team_notes + $architecture.notes + $pf.notes), run_notes: $t.notes}
    end;

# timeline_index(tags): the timeline folder's page, each item, its state,
# and its planned and actual days (timelineIndex).
def timeline_index($tags):
  def span: if . == null then "" elif (.end // "") == "" then .start + " .." else .start + " .. " + .end end;
  "# Timeline\n\nEach initiative, epic, feature, story, and Sprint Goal on the sprint axis: planned days, actual days, and state, as of \(.today). The facts are in [facts.json](facts.json)"
  + (if ($tags | length) > 0 then ", and as planned at each corpus tag in facts@<tag>.json" else "" end)
  + ". The [gantt views](gantt/program.md) draw them.\n\n"
  + "<iframe class=\"timeline\" src=\"timeline/gantt/program.html?embed=1&view=timeline\" title=\"The program's interactive timeline\"></iframe>\n\n"
  + "| item | kind | state | release | planned | actual | points |\n| --- | --- | --- | --- | --- | --- | --- |\n"
  + ([.items[] | "| \(.id) | \(.kind) | \(.status) | \(.release // "") | \(.planned | span) | \(.actual | span) | \(.points_done) of \(.points) |\n"] | join(""));
