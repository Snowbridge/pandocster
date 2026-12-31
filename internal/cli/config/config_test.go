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
	if err := writeConfig(path, "pandocster:\n  pandoc:\n    bin: pandoc\n    filters:\n      - a.lua\n      - b.lua\n  variables:\n    MyVar: Value\n"); err != nil {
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
	if !strings.HasPrefix(output, "chain:\nlocal  "+path+"\nargv\nvalues:\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.bin = pandoc  (local)\n") {
		t.Fatalf("stdout = %q", output)
	}
	wantFilters := "pandoc.filters = [" + filepath.Join(workspace, "a.lua") + ", " + filepath.Join(workspace, "b.lua") + "]  (local)\n"
	if !strings.Contains(output, wantFilters) {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "variables.MyVar = Value  (local)\n") {
		t.Fatalf("stdout = %q", output)
	}
	if strings.Contains(output, "(defaults)") {
		t.Fatalf("stdout kept defaults: %q", output)
	}
}

func TestRunPrintsExclusiveChain(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	workspace := t.TempDir()
	store := configstore.New(workspace, nil, nil)
	userPath := filepath.Join(workspace, "user.yaml")
	localPath := filepath.Join(workspace, "pandocster.yaml")
	if err := writeConfig(userPath, "pandocster:\n  pandoc:\n    bin: user-pandoc\n"); err != nil {
		t.Fatal(err)
	}
	if err := writeConfig(localPath, "pandocster:\n  config-mode: exclusive\n  pandoc:\n    bin: local-pandoc\n"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeYAML(userPath, "user"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeYAML(localPath, "local"); err != nil {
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
	if !strings.HasPrefix(output, "chain:\nlocal  "+localPath+"  exclusive\nargv\nvalues:\n") {
		t.Fatalf("stdout = %q", output)
	}
	if strings.Contains(output, "user  ") {
		t.Fatalf("stdout kept user source: %q", output)
	}
}

func TestRunCreateWritesLocalAndUser(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	workspace := t.TempDir()
	store := configstore.New(workspace, nil, nil)
	store.ApplyDefaults()
	if err := store.MergeArgs(nil); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := RunCreate(store, workspace, CreateFlags{}, &stdout, &stderr); code != 0 {
		t.Fatalf("RunCreate() = %d", code)
	}
	localPath := filepath.Join(workspace, "pandocster.yaml")
	if stdout.String() != "created: "+localPath+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	if code := RunCreate(store, workspace, CreateFlags{User: true, Defaults: true}, &stdout, &stderr); code != 0 {
		t.Fatalf("RunCreate(user) = %d", code)
	}
	userPath := filepath.Join(home, ".config", "pandocster", "pandocster.yaml")
	if stdout.String() != "created: "+userPath+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunCreateExistingFileReturnsOne(t *testing.T) {
	workspace := t.TempDir()
	store := configstore.New(workspace, nil, nil)
	path := filepath.Join(workspace, "pandocster.yaml")
	if err := writeConfig(path, "old\n"); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := RunCreate(store, workspace, CreateFlags{}, &stdout, &stderr); code != 1 {
		t.Fatalf("RunCreate() = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q", stdout.String())
	}
	want := "config file already exists: " + path + "; rerun with --force to replace\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func writeConfig(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
