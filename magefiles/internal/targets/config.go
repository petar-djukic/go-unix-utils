// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package targets holds the body of the go-unix-utils mage lifecycle targets
// (srd011-magefiles): build, lint, clean and install over the fields
// configuration.yaml names. The magefile magefiles/orchestrator.go exports
// the targets and calls into this package, because a magefile must be
// package main and a Go test cannot reach build-tagged files.
package targets

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Project is one go-unix-utils checkout's build configuration
// (srd011-magefiles R5.1): the configuration.yaml project section the lifecycle
// targets act on, plus the checkout path and the environment their commands
// run with.
type Project struct {
	root         string
	modulePath   string
	binaryDir    string
	goSourceDirs []string
	magefilesDir string
	env          []string
}

// Load reads the project section of root/configuration.yaml
// (srd011-magefiles R5.1) and returns the Project the Build, Lint, Clean and
// Install targets act on. env is the environment the targets run their go,
// golangci-lint and git commands with.
func Load(root string, env []string) (Project, error) {
	data, err := os.ReadFile(filepath.Join(root, "configuration.yaml"))
	if err != nil {
		return Project{}, fmt.Errorf("read configuration.yaml: %w", err)
	}
	section, err := parseProjectConfig(data)
	if err != nil {
		return Project{}, err
	}
	binaryDir := section.binaryDir
	if binaryDir == "" {
		// srd011-magefiles R1.1: the bin/ default when binary_dir is
		// present but empty.
		binaryDir = "bin"
	}
	return Project{
		root:         root,
		modulePath:   section.modulePath,
		binaryDir:    binaryDir,
		goSourceDirs: section.goSourceDirs,
		magefilesDir: section.magefilesDir,
		env:          env,
	}, nil
}

// ResolveRoot walks up from dir to the nearest go-unix-utils checkout: the
// directory holding both go.mod and configuration.yaml
// (srd011-magefiles R5.1). The walk lets the mage targets locate
// configuration.yaml whether mage runs them from the repository root or from
// the magefiles directory.
func ResolveRoot(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", dir, err)
	}
	for {
		if hasFiles(abs, "go.mod", "configuration.yaml") {
			return abs, nil
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", fmt.Errorf(
				"no go-unix-utils checkout between %s and the filesystem root: a checkout has go.mod and configuration.yaml (srd011-magefiles R5.1)", dir)
		}
		abs = parent
	}
}

// hasFiles reports whether dir holds every named file.
func hasFiles(dir string, names ...string) bool {
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return false
		}
	}
	return true
}

// section is the parsed configuration.yaml project section the targets read:
// the srd011-magefiles R5.1 fields.
type section struct {
	modulePath   string
	binaryDir    string
	goSourceDirs []string
	magefilesDir string
}

// parseProjectConfig parses the project section of configuration.yaml
// (srd011-magefiles R5.1). The file's project section is the YAML block the
// schema fixes — a project mapping of scalar fields and of one
// newline-separated or inline string list — and every listed field must be
// present. Anything else the file holds (comments, blank lines, other
// top-level sections) the parser skips.
func parseProjectConfig(data []byte) (section, error) {
	p := parser{seen: map[string]bool{}}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, raw := range lines {
		if err := p.line(raw, i+1); err != nil {
			return section{}, err
		}
	}
	return p.finish()
}

// parser builds the project section line by line, remembering where the last
// line's reading stands: inside the project section, or reading the
// go_source_dirs list items the section holds.
type parser struct {
	section   section
	seen      map[string]bool
	inProject bool
	listField string
}

// line parses one configuration.yaml line: comments and blanks drop out, a
// top-level name starts or ends the project section, and a member line feeds
// the section when one is open.
func (p *parser) line(raw string, number int) error {
	line := strings.TrimRight(raw, "\r")
	trimmed, err := trimLine(line)
	if err != nil {
		return fmt.Errorf("configuration.yaml line %d: %w", number, err)
	}
	if trimmed == "" {
		return nil
	}
	if strings.HasPrefix(line, "\t") {
		return fmt.Errorf("configuration.yaml line %d: tab indentation is not allowed", number)
	}
	indent := len(line) - len(strings.TrimLeft(line, " "))
	if indent == 0 {
		p.inProject = trimmed == "project:"
		p.listField = ""
		return nil
	}
	if !p.inProject {
		return nil
	}
	return p.member(trimmed, number)
}

