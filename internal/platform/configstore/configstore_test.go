package configstore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Snowbridge/pandocster/internal/platform/logger"
)

func TestNewStartsEmpty(t *testing.T) {
	isolateEnv(t)
	store := New(t.TempDir(), nil, nil)
	if len(store.Values()) != 0 {
		t.Fatalf("values = %#v", store.Values())
	}
	if len(store.Chain()) != 0 {
		t.Fatalf("chain = %#v", store.Chain())
	}
}

func TestApplyDefaultsWritesDefaults(t *testing.T) {
	isolateEnv(t)
	store := New(t.TempDir(), nil, nil)
	store.ApplyDefaults()
	if store.Source("pandoc.bin") != "defaults" {
		t.Fatalf("source = %q", store.Source("pandoc.bin"))
	}
	pandoc := store.Values()["pandoc"].(map[string]any)
	if pandoc["bin"] != "pandoc" {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
	numerators := store.Values()["numerators"].(map[string]any)
	if len(numerators) != 0 || store.Source("numerators") != "defaults" {
		t.Fatalf("numerators = %#v source=%q", numerators, store.Source("numerators"))
	}
	variables := store.Values()["variables"].(map[string]any)
	if len(variables) != 0 || store.Source("variables") != "defaults" {
		t.Fatalf("variables = %#v source=%q", variables, store.Source("variables"))
	}
	processors := store.Values()["block-code-processors"].(map[string]any)
	if len(processors) != 0 || store.Source("block-code-processors") != "defaults" {
		t.Fatalf("block-code-processors = %#v source=%q", processors, store.Source("block-code-processors"))
	}
	metadata := pandoc["metadata"].(map[string]any)
	if metadata["lang"] != "ru" || metadata["toc-title"] != "Оглавление" {
		t.Fatalf("pandoc.metadata = %#v", metadata)
	}
	options := pandoc["options"].(map[string]any)
	if options["toc"] != true || options["toc-depth"] != 3 || options["pdf-engine"] != "lualatex" {
		t.Fatalf("pandoc.options = %#v", options)
	}
	chain := store.Chain()
	if len(chain) != 1 || chain[0].ID != "defaults" {
		t.Fatalf("chain = %#v", chain)
	}
}

func TestMergeYAMLKeepsInheritedKeys(t *testing.T) {
	workspace := t.TempDir()
	userPath := filepath.Join(workspace, "user.yaml")
	localPath := filepath.Join(workspace, "local.yaml")
	writeFile(t, userPath, "pandocster:\n  pandoc:\n    bin: user-pandoc\n    metadata:\n      title: User\n")
	writeFile(t, localPath, "pandocster:\n  pandoc:\n    metadata:\n      author: Local\n")

	store := New(workspace, nil, nil)
	if err := store.MergeYAML(userPath, "user"); err != nil {
		t.Fatalf("MergeYAML(user) error = %v", err)
	}
	if err := store.MergeYAML(localPath, "local"); err != nil {
		t.Fatalf("MergeYAML(local) error = %v", err)
	}

	pandoc := store.Values()["pandoc"].(map[string]any)
	if pandoc["bin"] != "user-pandoc" {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
	if store.Source("pandoc.bin") != "user" {
		t.Fatalf("pandoc.bin source = %q", store.Source("pandoc.bin"))
	}
	metadata := pandoc["metadata"].(map[string]any)
	if metadata["title"] != "User" || metadata["author"] != "Local" {
		t.Fatalf("metadata = %#v", metadata)
	}
	if store.Source("pandoc.metadata.title") != "user" {
		t.Fatalf("title source = %q", store.Source("pandoc.metadata.title"))
	}
	if store.Source("pandoc.metadata.author") != "local" {
		t.Fatalf("author source = %q", store.Source("pandoc.metadata.author"))
	}
}

func TestConfigModeInclusiveKeepsMerge(t *testing.T) {
	workspace := t.TempDir()
	userPath := writeNamedConfig(t, workspace, "user.yaml", "pandocster:\n  pandoc:\n    bin: user-pandoc\n    metadata:\n      title: User\n")
	cases := []string{
		"pandocster:\n  pandoc:\n    metadata:\n      author: Local\n",
		"pandocster:\n  config-mode: inclusive\n  pandoc:\n    metadata:\n      author: Local\n",
		"pandocster:\n  config-mode: null\n  pandoc:\n    metadata:\n      author: Local\n",
	}
	for _, content := range cases {
		store := New(workspace, nil, nil)
		if err := store.MergeYAML(userPath, "user"); err != nil {
			t.Fatal(err)
		}
		localPath := writeNamedConfig(t, workspace, "local.yaml", content)
		if err := store.MergeYAML(localPath, "local"); err != nil {
			t.Fatalf("MergeYAML(%q) error = %v", content, err)
		}
		pandoc := store.Values()["pandoc"].(map[string]any)
		if pandoc["bin"] != "user-pandoc" {
			t.Fatalf("pandoc.bin = %#v for %q", pandoc["bin"], content)
		}
		chain := store.Chain()
		if len(chain) != 2 || chain[0].ID != "user" || chain[1].ID != "local" || chain[1].Exclusive {
			t.Fatalf("chain = %#v for %q", chain, content)
		}
	}
}

func TestConfigModeExclusiveReplacesStore(t *testing.T) {
	workspace := t.TempDir()
	userPath := writeNamedConfig(t, workspace, "user.yaml", "pandocster:\n  pandoc:\n    bin: user-pandoc\n    metadata:\n      title: User\n")
	localPath := writeNamedConfig(t, workspace, "local.yaml", "pandocster:\n  config-mode: exclusive\n  pandoc:\n    bin: local-pandoc\n")

	store := New(workspace, nil, nil)
	store.ApplyDefaults()
	if err := store.MergeYAML(userPath, "user"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeYAML(localPath, "local"); err != nil {
		t.Fatal(err)
	}

	values := store.Values()
	pandoc := values["pandoc"].(map[string]any)
	if pandoc["bin"] != "local-pandoc" {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
	if _, exists := pandoc["metadata"]; exists {
		t.Fatalf("user metadata kept: %#v", pandoc)
	}
	if store.Source("pandoc.bin") != "local" {
		t.Fatalf("pandoc.bin source = %q", store.Source("pandoc.bin"))
	}
	if values["config-mode"] != "exclusive" {
		t.Fatalf("config-mode = %#v", values["config-mode"])
	}
	chain := store.Chain()
	if len(chain) != 1 || chain[0].ID != "local" || chain[0].Path != localPath || !chain[0].Exclusive {
		t.Fatalf("chain = %#v", chain)
	}
}

func TestConfigModeExclusiveKeepsArgv(t *testing.T) {
	workspace := t.TempDir()
	path := writeNamedConfig(t, workspace, "local.yaml", "pandocster:\n  config-mode: exclusive\n  pandoc:\n    bin: local-pandoc\n")
	store := New(workspace, nil, nil)
	store.ApplyDefaults()
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeArgs([]Flag{{Name: "prepared", Value: "cli", HasDefault: false, Changed: true}}); err != nil {
		t.Fatal(err)
	}
	if store.Values()["prepared"] != "cli" || store.Source("prepared") != "argv" {
		t.Fatalf("prepared = %#v source=%q", store.Values()["prepared"], store.Source("prepared"))
	}
	if store.Values()["pandoc"].(map[string]any)["bin"] != "local-pandoc" {
		t.Fatalf("pandoc.bin = %#v", store.Values()["pandoc"])
	}
	chain := store.Chain()
	if len(chain) != 2 || !chain[0].Exclusive || chain[1].ID != "argv" {
		t.Fatalf("chain = %#v", chain)
	}
}

func TestConfigModeRejectsInvalidValue(t *testing.T) {
	workspace := t.TempDir()
	store := New(workspace, nil, nil)
	cases := []string{
		"pandocster:\n  config-mode: other\n",
		"pandocster:\n  config-mode: true\n",
		"pandocster:\n  config-mode: 1\n",
	}
	for _, content := range cases {
		path := writeNamedConfig(t, workspace, "pandocster.yaml", content)
		if err := store.MergeYAML(path, "local"); err == nil {
			t.Fatalf("MergeYAML() expected error for %q", content)
		}
	}
}

func TestMergeYAMLReplacesStringArray(t *testing.T) {
	workspace := t.TempDir()
	userPath := filepath.Join(workspace, "user.yaml")
	localPath := filepath.Join(workspace, "local.yaml")
	writeFile(t, userPath, "pandocster:\n  pandoc:\n    filters:\n      - a.lua\n      - b.lua\n")
	writeFile(t, localPath, "pandocster:\n  pandoc:\n    filters:\n      - c.lua\n")

	store := New(workspace, nil, nil)
	if err := store.MergeYAML(userPath, "user"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeYAML(localPath, "local"); err != nil {
		t.Fatal(err)
	}

	filters := store.Values()["pandoc"].(map[string]any)["filters"].([]any)
	if len(filters) != 1 || filters[0] != filepath.Join(workspace, "c.lua") {
		t.Fatalf("filters = %#v", filters)
	}
	if store.Source("pandoc.filters") != "local" {
		t.Fatalf("filters source = %q", store.Source("pandoc.filters"))
	}
}

func TestNullDeletesKeys(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  pandoc:\n    bin: custom\n    filters:\n      - a.lua\n  variables:\n    Name: keep\n    Drop: gone\n")

	store := New(workspace, nil, nil)
	if err := store.MergeYAML(path, "user"); err != nil {
		t.Fatal(err)
	}

	resetPath := filepath.Join(workspace, "reset.yaml")
	writeFile(t, resetPath, "pandocster:\n  pandoc:\n    bin: null\n    filters: null\n  variables:\n    Drop: null\n    Missing: null\n")
	if err := store.MergeYAML(resetPath, "local"); err != nil {
		t.Fatal(err)
	}

	pandoc := store.Values()["pandoc"].(map[string]any)
	if _, exists := pandoc["bin"]; exists {
		t.Fatalf("pandoc.bin kept: %#v", pandoc)
	}
	if _, exists := pandoc["filters"]; exists {
		t.Fatalf("filters kept: %#v", pandoc)
	}
	variables := store.Values()["variables"].(map[string]any)
	if _, exists := variables["Drop"]; exists {
		t.Fatalf("variables = %#v", variables)
	}
	if variables["Name"] != "keep" {
		t.Fatalf("variables = %#v", variables)
	}
}

func TestValidateRequiredNeedsPandocBin(t *testing.T) {
	store := New(t.TempDir(), nil, nil)
	if err := store.ValidateRequired(); err == nil {
		t.Fatal("ValidateRequired() expected missing pandoc.bin")
	}
	store.ApplyDefaults()
	if err := store.ValidateRequired(); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyRootIsAccepted(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n")
	store := New(workspace, nil, nil)
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatalf("MergeYAML() error = %v", err)
	}
}

func TestPreservesKeyCase(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  variables:\n    MyVar: Value\n")
	store := New(workspace, nil, nil)
	if err := store.MergeYAML(path, "user"); err != nil {
		t.Fatal(err)
	}
	variables := store.Values()["variables"].(map[string]any)
	if variables["MyVar"] != "Value" {
		t.Fatalf("variables = %#v", variables)
	}
}

func TestExpandsKnownPathsOnly(t *testing.T) {
	workspace := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  pandoc:\n    bin: ./tools/pandoc\n    filters:\n      - filters/a.lua\n  variables:\n    note: and/or\n")

	store := New(workspace, nil, nil)
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	pandoc := store.Values()["pandoc"].(map[string]any)
	if pandoc["bin"] != filepath.Join(workspace, "tools", "pandoc") {
		t.Fatalf("pandoc.bin = %#v", pandoc["bin"])
	}
	filters := pandoc["filters"].([]any)
	if filters[0] != filepath.Join(workspace, "filters", "a.lua") {
		t.Fatalf("filters = %#v", filters)
	}
	if store.Values()["variables"].(map[string]any)["note"] != "and/or" {
		t.Fatalf("variables = %#v", store.Values()["variables"])
	}

	homePath := filepath.Join(workspace, "home.yaml")
	writeFile(t, homePath, "pandocster:\n  pandoc:\n    bin: ~/bin/pandoc\n")
	if err := store.MergeYAML(homePath, "user"); err != nil {
		t.Fatal(err)
	}
	if store.Values()["pandoc"].(map[string]any)["bin"] != filepath.Join(home, "bin", "pandoc") {
		t.Fatalf("home bin = %#v", store.Values()["pandoc"].(map[string]any)["bin"])
	}
}

func TestBarePandocBinStaysBare(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  pandoc:\n    bin: mypandoc\n")
	store := New(workspace, nil, nil)
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	if store.Values()["pandoc"].(map[string]any)["bin"] != "mypandoc" {
		t.Fatalf("pandoc.bin = %#v", store.Values()["pandoc"].(map[string]any)["bin"])
	}
}

func TestRejectsInvalidDocuments(t *testing.T) {
	workspace := t.TempDir()
	store := New(workspace, nil, nil)
	cases := []string{
		"pandocster: [\n",
		"variables: {}\n",
		"pandocster:\n  pandoc:\n    bin: a\n    bin: b\n",
		"pandocster: text\n",
	}
	for _, content := range cases {
		path := filepath.Join(workspace, "pandocster.yaml")
		writeFile(t, path, content)
		if err := store.MergeYAML(path, "local"); err == nil {
			t.Fatalf("MergeYAML() expected error for %q", content)
		}
	}
	if err := store.MergeYAML(filepath.Join(workspace, "missing.yaml"), "local"); err == nil {
		t.Fatal("MergeYAML() expected read error")
	}
}

func TestUnknownKeysWarnAndDrop(t *testing.T) {
	isolateEnv(t)
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "extra: true\npandocster:\n  extra: true\n  debug: true\n  workspace: here\n  pandoc:\n    bin: pandoc\n    unknown: 1\n")

	log, err := logger.Open(false, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = log.Close()
		_ = os.Remove(log.Path())
	})

	store := New(workspace, log, []Flag{{Name: "workspace", HasDefault: false}})
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	values := store.Values()
	if _, exists := values["extra"]; exists {
		t.Fatalf("unknown key kept: %#v", values)
	}
	if _, exists := values["debug"]; exists {
		t.Fatalf("service flag kept: %#v", values)
	}
	pandoc := values["pandoc"].(map[string]any)
	if _, exists := pandoc["unknown"]; exists {
		t.Fatalf("unknown pandoc key kept: %#v", pandoc)
	}
}

func TestYAMLKeepsFlagWithoutDefault(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  prepared: out\n")
	store := New(workspace, nil, []Flag{{Name: "prepared", HasDefault: false}})
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	if store.Values()["prepared"] != "out" {
		t.Fatalf("prepared = %#v", store.Values()["prepared"])
	}
}

func TestMergeArgsSelectsFlags(t *testing.T) {
	store := New(t.TempDir(), nil, nil)
	err := store.MergeArgs([]Flag{
		{Name: "debug", Value: true, HasDefault: true, Changed: true},
		{Name: "prepared", Value: "cli", HasDefault: false, Changed: true},
		{Name: "optional", Value: "skip", HasDefault: false, Changed: false},
		{Name: "mode", Value: "fast", HasDefault: true, Changed: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	values := store.Values()
	if values["prepared"] != "cli" || store.Source("prepared") != "argv" {
		t.Fatalf("prepared = %#v source=%q", values["prepared"], store.Source("prepared"))
	}
	if values["mode"] != "fast" {
		t.Fatalf("mode = %#v", values["mode"])
	}
	if _, exists := values["optional"]; exists {
		t.Fatalf("optional kept: %#v", values)
	}
	if _, exists := values["debug"]; exists {
		t.Fatalf("debug kept: %#v", values)
	}
	chain := store.Chain()
	if chain[len(chain)-1].ID != "argv" {
		t.Fatalf("chain = %#v", chain)
	}
}

func TestNullResetsArrayWithoutDefault(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  prepared:\n    - a\n    - b\n")
	store := New(workspace, nil, []Flag{{Name: "prepared", HasDefault: false}})
	if err := store.MergeYAML(path, "user"); err != nil {
		t.Fatal(err)
	}

	resetPath := filepath.Join(workspace, "reset.yaml")
	writeFile(t, resetPath, "pandocster:\n  prepared: null\n")
	if err := store.MergeYAML(resetPath, "local"); err != nil {
		t.Fatal(err)
	}
	if _, exists := store.Values()["prepared"]; exists {
		t.Fatalf("prepared kept: %#v", store.Values()["prepared"])
	}
}

func TestMergeArgsRequiresParameter(t *testing.T) {
	store := New(t.TempDir(), nil, nil)
	err := store.MergeArgs([]Flag{{Name: "input", Required: true}})
	if err == nil {
		t.Fatal("MergeArgs() expected missing required parameter")
	}
}

func TestYAMLDropsFlagWithDefault(t *testing.T) {
	workspace := t.TempDir()
	path := filepath.Join(workspace, "pandocster.yaml")
	writeFile(t, path, "pandocster:\n  mode: yaml\n")
	store := New(workspace, nil, []Flag{{Name: "mode", HasDefault: true}})
	if err := store.MergeYAML(path, "local"); err != nil {
		t.Fatal(err)
	}
	if _, exists := store.Values()["mode"]; exists {
		t.Fatalf("mode kept: %#v", store.Values())
	}
}

func TestWriteYAMLDefaultsAndEffective(t *testing.T) {
	isolateEnv(t)
	workspace := t.TempDir()
	store := New(workspace, nil, nil)
	if err := store.MergeYAML(writeNamedConfig(t, workspace, "local.yaml", "pandocster:\n  pandoc:\n    metadata:\n      title: Local\n"), "local"); err != nil {
		t.Fatal(err)
	}
	if err := store.MergeArgs([]Flag{
		{Name: "user", Value: true, HasDefault: true, Changed: true},
		{Name: "default", Value: true, HasDefault: true, Changed: true},
		{Name: "force", Value: true, HasDefault: true, Changed: true},
		{Name: "prepared", Value: "from-cli", HasDefault: false, Changed: true},
	}); err != nil {
		t.Fatal(err)
	}
	values := store.Values()
	if _, exists := values["user"]; exists {
		t.Fatalf("user flag merged: %#v", values)
	}
	if _, exists := values["default"]; exists {
		t.Fatalf("default flag merged: %#v", values)
	}
	if _, exists := values["force"]; exists {
		t.Fatalf("force flag merged: %#v", values)
	}

	defaultsPath := filepath.Join(workspace, "defaults.yaml")
	written, err := store.WriteYAML(defaultsPath, ValueSetDefaults, false)
	if err != nil {
		t.Fatal(err)
	}
	if written != defaultsPath {
		t.Fatalf("defaults path = %q", written)
	}
	defaultsText := readFile(t, written)
	if !containsAll(defaultsText, "pandocster:", "bin: pandoc", "lang: ru", "variables:", "numerators:", "block-code-processors:", "filters: []") {
		t.Fatalf("defaults yaml = %q", defaultsText)
	}
	if containsAll(defaultsText, "title: Local") {
		t.Fatalf("defaults yaml kept effective title: %q", defaultsText)
	}

	effectivePath := filepath.Join(workspace, "effective.yaml")
	written, err = store.WriteYAML("effective.yaml", ValueSetEffective, false)
	if err != nil {
		t.Fatal(err)
	}
	if written != effectivePath {
		t.Fatalf("effective path = %q", written)
	}
	effectiveText := readFile(t, written)
	if !containsAll(effectiveText, "title: Local", "prepared: from-cli") {
		t.Fatalf("effective yaml = %q", effectiveText)
	}
	if containsAll(effectiveText, "user:") || containsAll(effectiveText, "force:") {
		t.Fatalf("effective yaml kept service flags: %q", effectiveText)
	}
}

func TestWriteYAMLCreatesDirectoriesAndHonorsForce(t *testing.T) {
	isolateEnv(t)
	workspace := t.TempDir()
	store := New(workspace, nil, nil)
	nested := filepath.Join(workspace, "nested", "dir", "pandocster.yaml")
	if _, err := store.WriteYAML(nested, ValueSetDefaults, false); err != nil {
		t.Fatal(err)
	}

	if _, err := store.WriteYAML(nested, ValueSetDefaults, false); err == nil {
		t.Fatal("WriteYAML() expected existing file error")
	}
	if err := os.WriteFile(nested, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.WriteYAML(nested, ValueSetDefaults, true); err != nil {
		t.Fatal(err)
	}
	text := readFile(t, nested)
	if text == "old\n" || !containsAll(text, "pandocster:") {
		t.Fatalf("replaced yaml = %q", text)
	}
}

func TestWriteYAMLExpandsUserPath(t *testing.T) {
	isolateEnv(t)
	workspace := t.TempDir()
	store := New(workspace, nil, nil)
	written, err := store.WriteYAML("~/.config/pandocster/pandocster.yaml", ValueSetDefaults, false)
	if err != nil {
		t.Fatal(err)
	}
	home := os.Getenv("HOME")
	want := filepath.Join(home, ".config", "pandocster", "pandocster.yaml")
	if written != want {
		t.Fatalf("written = %q, want %q", written, want)
	}
}

func writeNamedConfig(t *testing.T, dir string, name string, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	writeFile(t, path, content)
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}

func isolateEnv(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	temp := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	t.Setenv("TMPDIR", temp)
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
