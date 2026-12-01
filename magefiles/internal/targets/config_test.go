// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package targets

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// projectYAML is the project section the checkout's configuration.yaml holds,
// so the parser tests run over the shape the contract actually uses.
const projectYAML = `# comment line
project:
  module_path: github.com/petar-djukic/go-unix-utils
  binary_dir: bin
  go_source_dirs:
    - cmd
    - pkg
    - magefiles
  magefiles_dir: magefiles
`

// wantProjectSection is what projectYAML parses to.
var wantProjectSection = section{
	modulePath:   "github.com/petar-djukic/go-unix-utils",
	binaryDir:    "bin",
	goSourceDirs: []string{"cmd", "pkg", "magefiles"},
	magefilesDir: "magefiles",
}

// parseCase is one TestParseProjectTable row: a configuration.yaml project
// section to parse, the section it must yield, or the error substring it must
// report.
type parseCase struct {
	name    string
	in      string
	want    section
	wantErr string
}

// checkParse asserts one parseProjectConfig row of the R5.1 table.
func checkParse(t *testing.T, tc parseCase) {
	t.Helper()
	got, err := parseProjectConfig([]byte(tc.in))
	if tc.wantErr != "" {
		if err == nil {
			t.Fatalf("parse want %q, got section %+v", tc.wantErr, got)
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("error = %q, want it to contain %q", err, tc.wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !reflect.DeepEqual(got, tc.want) {
		t.Errorf("section = %+v, want %+v", got, tc.want)
	}
}

// TestParseProjectTable covers the shapes configuration.yaml holds and the
// ones it must reject, per the test-rel00.0 configuration contract
// (srd011-magefiles R5.1).
func TestParseProjectTable(t *testing.T) {
	for _, tc := range []parseCase{
		{
			name: "commented project section",
			in:   projectYAML,
			want: wantProjectSection,
		},
		{
			name: "quoted values and inline list",
			in: `project:
  module_path: "github.com/example/go-unix-utils"
  binary_dir: 'bin2'
  go_source_dirs: [a, b]
  magefiles_dir: "mage"
`,
			want: section{
				modulePath:   "github.com/example/go-unix-utils",
				binaryDir:    "bin2",
				goSourceDirs: []string{"a", "b"},
				magefilesDir: "mage",
			},
		},
		{
			name: "empty binary_dir keeps its present-but-empty value",
			in: `project:
  module_path: github.com/example/go-unix-utils
  binary_dir:
  go_source_dirs: []
  magefiles_dir: mage
`,
			want: section{
				modulePath:   "github.com/example/go-unix-utils",
				goSourceDirs: nil,
				magefilesDir: "mage",
			},
		},
		{
			name: "other top-level sections pass unread",
			in: `scaffold:
  generated: true

# go-unix-utils build configuration
project:
  module_path: m
  binary_dir: bin
  go_source_dirs:
    - cmd
  magefiles_dir: mage
scaffold_stats:
  runs: 11
`,
			want: section{
				modulePath:   "m",
				binaryDir:    "bin",
				goSourceDirs: []string{"cmd"},
				magefilesDir: "mage",
			},
		},
		{
			name: "hash inside a quoted value stays",
			in: `project:
  module_path: "example.com/go-unix-utils#v1"
  binary_dir: bin
  go_source_dirs: []
  magefiles_dir: mage
`,
			want: section{
				modulePath:   "example.com/go-unix-utils#v1",
				binaryDir:    "bin",
				magefilesDir: "mage",
			},
		},
		{
			name:    "no project section",
			in:      "# just a comment\n",
			wantErr: "project section is missing module_path, binary_dir, go_source_dirs, magefiles_dir",
		},
		{
			name:    "missing go_source_dirs",
			in:      "project:\n  module_path: m\n  binary_dir: bin\n  magefiles_dir: mage\n",
			wantErr: "missing go_source_dirs",
		},
		{
			name:    "missing magefiles_dir and module_path",
			in:      "project:\n  binary_dir: bin\n  go_source_dirs: []\n",
			wantErr: "missing module_path, magefiles_dir",
		},
		{
			name:    "tab indentation",
			in:      "project:\n\tmodule_path: m\n",
			wantErr: "tab indentation is not allowed",
		},
		{
			name:    "project member without colon",
			in:      "project:\n  module_path m\n",
			wantErr: `expected "key: value" pairs under project, found "module_path m"`,
		},
		{
			name:    "list item outside a go_source_dirs list",
			in:      "project:\n  module_path: m\n    - cmd\n",
			wantErr: "unexpected list item outside a go_source_dirs list",
		},
		{
			name:    "scalar go_source_dirs",
			in:      "project:\n  module_path: m\n  binary_dir: bin\n  go_source_dirs: cmd\n  magefiles_dir: mage\n",
			wantErr: "one - item per line or an inline [a, b] list for go_source_dirs",
		},
		{
			name:    "empty quoted list item",
			in:      "project:\n  module_path: m\n  binary_dir: bin\n  go_source_dirs:\n    - \"\"\n  magefiles_dir: mage\n",
			wantErr: "empty go_source_dirs item",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkParse(t, tc)
		})
	}
}

// TestLoadProjectSection covers srd011-magefiles R5.1 over the checkout's own
// configuration.yaml: the project fields the targets read are present, and
// Load returns them with the checkout and environment the targets act on.
func TestLoadProjectSection(t *testing.T) {
	p, err := Load(repoRoot(t), os.Environ())
	if err != nil {
		t.Fatalf("load configuration.yaml: %v", err)
	}
	if p.modulePath != wantProjectSection.modulePath {
		t.Errorf("modulePath = %q, want %q (the go.mod module path)", p.modulePath, wantProjectSection.modulePath)
	}
	if p.binaryDir != "bin" {
		t.Errorf("binaryDir = %q, want the bin/ dir the use case builds to", p.binaryDir)
	}
	if want := []string{"cmd", "pkg", "magefiles"}; !reflect.DeepEqual(p.goSourceDirs, want) {
		t.Errorf("goSourceDirs = %v, want the dirs lint runs on %v", p.goSourceDirs, want)
	}
	if p.magefilesDir != "magefiles" {
		t.Errorf("magefilesDir = %q, want the magefiles directory", p.magefilesDir)
	}
	if p.root != repoRoot(t) {
		t.Errorf("root = %q, want the resolved checkout %q", p.root, repoRoot(t))
	}
}

// TestLoadAppliesBinaryDirDefault covers srd011-magefiles R1.1's bin/ default:
// a binary_dir present but empty loads the bin directory the use case builds
// to.
func TestLoadAppliesBinaryDirDefault(t *testing.T) {
	root := t.TempDir()
	config := "project:\n  module_path: m\n  binary_dir:\n  go_source_dirs: []\n  magefiles_dir: mage\n"
	if err := os.WriteFile(filepath.Join(root, "configuration.yaml"), []byte(config), 0o644); err != nil {
		t.Fatalf("write configuration.yaml: %v", err)
	}
	p, err := Load(root, nil)
	if err != nil {
		t.Fatalf("load configuration.yaml: %v", err)
	}
	if p.binaryDir != "bin" {
		t.Errorf("binaryDir = %q, want the bin default for an empty binary_dir", p.binaryDir)
	}
	if p.root != root {
		t.Errorf("root = %q, want %q", p.root, root)
	}
}

// TestLoadReportsMissingConfiguration covers Load's contract error when the
// checkout has no configuration.yaml for the targets to read.
func TestLoadReportsMissingConfiguration(t *testing.T) {
	if _, err := Load(t.TempDir(), nil); err == nil {
		t.Error("Load outside a checkout wants an error, got none")
	}
}

// TestResolveRoot reaches the nearest checkout from inside it and reports the
// contract error outside one (srd011-magefiles R5.1).
func TestResolveRoot(t *testing.T) {
	root, err := ResolveRoot(".")
	if err != nil {
		t.Fatalf("resolve the test tree's checkout: %v", err)
	}
	for _, name := range []string{"go.mod", "configuration.yaml"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("stat %s under the resolved root: %v", name, err)
		}
	}
	if root != repoRoot(t) {
		t.Errorf("resolved root = %q", root)
	}
	if _, err := ResolveRoot(t.TempDir()); err == nil {
		t.Error("ResolveRoot outside a checkout wants an error, got none")
	}
}
