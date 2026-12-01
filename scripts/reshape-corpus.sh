#!/bin/sh
# Reshape go-unix-utils' YAML corpus, written in cobbler's form, into the
# fields sdlc-manager's format declares, so that sdlc-manager's mage markdown
# converts every document in one run (GH-5693). It moves content and loses
# none: a field the format does not declare moves into one it does.
#
# Run once, from the repository root or naming it, before mage markdown:
#
#     scripts/reshape-corpus.sh [repository]
#
# Each rule is idempotent, so a second run changes nothing.
set -eu

root=${1:-.}
docs="$root/docs"
command -v yq > /dev/null || { echo "reshape-corpus: yq is required" >&2; exit 1; }

# slug is the id the format derives from a title: lower case, each run of
# other characters a hyphen, none at either end.
slug='downcase | sub("[^a-z0-9]+"; "-") | sub("^-+"; "") | sub("-+$"; "")'

# Test suites take the name the format declares, test-relNN.N with an
# optional short name: test-rel-01.0 is test-rel01.0, its file renamed and
# every reference to it in the corpus with it.
for f in "$docs"/specs/test-suites/test-rel-*.yaml; do
  [ -e "$f" ] || continue
  mv "$f" "$(dirname "$f")/$(basename "$f" | sed 's/^test-rel-\([0-9]\)/test-rel\1/')"
