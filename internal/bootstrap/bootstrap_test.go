package bootstrap

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpVersionAndNoCommandSkipJournal(t *testing.T) {
	before := journalFiles(t)

	for _, args := range [][]string{{"--help"}, {"-h"}, {"--version"}, {"-v"}, {}} {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 0 {
			t.Fatalf("Run(%v) = %d, stderr = %q", args, code, stderr.String())
		}
		if stdout.Len() == 0 {
			t.Fatalf("Run(%v) printed no stdout", args)
		}
	}

	after := journalFiles(t)
	if len(after) != len(before) {
		t.Fatalf("help/version created journal files: %v", after)
	}
}

func TestVersionPrintsHardcodedValue(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d", code)
	}
	if !strings.Contains(stdout.String(), "0.1.0") {
		t.Fatalf("version output = %q", stdout.String())
	}
}

func TestUnknownFlagReturnsOne(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--no-such-flag"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
}

func TestConfigPrintsBuiltInDefaultsAndWritesJournal(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)

	before := journalFiles(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
	if stdout.String() != "built-in defaults\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
	after := journalFiles(t)
	if len(after) <= len(before) {
		t.Fatalf("config did not create a journal")
	}
}

func TestConfigVerboseWritesStderr(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	os.Stderr = writer
	t.Cleanup(func() { os.Stderr = original })

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config", "--verbose"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
	_ = writer.Close()
	buf := make([]byte, 2048)
	n, _ := reader.Read(buf)
	if !strings.Contains(string(buf[:n]), "INFO ") {
		t.Fatalf("verbose stderr = %q", string(buf[:n]))
	}
}

func TestMissingWorkspaceReturnsOne(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	missing := filepath.Join(workspace, "missing")
	if code := Run([]string{"config", "--workspace", missing}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
}

func TestInvalidConfigReturnsOne(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	chdir(t, workspace)
	if err := os.WriteFile(filepath.Join(workspace, "pandocster.yaml"), []byte("variables: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
}

func journalFiles(t *testing.T) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(os.TempDir(), "pandocster-log-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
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
	t.Cleanup(func() { _ = os.Chdir(original) })
}
