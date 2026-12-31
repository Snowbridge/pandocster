package bootstrap

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpVersionAndNoCommandSkipJournal(t *testing.T) {
	isolateHome(t)
	before := journalFiles(t)

	for _, args := range [][]string{{"--help"}, {"-h"}, {"--version"}, {"-v"}, {}, {"config", "--help"}, {"config", "--version"}, {"config", "-v"}} {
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

func TestConfigPrintsDefaultsAndWritesJournal(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)

	before := journalFiles(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "chain:\ndefaults\nargv\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "pandoc.bin = pandoc  (defaults)\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "numerators = {}  (defaults)\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "variables = {}  (defaults)\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "block-code-processors = {}  (defaults)\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "pandoc.metadata.toc-title = Оглавление  (defaults)\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "pandoc.options.pdf-engine = lualatex  (defaults)\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	after := journalFiles(t)
	if len(after) <= len(before) {
		t.Fatalf("config did not create a journal")
	}
}

func TestConfigMergesUserAndLocal(t *testing.T) {
	workspace := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	chdir(t, workspace)

	temp := t.TempDir()
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	t.Setenv("TMPDIR", temp)
	userDir := filepath.Join(home, ".config", "pandocster")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(userDir, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: user-pandoc\n    metadata:\n      title: User\n")
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    metadata:\n      author: Local\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "user  "+filepath.Join(userDir, "pandocster.yaml")+"\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "local  "+filepath.Join(workspace, "pandocster.yaml")+"\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.bin = user-pandoc  (user)\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.metadata.title = User  (user)\n") {
		t.Fatalf("stdout = %q", output)
	}
	if !strings.Contains(output, "pandoc.metadata.author = Local  (local)\n") {
		t.Fatalf("stdout = %q", output)
	}
}

func TestIgnoreConfigModes(t *testing.T) {
	workspace := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	chdir(t, workspace)

	temp := t.TempDir()
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	t.Setenv("TMPDIR", temp)
	userDir := filepath.Join(home, ".config", "pandocster")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(userDir, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: user-pandoc\n")
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: local-pandoc\n")

	cases := []struct {
		args []string
		want string
		skip string
	}{
		{[]string{"config", "--ignore-config", "user"}, "pandoc.bin = local-pandoc  (local)\n", "user  "},
		{[]string{"--ignore-config", "local", "config"}, "pandoc.bin = user-pandoc  (user)\n", "local  "},
		{[]string{"config", "--ignore-config", "both"}, "pandoc.bin = pandoc  (defaults)\n", "local  "},
	}
	for _, test := range cases {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		if code := Run(test.args, &stdout, &stderr); code != 0 {
			t.Fatalf("Run(%v) = %d, stderr = %q", test.args, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), test.want) {
			t.Fatalf("Run(%v) stdout = %q", test.args, stdout.String())
		}
		if strings.Contains(stdout.String(), test.skip) {
			t.Fatalf("Run(%v) kept ignored source: %q", test.args, stdout.String())
		}
	}
}

func TestInvalidIgnoreConfigReturnsOne(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)

	for _, args := range [][]string{
		{"config", "--ignore-config", ""},
		{"config", "--ignore-config", "all"},
		{"config", "--ignore-config"},
	} {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 1 {
			t.Fatalf("Run(%v) = %d, want 1, stderr = %q", args, code, stderr.String())
		}
	}
}

func TestRepeatedFlagConflictReturnsOne(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config", "--workspace", workspace, "--workspace", t.TempDir()}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1, stderr = %q", code, stderr.String())
	}
}

func TestConfigVerboseWritesStderr(t *testing.T) {
	workspace := isolateHome(t)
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
	buf := make([]byte, 4096)
	n, _ := reader.Read(buf)
	if !strings.Contains(string(buf[:n]), "INFO ") {
		t.Fatalf("verbose stderr = %q", string(buf[:n]))
	}
}

func TestMissingWorkspaceReturnsOne(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	missing := filepath.Join(workspace, "missing")
	if code := Run([]string{"config", "--workspace", missing}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
}

func TestRelativeWorkspace(t *testing.T) {
	root := isolateHome(t)
	chdir(t, root)
	workspace := filepath.Join(root, "project")
	if err := os.Mkdir(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: ./tools/pandoc\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config", "--workspace", "project"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
	want := "pandoc.bin = " + filepath.Join(workspace, "tools", "pandoc") + "  (local)\n"
	if !strings.Contains(stdout.String(), want) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestInvalidConfigReturnsOne(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "variables: {}\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "failed to read parameters:") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestWorkspaceFlagBeforeCommand(t *testing.T) {
	root := isolateHome(t)
	chdir(t, root)
	workspace := filepath.Join(root, "project")
	if err := os.Mkdir(workspace, 0o755); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--workspace", workspace, "config"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
}

func TestConfigCreateLocalUserDefaultAndForce(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)
	home := os.Getenv("HOME")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config", "create"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(create) = %d, stderr = %q", code, stderr.String())
	}
	localPath := filepath.Join(workspace, "pandocster.yaml")
	if stdout.String() != "created: "+localPath+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"config", "create"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run(create existing) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "rerun with --force to replace") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	writeFile(t, localPath, "pandocster:\n  pandoc:\n    bin: pandoc\n    metadata:\n      title: Keep\n")
	stdout.Reset()
	if code := Run([]string{"config", "create", "--force", "--default"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(create force) = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(localPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "title: Keep") || !strings.Contains(string(data), "pandocster:") {
		t.Fatalf("forced yaml = %q", string(data))
	}

	other := t.TempDir()
	stdout.Reset()
	if code := Run([]string{"config", "create", "--user", "--workspace", other}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(create user) = %d, stderr = %q", code, stderr.String())
	}
	userPath := filepath.Join(home, ".config", "pandocster", "pandocster.yaml")
	if stdout.String() != "created: "+userPath+"\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(other, "pandocster.yaml")); err == nil {
		t.Fatal("user create wrote local config")
	}

	stdout.Reset()
	if code := Run([]string{"config"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(config) = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "chain:\n") || !strings.Contains(stdout.String(), "values:\n") {
		t.Fatalf("config stdout = %q", stdout.String())
	}
}

func TestConfigWithoutPandocBinReturnsOne(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    metadata:\n      title: Local\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1, stderr = %q", code, stderr.String())
	}
}

func TestConfigWithYAMLOmitsDefaultsFromChain(t *testing.T) {
	workspace := isolateHome(t)
	chdir(t, workspace)
	writeFile(t, filepath.Join(workspace, "pandocster.yaml"), "pandocster:\n  pandoc:\n    bin: local-pandoc\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"config"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr = %q", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "defaults\n") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "pandoc.bin = local-pandoc  (local)\n") {
		t.Fatalf("stdout = %q", stdout.String())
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

func isolateHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	temp := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	t.Setenv("TMPDIR", temp)
	return t.TempDir()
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

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