// member parses one project-section member line: a go_source_dirs list item
// or a key: value pair.
func (p *parser) member(trimmed string, number int) error {
	if strings.HasPrefix(trimmed, "- ") {
		return p.listItem(strings.TrimSpace(trimmed[2:]), number)
	}
	return p.field(trimmed, number)
}

// listItem appends one - item to the go_source_dirs list the section is
// reading.
func (p *parser) listItem(item string, number int) error {
	if p.listField != "go_source_dirs" {
		return fmt.Errorf("configuration.yaml line %d: unexpected list item outside a go_source_dirs list", number)
	}
	value := unquote(item)
	if value == "" {
		return fmt.Errorf("configuration.yaml line %d: empty go_source_dirs item", number)
	}
	p.section.goSourceDirs = append(p.section.goSourceDirs, value)
	return nil
}

// field splits one project member line at its colon and records the field it
// names, the srd011-magefiles R5.1 fields by name and any other key unread.
func (p *parser) field(trimmed string, number int) error {
	key, value, ok := strings.Cut(trimmed, ":")
	if !ok {
		return fmt.Errorf(
			"configuration.yaml line %d: expected \"key: value\" pairs under project, found %q", number, trimmed)
	}
	key, value = unquote(strings.TrimSpace(key)), unquote(strings.TrimSpace(value))
	p.listField = ""
	switch key {
	case "module_path":
		p.mark(key)
		p.section.modulePath = value
	case "binary_dir":
		p.mark(key)
		p.section.binaryDir = value
	case "magefiles_dir":
		p.mark(key)
		p.section.magefilesDir = value
	case "go_source_dirs":
		p.mark(key)
		items, err := parseList(value)
		if err != nil {
			return fmt.Errorf("configuration.yaml line %d: %w", number, err)
		}
		p.section.goSourceDirs = items
		if len(items) == 0 {
			p.listField = key
		}
	}
	return nil
}

// mark records that the file names a required field.
func (p *parser) mark(field string) {
	p.seen[field] = true
}

// finish requires the srd011-magefiles R5.1 fields present and returns the
// parsed section when the file holds them all.
func (p parser) finish() (section, error) {
	var missing []string
	for _, field := range []string{"module_path", "binary_dir", "go_source_dirs", "magefiles_dir"} {
		if !p.seen[field] {
			missing = append(missing, field)
		}
	}
	if len(missing) > 0 {
		return section{}, fmt.Errorf(
			"configuration.yaml project section is missing %s (srd011-magefiles R5.1 requires module_path, binary_dir, go_source_dirs and magefiles_dir)",
			strings.Join(missing, ", "))
	}
	return p.section, nil
}

// trimLine strips a line's trailing comment and surrounding blanks, keeping
// the '#' characters a quoted value holds.
func trimLine(line string) (string, error) {
	var quote rune
	for i, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return strings.TrimSpace(line[:i]), nil
		}
	}
	return strings.TrimSpace(line), nil
}

// parseList parses a go_source_dirs value: an inline list like
// "[a, b]", an inline empty list "[]", or one value per line when empty.
func parseList(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	if !strings.HasPrefix(value, "[") || !strings.HasSuffix(value, "]") {
		return nil, fmt.Errorf("expected one - item per line or an inline [a, b] list for go_source_dirs, found %q", value)
	}
	inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value, "["), "]"))
	if inner == "" {
		return nil, nil
	}
	var items []string
	for _, item := range strings.Split(inner, ",") {
		item = unquote(strings.TrimSpace(item))
		if item == "" {
			return nil, fmt.Errorf("empty go_source_dirs item in %q", value)
		}
		items = append(items, item)
	}
	return items, nil
}

// unquote removes a matching pair of surrounding quotes from value.
func unquote(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}
