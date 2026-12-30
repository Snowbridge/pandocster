package configstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Snowbridge/pandocster/internal/platform/logger"
)

func TestLoadUsesBuiltInDefaults(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)

	store, err := Load(CLIParams{}, nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if store.ConfigName() != "built-in defaults" {
		t.Fatalf("ConfigName() = %q", store.ConfigName())
	}
	pandoc, _ := store.Values()["pandoc"].(map[string]any)
	if pandoc["bin"] != "pandoc" {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
}

func TestLoadPrefersLocalConfig(t *testing.T) {
	workspace := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	chdir(t, workspace)

	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: local-pandoc\n")
	userDir := filepath.Join(home, ".config", "pandocster")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(userDir, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: user-pandoc\n")

	store, err := Load(CLIParams{}, nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if store.ConfigName() != filepath.Join(workspace, "pandocster.yaml") {
		t.Fatalf("ConfigName() = %q", store.ConfigName())
	}
	pandoc := store.Values()["pandoc"].(map[string]any)
	if pandoc["bin"] != "local-pandoc" {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
}

func TestLoadUsesUserConfig(t *testing.T) {
	workspace := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	chdir(t, workspace)

	userDir := filepath.Join(home, ".config", "pandocster")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	userPath := filepath.Join(userDir, "pandocster.yaml")
	writeFile(t, userPath, "pandocster:\n  pandoc:\n    bin: user-pandoc\n")

	store, err := Load(CLIParams{}, nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if store.ConfigName() != userPath {
		t.Fatalf("ConfigName() = %q, want %q", store.ConfigName(), userPath)
	}
}

func TestLoadRejectsInvalidDocuments(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)

	cases := []string{
		"pandocster: [\n",
		"variables: {}\n",
		"pandocster:\n  pandoc:\n    bin: a\n    bin: b\n",
	}
	for _, content := range cases {
		writeFile(t, filepath.Join(workspace, "pandocster.yaml"), content)
		if _, err := Load(CLIParams{}, nil); err == nil {
			t.Fatalf("Load() expected error for %q", content)
		}
	}
}

func TestLoadWarnsUnknownKey(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  extra: true\n")

	log, err := logger.Open(false, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = log.Close()
		_ = os.Remove(log.Path())
	})

	if _, err := Load(CLIParams{}, log); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestRelativeWorkspaceAndPathExpansion(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	chdir(t, root)
	workspace := filepath.Join(root, "project")
	if err := os.Mkdir(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: ./tools/pandoc\n")

	store, err := Load(CLIParams{Workspace: "project", WorkspaceSet: true}, nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if store.Workspace() != workspace {
		t.Fatalf("Workspace() = %q, want %q", store.Workspace(), workspace)
	}
	pandoc := store.Values()["pandoc"].(map[string]any)
	wantBin := filepath.Join(workspace, "tools", "pandoc")
	if pandoc["bin"] != wantBin {
		t.Fatalf("pandoc.bin = %#v, want %q", pandoc["bin"], wantBin)
	}
}

func TestCLIOverridesConfig(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: file-pandoc\n")

	store, err := Load(CLIParams{Values: map[string]any{"pandoc.bin": "cli-pandoc"}}, nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	pandoc := store.Values()["pandoc"].(map[string]any)
	if pandoc["bin"] != "cli-pandoc" {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(original)
	})
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