done
for f in "$docs"/specs/test-suites/*.yaml "$docs"/specs/use-cases/*.yaml "$docs/SPECIFICATIONS.yaml" "$docs/road-map.yaml"; do
  [ -e "$f" ] || continue
  grep -q 'test-rel-[0-9]' "$f" || continue
  yq -i '(.. | select(tag == "!!str")) |= sub("test-rel-([0-9])"; "test-rel${1}")' "$f"
done

# The SRDs' package contracts and dependencies, which sdlc-manager's SRD
# schema gives no field, become the engineering document
# eng27-package-contracts: one section per SRD that holds either, its content
# the YAML it held.
if [ ! -f "$docs/engineering/eng27-package-contracts.yaml" ] && grep -q -E '^(package_contract|depends_on):' "$docs"/specs/software-requirements/srd*.yaml 2> /dev/null; then
  yq ea -N '
    select(has("package_contract") or has("depends_on")) as $s ireduce ([]; . + [{"id": $s.id, "title": $s.title,
      "held": ($s | with_entries(select(.key == "package_contract" or .key == "depends_on")))}])
    | {"id": "eng27-package-contracts",
       "title": "Package contracts",
       "introduction": "Each SRD'"'"'s package contract, the exported symbols and the imports its package may use, and the packages it depends on. They moved here from the SRDs when the corpus became Markdown, as the SRD schema has no field for them (GH-5693). cobbler'"'"'s analyzer reads them through the YAML view of the corpus.",
       "sections": [.[] | {"id": (.id | '"$slug"'), "title": .id,
         "content": ("The package contract of " + .id + ", " + .title + ".\n\n```yaml\n" + (.held | to_yaml | sub("\s+$"; "")) + "\n```")}],
       "references": ["docs/SPECIFICATIONS.yaml -- The index of the SRDs these contracts belong to"]}
  ' "$docs"/specs/software-requirements/srd*.yaml > "$docs/engineering/eng27-package-contracts.yaml"
fi

# SRDs: a requirement item R1.1: {text: ...} is the string itself, and a
# list inside its text is one paragraph per item, as an item holds prose
# only, and an operator that opens the text, such as "+ TOKEN", is inline
# code rather than a list marker; the package contract and dependencies,
# kept in eng27, leave the SRD.
for f in "$docs"/specs/software-requirements/srd*.yaml; do
  [ -e "$f" ] || continue
  yq -i '
    (.requirements[].items[]) |= with_entries(.value |= ((select(tag == "!!map") | .text) // .))
    | (.requirements[].items[]) |= with_entries(.value |= (select(tag == "!!str") | sub("\n[ \t]*- "; "\n\n") | sub("^([-*+]) "; "`$1` ")) // .)
    | del(.depends_on) | del(.package_contract)
  ' "$f"
done

# Use cases: the front matter (id, title, test_suite) comes first; a flow
# step {id, step} is F1: <one line>; a touchpoint row T1: "<target> —
# <reason>" is its id, target, and reason; and a success criterion's bare
# trace AC1 names the SRD it belongs to, srd003-format AC1, when the
# touchpoints name exactly one SRD.
for f in "$docs"/specs/use-cases/rel*.yaml; do
  [ -e "$f" ] || continue
  yq -i '
    ([(.touchpoints // [])[] | .. | select(tag == "!!str") | match("srd[0-9]{3}-[a-z0-9-]*[a-z0-9]"; "g").string] | unique) as $srds
    | with(select(($srds | length) == 1);
        .success_criteria[]?.traces[]? |= (if test("^AC[0-9]+$") then $srds[0] + " " + . else . end))
    | ({"id": .id, "title": .title} + (with_entries(select(.key == "test_suite"))) + .)
    | .flow |= map(
        if has("step") then {(.id): (.step | sub("\s*\n\s*"; " ") | sub("^\s+"; "") | sub("\s+$"; ""))} else . end)
    | .touchpoints |= map(
        if (has("target") | not) and (length == 1) then
          (to_entries | .[0]) as $e
          | ($e.value | tostring) as $v
          | {"id": $e.key,
             "target": ($v | split(" — ") | .[0]),
             "reason": ($v | split(" — ") | .[1:] | join(" — "))}
        else . end)
  ' "$f"
done

# Test suites: each case's normalization is a sentence of its expected_note;
# a banner comment over a group of cases is the family of every case to the
# next banner; no comment stays, as Markdown would drop it. A case's fields
# follow the order the format lists them in: name, description, family,
# expected_note, and then the rest as they were.
for f in "$docs"/specs/test-suites/test-*.yaml; do
  [ -e "$f" ] || continue
  yq -i '
    .test_cases |= (
      .[] as $c ireduce ({"family": "", "cases": []};
        ($c | head_comment | sub("^[#\s-]+"; "") | sub("[\s-]+$"; "") | sub("\n[\s\S]*$"; "")) as $banner
        | .family = (if $banner != "" then $banner else .family end)
        | .family as $fam
        | .cases += [$c
            | (if $fam != "" and (has("family") | not) then .family = $fam else . end)
            | (if has("normalization") then
                 (if (.normalization // "") != "" then
                    .expected_note = ((.expected_note // "") + (if (.expected_note // "") != "" then " " else "" end) + "Normalization: " + (.normalization | tostring) + ".")
                  else . end)
                 | del(.normalization)
               else . end)
            | {"name": .name, "description": .description}
              + with_entries(select(.key == "family" or .key == "expected_note"))
              + .])
      | .cases)
    | ... comments = ""
  ' "$f"
done

# Test suites: a value whose text opens with a tab and runs past one line is
# written on one line with Go escapes, \t for a tab, \n for a newline, and \\
# for a backslash, and its case's expected note says the test feeds the bytes
# they denote. agent-core reads a Markdown document back through yaml.v3,
# which writes such text as a literal block it then cannot parse ("found a
# tab character where an indentation space is expected"), so the corpus would
# not load; and the marker tags hold no fenced YAML that would keep the text
# as it is. The bytes the test feeds stay the same.
for f in "$docs"/specs/test-suites/test-*.yaml; do
  [ -e "$f" ] || continue
  yq -i '
    .test_cases[] |= with(select([.. | select(tag == "!!str" and test("^\t") and test("\n."))] | length > 0);
      .expected_note = ((.expected_note // "") + (if (.expected_note // "") != "" then " " else "" end)
        + "A value whose text opens with a tab is written with Go escapes, \\t for a tab and \\n for a newline, and the test feeds or expects the bytes they denote, as the YAML round trip of the Markdown corpus cannot reload such text (GH-5693).")
      | (.. | select(tag == "!!str" and test("^\t") and test("\n."))) |= (sub("\\\\\\\\"; "\\\\\\\\") | sub("\t"; "\\t") | sub("\n"; "\\n")))
  ' "$f"
done

# The corpus charter leaves retired-id-missing out until go-unix-utils' first
# sdlc-manager release tag: cobbler's release tags froze the test-suite ids
# test-rel-NN.N, which no test-suite name the format declares can hold, so
# the renamed suites can neither keep those ids nor retire them (GH-5693).
charter="$docs/corpus-charter.yaml"
if [ -f "$charter" ] && grep -q '^ *- retired-id-missing$' "$charter"; then
  perl -0pi -e 's/^( *)- retired-id-missing\n/$1# retired-id-missing returns with go-unix-utils'"'"' first sdlc-manager release\n$1# tag. cobbler'"'"'s release tags froze the test-suite ids test-rel-NN.N,\n$1# which no test-suite name the format declares can hold, so the renamed\n$1# suites, test-relNN.N, can neither keep those ids nor retire them (GH-5693).\n/m' "$charter"
fi

# Engineering documents: each section has the id the format derives from its
# title.
for f in "$docs"/engineering/eng*.yaml; do
  [ -e "$f" ] || continue
  yq -i ".sections |= map(.id = (.title | $slug) | {\"id\": .id} + .)" "$f"
done

# An engineering document names its references: eng24 cites eng11 in its
# text and now names it.
eng24="$docs/engineering/eng24-interface-first-decomposition.yaml"
if [ -f "$eng24" ]; then
  yq -i 'with(select(has("references") | not); .references = ["docs/engineering/eng11-stitch-task-sizing.yaml -- Stitch task sizing, which sizes the implementation tasks this decomposition produces"])' "$eng24"
fi

# VISION: its id is its own, apart from ARCHITECTURE's; a success criterion
# SC1 takes the declared key form sc1; and its risks and implementation
# phases, which sdlc-manager's vision schema has no field for, become the
# engineering documents eng25-risks and eng28-implementation-phases, one
# section per risk or phase.
if [ -f "$docs/VISION.yaml" ]; then
  if [ "$(yq '.implementation_phases | length' "$docs/VISION.yaml")" -gt 0 ] && [ ! -f "$docs/engineering/eng28-implementation-phases.yaml" ]; then
    yq '{"id": "eng28-implementation-phases",
      "title": "Implementation phases",
      "introduction": "The phases the vision laid out for building go-unix-utils, each with its focus and deliverables. They moved here from VISION when the corpus became Markdown, as the vision schema has no field for them (GH-5693); the road map holds the releases.",
      "sections": [.implementation_phases[] | {"id": ("phase " + (.phase | tostring) | '"$slug"'), "title": ("Phase " + (.phase | tostring)),
        "content": ("Focus: " + .focus + "\n\nDeliverables: " + .deliverables)}],
      "references": ["docs/VISION.yaml -- The vision these phases build toward", "docs/road-map.yaml -- The releases that carry the phases out"]}
    ' "$docs/VISION.yaml" > "$docs/engineering/eng28-implementation-phases.yaml"
  fi
  if [ "$(yq '.risks | length' "$docs/VISION.yaml")" -gt 0 ] && [ ! -f "$docs/engineering/eng25-risks.yaml" ]; then
    yq "{
      \"id\": \"eng25-risks\",
      \"title\": \"Risks\",
      \"introduction\": \"The risks the vision named for go-unix-utils, each with its impact, likelihood, and mitigation. They moved here from VISION when the corpus became Markdown, as the vision format has no field for risks (GH-5693).\",
      \"sections\": [.risks[] | {
        \"id\": (.risk | $slug),
        \"title\": (.risk | sub(\"\\\\.\$\"; \"\")),
        \"content\": (\"Impact: \" + .impact + \". Likelihood: \" + .likelihood + \".\\n\\n\" + (.mitigation | sub(\"\\\\s+\$\"; \"\")))}],
      \"references\": [\"docs/VISION.yaml -- The vision these risks bear on\"]
    }" "$docs/VISION.yaml" > "$docs/engineering/eng25-risks.yaml"
  fi
  yq -i '
    .id = (if .id == "go-unix-utils" then "go-unix-utils-vision" else .id end)
    | .success_criteria |= with_entries(.key |= downcase)
    | del(.implementation_phases) | del(.risks)
  ' "$docs/VISION.yaml"
fi

# ARCHITECTURE's shared protocols and component dependencies, which the
# architecture format has no field for, become the engineering document
# eng26-shared-protocols: one section per protocol, its pattern a Go block,
# and the dependencies one Mermaid graph.
if [ -f "$docs/ARCHITECTURE.yaml" ] && [ "$(yq '(.shared_protocols // []) + (.component_dependencies // []) | length' "$docs/ARCHITECTURE.yaml")" -gt 0 ] && [ ! -f "$docs/engineering/eng26-shared-protocols.yaml" ]; then
  yq "{
    \"id\": \"eng26-shared-protocols\",
    \"title\": \"Shared protocols and component dependencies\",
    \"introduction\": \"The protocols every utility follows, each with the Go pattern that realizes it, and the dependencies between the SRDs' packages. They moved here from ARCHITECTURE when the corpus became Markdown, as the architecture format has no field for them (GH-5693).\",
    \"sections\": ([(.shared_protocols // [])[] | {
        \"id\": (.name | $slug),
        \"title\": .name,
        \"content\": ((.description // \"\" | sub(\"\\\\s+\$\"; \"\")) + (if (.pattern // \"\") != \"\" then \"\\n\\n\`\`\`go\\n\" + (.pattern | sub(\"\\\\s+\$\"; \"\")) + \"\\n\`\`\`\" else \"\" end))}]
      + (if ((.component_dependencies // []) | length) > 0 then [{
        \"id\": \"component-dependencies\",
        \"title\": \"Component dependencies\",
        \"content\": (\"Each arrow runs from an SRD's package to a package it depends on.\\n\\n\`\`\`mermaid\\ngraph LR\\n\" + ([.component_dependencies[] | \"  \" + .from + \" --> \" + .to] | join(\"\\n\")) + \"\\n\`\`\`\")}] else [] end)),
    \"references\": [\"docs/ARCHITECTURE.yaml -- The architecture these protocols and dependencies belong to\"]
  }" "$docs/ARCHITECTURE.yaml" > "$docs/engineering/eng26-shared-protocols.yaml"
  yq -i 'del(.shared_protocols) | del(.component_dependencies)' "$docs/ARCHITECTURE.yaml"
fi

# ARCHITECTURE: its id is its own, apart from VISION's; a related document is
# its path, a converted document's ending .md; the project structure is one
# paragraph per path; the overview is its summary, then each other part as
# a YAML block; the implementation status is its current focus and one
# paragraph per item of progress; a component's name is a slug; a component's references end its
# responsibility, as a component declares no references field; each technology
# choice is one line per cell, as the format prints them as a table; and an
# interface's spec_file is the sentence of its summary, as an interface holds
# prose only.
if [ -f "$docs/ARCHITECTURE.yaml" ]; then
  yq -i '
    .id = (if .id == "go-unix-utils" then "go-unix-utils-architecture" else .id end)
    | .related_documents[]? |= (if tag == "!!map" then
        (.doc | tostring) as $d
        | (if ($d | test("^docs/(engineering/eng[^/]*|VISION|ARCHITECTURE|SPECIFICATIONS)\\.yaml$")) then ($d | sub("\\.yaml$"; ".md"))
           else $d end)
      else . end)
    | with(select(.project_structure | tag == "!!seq");
        .project_structure = ([.project_structure[] | (.path // "" | tostring) + " — " + (.role // .description // "" | tostring)] | join("\n\n")))
    | .components[]?.name |= ('"$slug"')
    | with(select(.overview | tag == "!!map");
        .overview = ((.overview.summary // "" | sub("\\s+$"; ""))
          + ([.overview | to_entries | .[] | select(.key != "summary")
              | "\n\n" + (.key | sub("_"; " ")) + ":\n\n```yaml\n" + (.value | to_yaml | sub("\\s+$"; "")) + "\n```"] | join(""))))
    | with(select(.implementation_status | tag == "!!map");
        .implementation_status = ((.implementation_status.current_focus // "" | sub("\\s+$"; ""))
          + ([(.implementation_status.progress // [])[] | "\n\n" + (to_entries | .[0] | .key + ": " + (.value | tostring))] | join(""))))
    | .components[]? |= (with(select(has("references"));
        .responsibility = ((.responsibility // "" | sub("\s+$"; "")) + " References: " + ([.references[] | tostring] | join(", ")) + ".")
        | del(.references)))
    | .technology_choices[]? |= map_values(tostring | sub("\s*\n\s*"; " ") | sub("^\s+"; "") | sub("\s+$"; ""))
    | .interfaces[]? |= (with(select(has("spec_file"));
      .summary = ((.summary // "" | sub("\s+$"; "")) + (if (.summary // "") != "" then " " else "" end) + "Specified in " + .spec_file + ".")
      | del(.spec_file)))
  ' "$docs/ARCHITECTURE.yaml"
fi

# SPECIFICATIONS: the SRD to use case mapping, which the specifications
# schema has no field for, becomes the engineering document
# eng29-srd-use-case-traceability, one table; a roadmap summary entry
# takes its release's status from the road map, the tracking database, as the
# summary's own had gone stale, and spec_complete is specified; a test suite
# index entry takes its suite's title, where the index's own had gone stale;
# the coverage notes are one coverage gap entry; the traceability diagram, a
# Mermaid block, ends its
# overview, as the format declares no field of its own for it; and it gains
# the indexes the format requires, in the order it lists them: the
# foundation documents, and no config formats or semantic models.
if [ -f "$docs/SPECIFICATIONS.yaml" ]; then
  if [ "$(yq '.srd_to_use_case_mapping | length' "$docs/SPECIFICATIONS.yaml")" -gt 0 ] && [ ! -f "$docs/engineering/eng29-srd-use-case-traceability.yaml" ]; then
    yq '{"id": "eng29-srd-use-case-traceability",
      "title": "SRD to use case traceability",
      "introduction": "Which SRD each use case exercises, why the use case needs it, and how far the use case covers it. This table moved here from SPECIFICATIONS when the corpus became Markdown, as the specifications schema has no field for it (GH-5693).",
      "sections": [{"id": "mapping", "title": "Mapping",
        "content": ("| Use case | SRD | Why required | Coverage |\n| --- | --- | --- | --- |\n"
          + ([.srd_to_use_case_mapping[] | "| " + ([.use_case, .srd, .why_required, .coverage] | map(. // "" | tostring | sub("\\s*\\n\\s*"; " ") | sub("\\|"; "/") | sub("\\s+$"; "")) | join(" | ")) + " |"] | join("\n")))}],
      "references": ["docs/SPECIFICATIONS.yaml -- The index of SRDs, use cases, and test suites this table traces"]}
    ' "$docs/SPECIFICATIONS.yaml" > "$docs/engineering/eng29-srd-use-case-traceability.yaml"
  fi
  RM="$docs/road-map.yaml" ROOT="$root" yq -i '
    del(.srd_to_use_case_mapping)
    | .test_suite_index[]? |= (.title = (load(strenv(ROOT) + "/" + .path).title // .title))
    | .roadmap_summary[]? |= (.version as $v | .status as $own
        | .status = ([load(strenv(RM)).releases[] | select(.version == $v or ("rel" + .version) == $v) | .status] | .[0] // $own))
    | .roadmap_summary[]?.status |= (if . == "spec_complete" then "specified" else . end)
    | with(select(.coverage_gaps | tag == "!!str"); .coverage_gaps = [{"id": "coverage-notes", "gap": .coverage_gaps}])
    | with(select(has("traceability_diagram"));
      .overview = ((.overview // "" | sub("\s+$"; "")) + "\n\n" + (.traceability_diagram | sub("\s+$"; "")) + "\n")
      | del(.traceability_diagram))
    | if has("foundation_document_index") then . else
        with_entries(select(.key == "id" or .key == "title" or .key == "overview" or .key == "roadmap_summary"))
        + {"foundation_document_index": [
            {"path": "docs/VISION.yaml", "id": "go-unix-utils-vision"},
            {"path": "docs/ARCHITECTURE.yaml", "id": "go-unix-utils-architecture"},
            {"path": "docs/constitutions/design.md", "id": "design"},
            {"path": "docs/road-map.yaml", "id": "go-unix-utils-roadmap"}]}
        + with_entries(select(.key == "srd_index"))
        + {"config_format_index": [], "semantic_model_index": []}
        + .
      end
  ' "$docs/SPECIFICATIONS.yaml"
fi

# The road map stays YAML, the tracking database, in the schema's enums: a
# release or use case spec_complete is specified, and a release's depends_on
# is a sentence of its description; a release lists its version, name,
# description, and status first, in the order the doctor writes them.
if [ -f "$docs/road-map.yaml" ]; then
  yq -i '
    .releases[] |= (
      (.status |= (if . == "spec_complete" then "specified" else . end))
      | (.use_cases[]?.status |= (if . == "spec_complete" then "specified" else . end))
      | with(select(has("depends_on"));
          .description = ((.description // "" | sub("\s+$"; "")) + "\n\nDepends on " + (.depends_on | join(", ")) + ".\n")
          | del(.depends_on))
      | (with_entries(select(.key == "version")) + with_entries(select(.key == "name"))
        + with_entries(select(.key == "description")) + with_entries(select(.key == "status")) + .))
  ' "$docs/road-map.yaml"
fi
