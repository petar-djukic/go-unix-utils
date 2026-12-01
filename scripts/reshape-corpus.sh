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

# SRDs: a requirement item R1.1: {text: ...} is the string itself, and a
# list inside its text is one paragraph per item, as an item holds prose
# only, and an operator that opens the text, such as "+ TOKEN", is inline
# code rather than a list marker; depends_on moves into depends_on_note and package_contract, the
# package's public surface, into external_contracts, both fields the format
# declares with any content, in the order it lists them.
for f in "$docs"/specs/software-requirements/srd*.yaml; do
  [ -e "$f" ] || continue
  yq -i '
    (.requirements[].items[]) |= with_entries(.value |= ((select(tag == "!!map") | .text) // .))
    | (.requirements[].items[]) |= with_entries(.value |= (select(tag == "!!str") | sub("\n[ \t]*- "; "\n\n") | sub("^([-*+]) "; "`$1` ")) // .)
    | with(select(has("depends_on")); .depends_on_note = .depends_on | del(.depends_on))
    | with(select(has("package_contract")); .external_contracts = .package_contract | del(.package_contract))
  ' "$f"
done

# Use cases: the front matter (id, title, test_suite) comes first; a flow
# step {id, step} is F1: <one line>; a touchpoint row T1: "<target> —
# <reason>" is its id, target, and reason.
for f in "$docs"/specs/use-cases/rel*.yaml; do
  [ -e "$f" ] || continue
  yq -i '
    ({"id": .id, "title": .title} + (with_entries(select(.key == "test_suite"))) + .)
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
# SC1 takes the declared key form sc1; each implementation phase is a
# construction_sequence entry, its focus the step and its deliverables the
# guidance; and its risks, which
# the vision format has no field for, become the engineering document
# eng25-risks, one section per risk.
if [ -f "$docs/VISION.yaml" ]; then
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
    | with(select(has("implementation_phases"));
        .construction_sequence = [.implementation_phases[] | {"name": ("phase-" + (.phase | tostring)), "step": .focus, "guidance": .deliverables}]
        | del(.implementation_phases))
    | with_entries(select(.key == "id" or .key == "title" or .key == "executive_summary" or .key == "problem" or .key == "what_this_does" or .key == "why_we_build_this"))
      + with_entries(select(.key == "construction_sequence"))
      + .
    | del(.risks)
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

# ARCHITECTURE: its id is its own, apart from VISION's; each technology
# choice is one line per cell; a component's references end its
# responsibility, as a component declares no references field; each technology
# choice is one line per cell, as the format prints them as a table; and an
# interface's spec_file is the sentence of its summary, as an interface holds
# prose only.
if [ -f "$docs/ARCHITECTURE.yaml" ]; then
  yq -i '
    .id = (if .id == "go-unix-utils" then "go-unix-utils-architecture" else .id end)
    | .components[]? |= (with(select(has("references"));
        .responsibility = ((.responsibility // "" | sub("\s+$"; "")) + " References: " + ([.references[] | tostring] | join(", ")) + ".")
        | del(.references)))
    | .technology_choices[]? |= map_values(tostring | sub("\s*\n\s*"; " ") | sub("^\s+"; "") | sub("\s+$"; ""))
    | .interfaces[]? |= (with(select(has("spec_file"));
      .summary = ((.summary // "" | sub("\s+$"; "")) + (if (.summary // "") != "" then " " else "" end) + "Specified in " + .spec_file + ".")
      | del(.spec_file)))
  ' "$docs/ARCHITECTURE.yaml"
fi

# SPECIFICATIONS: the traceability diagram, a Mermaid block, ends its
# overview, as the format declares no field of its own for it; and it gains
# the indexes the format requires, in the order it lists them: the
# foundation documents, and no config formats or semantic models.
if [ -f "$docs/SPECIFICATIONS.yaml" ]; then
  yq -i '
    with(select(has("traceability_diagram"));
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
# is a sentence of its description.
if [ -f "$docs/road-map.yaml" ]; then
  yq -i '
    .releases[] |= (
      (.status |= (if . == "spec_complete" then "specified" else . end))
      | (.use_cases[]?.status |= (if . == "spec_complete" then "specified" else . end))
      | with(select(has("depends_on"));
          .description = ((.description // "" | sub("\s+$"; "")) + "\n\nDepends on " + (.depends_on | join(", ")) + ".\n")
          | del(.depends_on)))
  ' "$docs/road-map.yaml"
fi
