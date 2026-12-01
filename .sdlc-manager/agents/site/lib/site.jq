# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
#
# The site's shared jq definitions (st018, sdlc-manager#96): what every
# site word's template reads its facts with. Each site word's sh glue runs
# jq -L on this folder and includes this module.

# opt(k; v): {k: v} unless v is null, empty, or an empty array, as Go's
# omitempty leaves a field out.
def opt($k; $v): if $v == null or $v == "" or $v == [] or $v == {} then {} else {($k): $v} end;

# uniq: the array's values in first-seen order, each once.
def uniq: reduce .[] as $x ([]; if index([$x]) then . else . + [$x] end);

# trim: the string without its leading and trailing white space.
def trim: sub("^[\\s]+"; "") | sub("[\\s]+$"; "");

# str: a scalar as the Markdown reader read it, a string; null is empty.
def str: if . == null then "" elif type == "string" then . else tostring end;

# names: a frontmatter or config list of people, a list or one string
# separated by commas (corpus.FrontNames, people.Names).
def names: if . == null then [] elif type == "array" then map(str | trim) | map(select(. != "")) else (str | split(",") | map(trim) | map(select(. != ""))) end;

# list: a context item that is one value or a list of them, as a list.
def list: if . == null then [] elif type == "array" then map(str) else [str] end;

# project_path: a repository URL or path as owner/name (checkout.ProjectPath).
def project_path:
  sub("/$"; "") | sub("\\.git$"; "")
  | if test("://") then (sub("^[^:]*://"; "") | if test("/") then sub("^[^/]*/"; "") else "" end)
    elif test("^[^/:]+:.") then sub("^[^/:]+:"; "")
    else . end
  | gsub("^/+|/+$"; "");

# base, dir: a slash path's last segment and what is before it (path.Base,
# path.Dir).
def base: if . == "" then "." else (sub("/+$"; "") | if . == "" then "/" else split("/") | last end) end;
def dir: if test("/") then (sub("/[^/]*$"; "") | if . == "" then "/" else . end) else "." end;

# repository_name(group): a repository's name as its documents carry it, its
# path below the program's group (program.RepositoryName).
def repository_name($group):
  . as $repo | ($repo | project_path) as $p
  | if $p == "" then ($repo | sub("\\.git$"; "") | base)
    elif $group == "" or $group == "." then ($p | base)
    elif ($p | startswith($group + "/")) then $p[($group | length) + 1:]
    else $p end;

# web_of: a repository's page on its forge from a URL an SRD writes, an
# https one as it is, an scp one rewritten, without .git; empty for one no
# browser opens.
def web_of:
  trim | sub("\\.git$"; "")
  | if startswith("git@") and (ltrimstr("git@") | test("^[^/:]+:")) then (ltrimstr("git@") | capture("^(?<h>[^:]+):(?<p>.*)$") | "https://\(.h)/\(.p)") else . end
  | if startswith("https://") or startswith("http://") then . else "" end;

# origin_web: a checkout's configured origin as its page on the forge, only
# https (originWeb).
def origin_web:
  trim | sub("\\.git$"; "")
  | if startswith("git@") and (ltrimstr("git@") | test(":")) then (ltrimstr("git@") | capture("^(?<h>[^:]*):(?<p>.*)$") | "https://\(.h)/\(.p)") else . end
  | if startswith("https://") then . else "" end;

# blob_base(web_base): where a forge shows a checkout's files, from its
# origin, under the settings' web base when one is set (blobBase).
def blob_base($web_base):
  origin_web as $o
  | ($web_base | trim | sub("/$"; "")) as $b
  | (if $b != "" and $o != "" then $b + "/" + ($o | project_path) else $o end)
  | if . == "" then "" else . + "/blob/HEAD/" end;

# Days, as YYYY-MM-DD, and the seconds since the epoch.
def day_seconds: . + "T00:00:00Z" | fromdateiso8601;
def seconds_day: strftime("%Y-%m-%d");

# iso_weeks(y): how many ISO weeks a year has.
def iso_weeks($y): ("\($y)-12-28" | day_seconds | strftime("%V") | tonumber);

# week_monday(y; w): the Monday of ISO week w of year y.
def week_monday($y; $w):
  ("\($y)-01-04" | day_seconds) as $jan4
  | ($jan4 | gmtime | .[6]) as $wd
  | $jan4 - ((($wd + 6) % 7) * 86400) + (7 * ($w - 1) * 86400);

