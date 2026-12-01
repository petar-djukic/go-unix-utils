# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
#
# The architecture view (srd045 R8.5, R3.3; st018, sdlc-manager#96): each
# component ARCHITECTURE declares, actual as of the baseline tag, in
# transition through the agreed documents citing it, or intended, with each
# document's release and points; the architecture-status profile's view
# (st010), here over the team sources the registry names, as
# backlog.ArchitectureFrom computes it.
include "site";

# view($a): the view from {now, shipped, tag, docs, done, releases, copies,
# sources}: now the working ARCHITECTURE's components, shipped the texts at
# the baseline tag ("unchanged" each where the tag holds Markdown), docs
# the system's documents (as timeline.jq's doc reads them), done the
# system's done stories, copies the team sources' documents (each with its
# team as .team), and sources the team sources with their done stories.
def architecture_view($a):
  def day($d): ($d + "T00:00:00Z") | fromdateiso8601;
  def last_week:
    (if contains("..") then split("..")[1] else . end) | gsub("\\s"; "")
    | (capture("^(?<y>[0-9]{4})-W(?<w>[0-9]{1,2})$") // null)
    | if . == null then null else (.w | tonumber) as $w | if $w < 1 or $w > 53 then null
      else day(.y + "-01-04") as $jan4 | ($jan4 | gmtime[6]) as $wday
      | $jan4 - ((($wday + 6) % 7) * 86400) + 7 * ($w - 1) * 86400 end end;
  ($a.now // []) as $now | ($a.shipped // {}) as $shipped | ($a.tag // "") as $tag
  | ($a.docs | map(. + {points: ((.points | tonumber? // 0) | if . == floor then . else 0 end), due_map: ((.due // []) | map({key: .group, value: .date}) | from_entries)})) as $docs
  | ($docs | map({key: .id, value: .}) | from_entries) as $by
  | (($a.done // []) | map({key: ., value: true}) | from_entries) as $done
  | ($now | map({key: .name, value: tojson}) | from_entries) as $texts
  | [($a.releases // [])[] | {version: (.version | str), status: (.status | str), tag: (.release.publication.tag | str),
      items: [(.deliverables // [])[] | str], initiatives: ([(.deliverables // [])[] | str | split("#")[0]] | unique)}] as $releases
  # Points rolled up through the parents (hierarchy.RollUp).
  | (reduce ($docs[] | select(.kind == "story" and .status == "agreed" and (.parent | contains("://") | not))) as $s
       ({};
        reduce (foreach range(0; 16) as $_ ({id: $s.parent, seen: []};
                  if .id == "" or (.id as $i | .seen | index($i)) or ($by[.id] == null) or ($by[.id].kind == "theme") then .stop = true
                  else .emit = .id | .seen += [.id] | .id = $by[.emit].parent end;
                  select(.stop | not) | .emit)) as $id (.;
          .[$id].total += $s.points | if $done[$s.id] then .[$id].done += $s.points else . end))) as $sums
  | ($docs | map(select(.kind == "initiative" and .parent != "" and $by[.parent].kind == "theme")) | reduce .[] as $i ($sums;
      .[$i.parent].total += ($sums[$i.id].total // 0) | .[$i.parent].done += ($sums[$i.id].done // 0))) as $sums
  # The teams' stories that serve a document here (TeamProgress).
  | (($a.sources // []) | map(select((.repository // "") != "") | {key: (.repository | project_path), value: .name}) | from_entries) as $by_project
  | (($a.sources // []) | map({key: .name, value: ((.done // []) | map({key: ., value: true}) | from_entries)}) | from_entries) as $team_done
  | (($a.copies // []) | map(. + {points: ((.points | tonumber? // 0) | if . == floor then . else 0 end)} | .ref = .id
      | .up = (if (.raw_parent | contains("://")) then ((.raw_parent | url_ref) as $r | if $r != null and $by_project[$r.project] then $by_project[$r.project] + "/" + (.raw_parent | linked_id) else .raw_parent | linked_id end)
               elif .raw_parent != "" then .team + "/" + .raw_parent else "" end))) as $copies
  | ($copies | map({key: .ref, value: .}) | from_entries) as $copy
  | (reduce ($copies[] | select(.kind == "story" and .status == "agreed")) as $s ({};
      reduce (foreach range(0; 32) as $_ ({id: $s.up, seen: []};
                if .id == "" or (.id as $i | .seen | index($i)) then .stop = true
                elif $by[.id] then .emit = .id | .seen += [.id] | .id = $by[.id].parent
                elif $copy[.id] then .emit = null | .seen += [.id] | .id = $copy[.id].up
                else .stop = true end;
                select((.stop | not) and .emit != null) | .emit)) as $id (.;
        .[$id].total += $s.points | if $team_done[$s.team][$s.own_id] then .[$id].done += $s.points else . end))) as $team
  | ($copies | length > 0) as $read
  | ($docs | map(select(.kind != "story")) | map({key: .id, value: {done: (($sums[.id].done // 0) + ($team[.id].done // 0)), total: (($sums[.id].total // 0) + ($team[.id].total // 0))}}) | from_entries) as $points
  | def due($r; $initiative):
      [$r.items[] | select(split("#")[0] == $initiative) | split("#")[1] | split(".")[0] | ($by[$initiative].due_map[.] // "")] as $dues
      | if ($dues | length) == 0 then null elif any($dues[]; test("^[0-9]{4}-[0-9]{2}-[0-9]{2}$") | not) then null else ($dues | map(day(.)) | max) end;
    ([$releases[] | select(.status == "released") as $r | $r.initiatives[] | select($by[.]) | due($r; .) | select(. != null)] | max // null) as $released
  | def target($d):
      (reduce range(0; 16) as $_ ({cur: $d.id, initiative: "", horizon: "", seen: [], stop: false};
         if .stop or .cur == "" or (.cur as $i | .seen | index($i)) or $by[.cur] == null then .stop = true
         else $by[.cur] as $c | .seen += [.cur] | (if .horizon == "" then .horizon = $c.horizon else . end) | .initiative = $c.id
           | if $c.kind == "initiative" then .stop = true
             elif $c.parent != "" and $by[$c.parent] == null then .initiative = $c.parent | .stop = true
             else .cur = $c.parent end end)) as $walk
      | [$releases[] | select((.initiatives | index($walk.initiative)) and .status != "released")] as $open
      | if ($open | length) == 0 then null
        else ($walk.horizon | last_week) as $end
        | if $end == null or $by[$walk.initiative] == null then $open[0]
          else (reduce $open[] as $r ({pick: null, stop: false};
                  if .stop then . else due($r; $walk.initiative) as $due
                  | if $due == null then {pick: $open[0], stop: true} elif $due >= $end then {pick: $r, stop: true} else . end end)) as $t
          | if $t.stop then $t.pick else $open[-1] end end end;
    def open_work($d; $sd):
      if $sd.total > 0 and $sd.done < $sd.total then true
      elif $released == null then true
      else (reduce range(0; 16) as $_ ({cur: $d.id, seen: [], week: null};
              if .week != null or .cur == "" or (.cur as $i | .seen | index($i)) or $by[.cur] == null then .
              else .seen += [.cur] | ($by[.cur].horizon | last_week) as $w | if $w != null then .week = $w else .cur = $by[.cur].parent end end)) as $w
        | if $w.week == null then false else $w.week > $released end end;
    [$now[] | .name as $id | ($texts[$id]) as $text | ($shipped[$id]) as $before
      | ($before != null and ($before == "unchanged" or $before == $text)) as $unchanged
      | [$docs[] | select(.status == "agreed" and (.architecture | index($id))) as $d
         | ({id: $d.id, kind: $d.kind, title: $d.title}
            + (if $points[$d.id] then $points[$d.id]
               elif $d.kind == "story" then {done: (if $done[$d.id] then $d.points else 0 end), total: $d.points}
               else {done: 0, total: 0} end)) as $sd
         | target($d) as $r
         | $sd + (if $r then {release: $r.version, release_status: $r.status} else {} end)
           + {not_rolled_up: ($sd.total == 0 and ($read | not) and $d.kind != "story"), open: open_work($d; $sd)}] as $documents
      | {id: $id, added: ($before == null)}
        + (if $unchanged and (any($documents[]; .open) | not) then {state: "actual", tag: $tag}
           elif ($documents | length) > 0 then {state: "in_transition", documents: ($documents | map(del(.open)))}
           else {state: "intended"} end)] as $components
  | {tag: $tag, components: $components,
     undeclared: [$docs[] | .id as $doc | .architecture[] | select((contains("://") | not) and ($texts[.] == null)) | {component: ., document: $doc}]}
  | if .tag == "" then del(.tag) else . end
  | if .undeclared == [] then del(.undeclared) else . end
  | .components |= map({id, state} + (if (.tag // "") != "" then {tag} else {} end) + (if .added then {added} else {} end)
      + (if .documents then {documents: (.documents | map({id, kind, title} + (if .release then {release, release_status} else {} end) + {done, total} + (if .not_rolled_up then {not_rolled_up} else {} end)))} else {} end));
