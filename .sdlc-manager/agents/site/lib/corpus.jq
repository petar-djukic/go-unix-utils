# Copyright (c) 2026 Petar Djukic. All rights reserved.
# SPDX-License-Identifier: MIT
#
# The corpus word's pages (srd048 R7.1; st018, sdlc-manager#97): each of
# the system repository's YAML documents as a Markdown page, a view a
# person reads, rendered field by field in the document's order: its title
# a heading, each field a section, a requirement group its items, an
# acceptance criterion its traces, tests, and applicability, a tree as a
# nested list. A Markdown document under docs/ is copied as it is.
include "site";

# heading: a field's key as a section's title.
def heading: gsub("_"; " ") | (.[0:1] | ascii_upcase) + .[1:];

def scalar: if type == "string" then . elif . == null then "" else tostring end;

# tree(indent): a value as a nested Markdown list.
def tree($indent):
  if type == "object" then
    [to_entries[] | if (.value | type) == "object" or (.value | type) == "array" then
        "\($indent)- \(.key):\n" + (.value | tree($indent + "  "))
      else "\($indent)- \(.key): \(.value | scalar | gsub("\n"; " "))\n" end] | join("")
  elif type == "array" then
    [.[] | if type == "object" and length == 1 and ((to_entries[0].value | type) != "object" and (to_entries[0].value | type) != "array") then
        to_entries[0] | "\($indent)- \(.key): \(.value | scalar | gsub("\n"; " "))\n"
      elif type == "object" or type == "array" then "\($indent)-\n" + tree($indent + "  ")
      else "\($indent)- \(scalar | gsub("\n"; " "))\n" end] | join("")
  else "\($indent)- \(scalar)\n" end;

# body: a field's value as a section's body.
def body:
  if type == "string" then . + "\n"
  elif type == "array" and all(.[]; type != "object" and type != "array") then [.[] | "- \(scalar)\n"] | join("")
  elif type == "object" or type == "array" then tree("")
  elif . == null then ""
  else scalar + "\n" end;