# parse_week(year): a week as 2026-W43, or W45 in year, as [y, w]; null
# when it reads as no week.
def parse_week($year):
  trim as $s
  | (($s | capture("^(?<y>[+-]?[0-9]+)-W(?<w>[+-]?[0-9]+)") | [(.y | tonumber), (.w | tonumber)])
     // (if $year == 0 then null else ($s | capture("^W(?<w>[+-]?[0-9]+)") | [$year, (.w | tonumber)]) end)) as $yw
  | if $yw == null then null
    elif $yw[1] < 1 or $yw[1] > iso_weeks($yw[0]) then null
    else $yw end;

# week_range: a sprint's ISO weeks, 2026-W43..W45, 2026-W52..2027-W02, or
# 2026-W43, as {start, end}, the Monday it starts and the Friday it ends;
# null when it does not read (timeline.ParseWeekRange).
def week_range:
  (if type == "string" then . else "" end | trim) as $s
  | ($s | index("..")) as $i
  | (if $i == null then [$s, null] else [$s[:$i], $s[$i + 2:]] end) as $parts
  | ($parts[0] | parse_week(0)) as $first
  | if $first == null then null
    else
      (if $parts[1] == null then $first
       else ($parts[1] | parse_week($first[0])) as $last
         | if $last == null then null
           elif ($parts[1] | contains("-W") | not) and $last[1] < $first[1] then
             (if $last[1] > iso_weeks($first[0] + 1) then null else [$first[0] + 1, $last[1]] end)
           else $last end
       end) as $last
      | if $last == null then null
        else (week_monday($first[0]; $first[1])) as $start
          | (week_monday($last[0]; $last[1]) + 4 * 86400) as $end
          | if $end < $start then null else {start: ($start | seconds_day), end: ($end | seconds_day)} end
        end
    end;

# go_json: JSON text as Go's encoder writes it, <, >, and & escaped.
def go_escape: gsub("<"; "\\u003c") | gsub(">"; "\\u003e") | gsub("&"; "\\u0026");

# kind_of: the hierarchy kind a document id's prefix names; objNNN is an
# initiative (hierarchy.KindOf).
def kind_of:
  if startswith("obj") then "initiative"
  elif test("^th[0-9]") then "theme"
  elif test("^in[0-9]") then "initiative"
  elif test("^ep[0-9]") then "epic"
  elif test("^ft[0-9]") then "feature"
  elif test("^st[0-9]") then "story"
  else "" end;

# linked_id: the document id a pinned URL names, its file's base name
# without its fragment or extension.
def linked_id: sub("#.*$"; "") | base | sub("\\.(md|yaml)$"; "");

# url_ref: a pinned file URL's project, ref, path, and anchor; null when it
# is no OWNER/REPO/blob/ URL (links.Parse).
def url_ref:
  trim
  | (capture("^(?<scheme>[A-Za-z][A-Za-z0-9+.-]*)://(?<host>[^/?#]+)(?<path>[^?#]*)(\\?[^#]*)?(#(?<anchor>.*))?$") // null) as $u
  | if $u == null then null
    else ($u.path | ltrimstr("/") | split("/")) as $seg
      | if ($seg | length) < 4 or $seg[2] != "blob" then null
        else ($seg[3:] | join("/")) as $rest
          | (($rest | index("/docs/")) as $i
             | if $i != null and $i > 0 then [$rest[:$i], $rest[$i + 1:]]
               elif ($rest | index("/")) != null then [$rest[:($rest | index("/"))], $rest[($rest | index("/")) + 1:]]
               else [$rest, ""] end) as $rp
          | if $seg[0] + "/" + $seg[1] == "/" or $rp[0] == "" or $rp[1] == "" then null
            else {host: $u.host, project: ($seg[0] + "/" + $seg[1]), tag: $rp[0], path: $rp[1], anchor: ($u.anchor // "")} end
        end
    end;

# lines: a body's lines, as bufio.Scanner reads them.
def lines: split("\n") | map(sub("\r$"; "")) | if length > 0 and last == "" then .[:-1] else . end;

# links: the Blocked-by, Blocks, Depends-on, Relates-to, Duplicates, and
# Implements lines of an issue body, each {kind, target} (links.ParseLinks).
def links:
  [lines[] | trim as $l
   | first(("Blocked-by", "Blocks", "Depends-on", "Relates-to", "Duplicates", "Implements") as $k
           | select($l | startswith($k + ":")) | {kind: $k, target: ($l[($k | length) + 1:] | trim)})];

# sprint_goal: a Sprint Goal's marker as {release, serves}, null for an
# issue that is none (sprintgoal.Parse).
def sprint_goal:
  def fields: (split("-->")[0] | [splits("[ \t\n\r]+") | select(. != "") | select(contains("=")) | capture("^(?<k>[^=]*)=(?<v>.*)$") | {key: .k, value: .v}] | from_entries);
  if contains("<!-- sdlc-manager goals sprint-goal ") then
    (.[(index("<!-- sdlc-manager goals sprint-goal ") + 36):] | fields) as $f
    | {release: ($f.release // ""), serves: (if ($f.serves // "") == "" then [] else ($f.serves | split(",")) end)}
  elif contains("<!-- sdlc-manager goals objective=") then
    (.[(index("<!-- sdlc-manager goals objective=") + 34):]) as $rest
    | ($rest | (index(" ") // length)) as $sp
    | ($rest[$sp + 1:] | fields) as $f
    | {release: ($f.release // ""), serves: [$rest[:$sp]], legacy: true}
  else null end;

# sprint_backlog: the story ids a Sprint Goal's Sprint Backlog lists, the
# first word of each item (sprintgoal.SprintBacklog).
def sprint_backlog:
  if contains("## Sprint Backlog") | not then []
  else .[(index("## Sprint Backlog") + 17):] | split("\n")
    | reduce .[] as $line ({done: false, out: []};
        if .done then . else ($line | trim) as $l
          | if ($l | startswith("## ")) or ($l | startswith("<!--")) then .done = true
            elif ($l | startswith("- ")) then (($l[2:] | [splits("[ \t]+")] | map(select(. != ""))) as $f | if ($f | length) > 0 then .out += [$f[0]] else . end)
            else . end end)
    | .out
  end;

# version_key: a release's numbers, so 01.2 sorts before 01.10.
def version_key: split(".") | map(tonumber? // .);
