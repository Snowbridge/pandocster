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

func TestRunCreateWritesLocalAndUser(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	workspace := t.TempDir()
	store := configstore.New(workspace, nil, nil)
	if err := store.MergeArgs(nil); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if code := RunCreate(store, workspace, CreateFlags{}, &stdout); code != 0 {
		t.Fatalf("RunCreate() = %d", code)
	}
	localPath := filepath.Join(workspace, "pandocster.yaml")
	if stdout.String() != "created: "+localPath+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	if code := RunCreate(store, workspace, CreateFlags{User: true, Defaults: true}, &stdout); code != 0 {
		t.Fatalf("RunCreate(user) = %d", code)
	}
	userPath := filepath.Join(home, ".config", "pandocster", "pandocster.yaml")
	if stdout.String() != "created: "+userPath+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunCreateExistingFileReturnsTwo(t *testing.T) {
	workspace := t.TempDir()
	store := configstore.New(workspace, nil, nil)
	path := filepath.Join(workspace, "pandocster.yaml")
	if err := writeConfig(path, "old\n"); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if code := RunCreate(store, workspace, CreateFlags{}, &stdout); code != 2 {
		t.Fatalf("RunCreate() = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func writeConfig(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
