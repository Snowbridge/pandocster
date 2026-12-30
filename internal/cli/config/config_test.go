package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Snowbridge/pandocster/internal/platform/configstore"
)

func TestRunPrintsChainAndValues(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	workspace := t.TempDir()
	store := configstore.New(workspace, nil, nil)
	path := filepath.Join(workspace, "pandocster.yaml")
	if err := writeConfig(path, "pandocster:\n  pandoc:\n    filters:\n      - a.lua\n      - b.lua\n  variables:\n    MyVar: Value\n"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeArgs(nil); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if code := Run(store, workspace, &stdout); code != 0 {
		t.Fatalf("Run() = %d", code)
	}

	output := stdout.String()
	if !strings.HasPrefix(output, "chain:\ndefaults\nlocal  "+path+"\nargv\nvalues:\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.bin = pandoc  (defaults)\n") {
		t.Fatalf("stdout = %q", output)
	}
	wantFilters := "pandoc.filters = [" + filepath.Join(workspace, "a.lua") + ", " + filepath.Join(workspace, "b.lua") + "]  (local)\n"
	if !strings.Contains(output, wantFilters) {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "variables.MyVar = Value  (local)\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "numerators.#.delimiter = .  (defaults)\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.metadata.lang = ru  (defaults)\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.options.toc = true  (defaults)\n") {
		t.Fatalf("stdout = %q", output)
	}
}

func writeConfig(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