def requirements:
  [to_entries[] | .key as $g | .value as $v
   | "## \($g) - \($v.title | scalar)\n\n"
     + (if ($v.applicability // null) != null then "#### Applicability\n\n" + ($v.applicability | tree("")) + "\n" else "" end)
     + ([($v.items // [])[] | if has("id") and has("text") then
           "### \(.id)\n\n" + (.text | scalar) + "\n\n" + ([to_entries[] | select(.key != "id" and .key != "text") | "- \(.key): \(.value | if type == "array" then map(scalar) | join(", ") else scalar end)\n"] | join("") | if . == "" then "" else . + "\n" end)
         else to_entries[0] | "### \(.key)\n\n" + (.value | scalar) + "\n\n" end] | join(""))] | join("");

def criteria:
  "## Acceptance criteria\n\n"
  + ([.[] | "### \(.id | scalar)\n\n" + (.criterion // "" | scalar) + "\n\n"
      + ([to_entries[] | select(.key != "id" and .key != "criterion") | "#### \(.key | heading)\n\n" + (.value | body) + "\n"] | join(""))] | join(""));

# corpus_page: a YAML document as its Markdown page (no history, links, or
# sign-off sections yet; corpus_pages adds them).
def corpus_page:
  . as $d
  | (if ($d | type) == "object" and ($d.title // "") != "" then "# \($d.title | scalar)\n\n" else "" end)
  + (if ($d | type) != "object" then ($d | body)
     else
       ([$d | to_entries[] | select(.key == "id" or .key == "status" or .key == "authors" or .key == "reviewer" or .key == "version") | "- \(.key): \(.value | if type == "array" then map(scalar) | join(", ") else scalar end)\n"] | join("") | if . == "" then "" else . + "\n" end)
       + ([$d | to_entries[] | select(.key != "id" and .key != "title" and .key != "status" and .key != "authors" and .key != "reviewer" and .key != "version")
           | if .key == "requirements" and (.value | type) == "object" then .value | requirements
             elif .key == "acceptance_criteria" and (.value | type) == "array" then .value | criteria
             else "## \(.key | heading)\n\n" + (.value | body) + "\n" end] | join(""))
     end)
  | sub("\n+$"; "\n");

# clean: a slash path cleaned of . and .. segments (path.Clean, relative).
def clean:
  (startswith("/")) as $abs
  | reduce (split("/")[] | select(. != "" and . != ".")) as $seg ([];
      if $seg == ".." then (if length > 0 and last != ".." then .[:-1] elif $abs then . else . + [".."] end) else . + [$seg] end)
  | (if $abs then "/" else "" end) + join("/") | if . == "" then "." else . end;

# relative($from; $to): the slash path from the folder $from to $to
# (filepath.Rel).
def relative($from; $to):
  ($from | clean | split("/") | map(select(. != "."))) as $f | ($to | clean | split("/")) as $t
  | (reduce range(0; [$f, $t] | map(length) | min) as $i ({n: 0, stop: false}; if .stop or $f[$i] != $t[$i] then .stop = true else .n = $i + 1 end) | .n) as $n
  | ([range($n; $f | length) | ".."] + $t[$n:]) | join("/") | if . == "" then "." else . end;

# fix_links($rel; $base): a page's relative links that land inside docs/
# kept, those that leave it pointed at the forge, or left as written with
# no forge (fixLinks).
def fix_links($rel; $base):
  gsub("(?<a>\\]\\()(?<t>[^)\\s]+)"; .a + (.t as $t
    | if $t == "" or ($t | startswith("#")) or ($t | contains("://")) or ($t | startswith("mailto:")) or ($t | startswith("/")) then $t
      else ($t | split("#")) as $parts | (($rel | dir) + "/" + $parts[0] | clean) as $resolved
        | if ($resolved | startswith("docs/")) or $base == "" then $t
          else $base + $resolved + (if ($parts | length) > 1 then "#" + ($parts[1:] | join("#")) else "" end) end end));

# link_doc_paths($inside; $held): a list item that is exactly a docs/ path
# the corpus holds made a link to its copy, fenced code left as written
# (linkDocPaths).
def link_doc_paths($inside; $held):
  split("\n")
  | reduce .[] as $l ({out: [], fenced: false};
      ($l | trim) as $t
      | if ($t | startswith("```")) or ($t | startswith("~~~")) then .fenced = (.fenced | not) | .out += [$l]
        elif .fenced then .out += [$l]
        else ($l | capture("^(?<b>\\s*[-*] )(?<p>docs/\\S+\\.md)[ \\t]*$") // null) as $m
          | if $m != null and ($held[$m.p | ltrimstr("docs/")] // false) then
              .out += [$m.b + "[" + $m.p + "](" + relative("corpus/" + $inside | dir; "corpus/" + ($m.p | ltrimstr("docs/"))) + ")"]
            else .out += [$l] end end)
  | .out | join("\n");

def change_text:
  (if .kind == "moved" then "moved from release \(.from) to \(.to)"
   elif .kind == "carried" then "carried from release \(.from) into \(.to)"
   elif .kind == "placed" then "placed on release \(.to)"
   elif .kind == "unplaced" then "taken off release \(.from)"
   else .kind end) as $what
  | ([(.merges // [])[] | "merge \(.commit) (\(.subject)) by \(.by)"] | if length == 0 then ["no merge changed it on the main line"] else . end) as $by
  | "\(.id) \($what): \($by | join("; "))";

# history_section($source; $inside; $steps): a document's changes across
# corpus tags, newest first, closing its page (historySection).
def history_section($source; $inside; $steps):
  # A document's own changes in either form, YAML or Markdown, as the tags held it.
  def stem: (. // "") | sub("\\.(md|yaml)$"; "");
  ("docs/" + $source | stem) as $own
  | [($steps | reverse)[] as $s | ($s.changes // [])[] | select((.path | stem) == $own or .via == "docs/" + $source) as $c
   | {own: (($c.path | stem) == $own), doc: $c.document, line: ("- \($s.from) to \($s.to): " + (if ($c.path | stem) == $own then "" else $c.document + " " end) + ($c | change_text))}] as $rows
  | if ($rows | length) == 0 then ""
    else (first($rows[] | select(.own) | .doc) // "") as $doc
      | "\n## History\n\nThis document's requirements and acceptance criteria as they changed between corpus tags, newest first, generated by the site from local git"
        + (if $doc != "" then " ([its history](" + relative("corpus/" + $inside | dir; "history/docs/" + $doc + ".md") + "))" else "" end)
        + ".\n\n" + ($rows | map(.line) | join("\n")) + "\n" end;

# signed($source): whether a document under docs/ is one a reviewer signs
# off on (program.SignedDocument), as YAML or as Markdown.
def signed:
  ("docs/" + . | sub("\\.md$"; ".yaml")) as $p
  | ($p | endswith(".yaml")) and (($p == "docs/VISION.yaml" or $p == "docs/ARCHITECTURE.yaml" or $p == "docs/road-map.yaml")
      or (($p | dir) | IN("docs/specs/software-requirements", "docs/specs/objectives", "docs/specs/use-cases", "docs/specs/themes", "docs/specs/initiatives", "docs/specs/epics", "docs/specs/features", "docs/specs/stories")));

# corpus_pages($c): every page of the corpus word, keyed by its path under
# the reports checkout (CorpusPages): each document at its place under
# site/corpus/, a YAML one as its Markdown page, with its history, its
# architecture link, its authors, and its sign-off, and the index.
def corpus_pages($c):
  ($c.files | map({key: .inside, value: true}) | from_entries) as $held
  | ([$c.srds[] | select(.owner != "" and (.components | length) > 0) | {key: (.rel | ltrimstr("docs/")), value: .id}] | from_entries) as $subsystems
  | ($c.files | map(. as $f
      | (if $f.kind == "yaml" then ($f.data | corpus_page) else $f.text end | fix_links("docs/" + $f.source; $c.base)) as $page
      | ($page
         | (history_section($f.source; $f.inside; $c.steps) as $h | if $h != "" then sub("\n+$"; "") + "\n" + $h else . end)
         | (if $f.inside == "ARCHITECTURE.md" then sub("\n+$"; "") + "\n" + "\n## Architecture pages\n\n[The architecture](" + relative("corpus/" + $f.inside | dir; "architecture/index.md") + "): each subsystem and component, its lifecycle state, its contract, and the planning documents citing it, generated by the site.\n"
            elif $subsystems[$f.source] != null then sub("\n+$"; "") + "\n" + "\n## Architecture pages\n\n[Its subsystem](" + relative("corpus/" + $f.inside | dir; "architecture/" + $subsystems[$f.source] + ".md") + "): its components, their lifecycle states, and their contracts, generated by the site.\n"
            else . end)
         | (if ($f.source | signed) and ($f.kind == "yaml" or $f.data != null) then
              (($f.data.authors // null) | names | map(select(. != "your-tracker-username"))) as $authors
              | (if ($authors | length) > 0 then sub("\n+$"; "") + "\n" + "\n## Authors\n\n" + ($authors | join(", ")) + ".\n" else . end)
              | ((($f.data.reviewer // "") | str) as $own | if $own != "" then $own else $c.default_reviewer end) as $who
              | if $who == "" then .
                else ($c.signoffs[$f.source] // null) as $so
                  | sub("\n+$"; "") + "\n" + "\n## Sign-off\n\n**Reviewer:** \($who). "
                    + (if $so == null or ($so.by | length) == 0 then "Not signed off.\n" else "Signed off by \($so.by | join(", ")) at `\($so.at)`.\n" end) end
            else . end)) as $page
      | {key: ("site/corpus/" + $f.inside), value: ($page | link_doc_paths($f.inside; $held))}) | from_entries) as $pages
  | ($c.files | map(.inside) | sort) as $listed
  | $pages + (if $pages["site/corpus/index.md"] != null then {} else {"site/corpus/index.md": (
      "<!-- Generated by the site skill's corpus pages word from the system repository's docs/. Regenerate it; do not edit it. -->\n# Corpus\n\nThe program's documents as the system repository holds them: its vision, architecture, road map, requirements, and planning hierarchy. Each page is a copy, regenerated from the repository; change the repository's document, not the page.\n\n"
      + (if ($listed | length) == 0 then "No document yet.\n" else "" end)
      + ([$c.files | sort_by(.inside)[] | select(.inside != "index.md") | "- [\(if (.title // "") != "" then .title else (.inside | base | sub("\\.md$"; "")) end)](\(.inside))\n"] | join("")))} end);
