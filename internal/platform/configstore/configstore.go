package configstore

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Snowbridge/pandocster/internal/platform/logger"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

const (
	localConfigName   = "pandocster.yaml"
	defaultConfigName = "built-in defaults"
	rootKey           = "pandocster"
)

var knownRootKeys = map[string]struct{}{
	"variables":             {},
	"numerators":            {},
	"pandoc":                {},
	"block-code-processors": {},
}

var knownPandocKeys = map[string]struct{}{
	"bin":      {},
	"filters":  {},
	"metadata": {},
	"options":  {},
}

// CLIParams holds already parsed flags that ConfigStore may merge.
type CLIParams struct {
	Workspace    string
	WorkspaceSet bool
	Values       map[string]any
}

// Store holds effective run parameters.
type Store struct {
	workspace  string
	configName string
	values     map[string]any
}

// Load reads config, applies defaults and merges CLI values.
func Load(cli CLIParams, log *logger.Logger) (*Store, error) {
	workspace, err := effectiveWorkspace(cli)
	if err != nil {
		return nil, err
	}

	configPath, found, err := selectConfig(workspace)
	if err != nil {
		return nil, err
	}

	runtime := viper.New()
	applyDefaults(runtime)

	configName := defaultConfigName
	if found {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}
		if err := validateDocument(data, log); err != nil {
			return nil, err
		}
		runtime.SetConfigType("yaml")
		if err := runtime.ReadConfig(bytes.NewReader(data)); err != nil {
			return nil, fmt.Errorf("parse config: %w", err)
		}
		configName = configPath
	}

	mergeCLI(runtime, cli.Values)
	values := expandValues(runtime.GetStringMap(rootKey), workspace)

	return &Store{
		workspace:  workspace,
		configName: configName,
		values:     values,
	}, nil
}

// Workspace returns the effective working directory.
func (s *Store) Workspace() string {
	return s.workspace
}

// ConfigName returns the effective config name.
func (s *Store) ConfigName() string {
	return s.configName
}

// Values returns effective parameter values.
func (s *Store) Values() map[string]any {
	return s.values
}

func effectiveWorkspace(cli CLIParams) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if !cli.WorkspaceSet || cli.Workspace == "" {
		return cwd, nil
	}
	workspace := cli.Workspace
	if !filepath.IsAbs(workspace) {
		workspace = filepath.Join(cwd, workspace)
	}
	return filepath.Clean(workspace), nil
}

func selectConfig(workspace string) (string, bool, error) {
	localPath := filepath.Join(workspace, localConfigName)
	if fileExists(localPath) {
		return localPath, true, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	userPath := filepath.Join(home, ".config", "pandocster", localConfigName)
	if fileExists(userPath) {
		return userPath, true, nil
	}
	return "", false, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func applyDefaults(runtime *viper.Viper) {
	runtime.SetDefault("pandocster.pandoc.bin", "pandoc")
	runtime.SetDefault("pandocster.variables", map[string]any{})
	runtime.SetDefault("pandocster.numerators", map[string]any{})
	runtime.SetDefault("pandocster.pandoc.filters", []any{})
	runtime.SetDefault("pandocster.pandoc.metadata", map[string]any{})
	runtime.SetDefault("pandocster.pandoc.options", map[string]any{})
	runtime.SetDefault("pandocster.block-code-processors", map[string]any{})
}

func validateDocument(data []byte, log *logger.Logger) error {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("yaml syntax: %w", err)
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return fmt.Errorf("missing root key %s", rootKey)
	}
	doc := root.Content[0]
	if err := checkDuplicateKeys(doc); err != nil {
		return err
	}
	if doc.Kind != yaml.MappingNode {
		return fmt.Errorf("missing root key %s", rootKey)
	}

	foundRoot := false
	for i := 0; i < len(doc.Content); i += 2 {
		key := doc.Content[i].Value
		value := doc.Content[i+1]
		if key != rootKey {
			warnUnknown(log, key)
			continue
		}
		foundRoot = true
		if err := warnUnknownTree(value, log); err != nil {
			return err
		}
	}
	if !foundRoot {
		return fmt.Errorf("missing root key %s", rootKey)
	}
	return nil
}

func checkDuplicateKeys(node *yaml.Node) error {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.MappingNode {
		seen := map[string]struct{}{}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i].Value
			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate key %s", key)
			}
			seen[key] = struct{}{}
			if err := checkDuplicateKeys(node.Content[i+1]); err != nil {
				return err
			}
		}
		return nil
	}
	for _, child := range node.Content {
		if err := checkDuplicateKeys(child); err != nil {
			return err
		}
	}
	return nil
}

func warnUnknownTree(node *yaml.Node, log *logger.Logger) error {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		value := node.Content[i+1]
		if _, ok := knownRootKeys[key]; !ok {
			warnUnknown(log, key)
			continue
		}
		if key == "pandoc" {
			warnUnknownPandoc(value, log)
		}
	}
	return nil
}

func warnUnknownPandoc(node *yaml.Node, log *logger.Logger) {
	if node.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if _, ok := knownPandocKeys[key]; !ok {
			warnUnknown(log, "pandoc."+key)
		}
	}
}

func warnUnknown(log *logger.Logger, key string) {
	if log == nil {
		return
	}
	_ = log.Warn("configstore", "unknown key "+key, nil)
}

func mergeCLI(runtime *viper.Viper, values map[string]any) {
	for key, value := range values {
		runtime.Set("pandocster."+key, value)
	}
}

func expandValues(values map[string]any, workspace string) map[string]any {
	expanded := map[string]any{}
	for key, value := range values {
		expanded[key] = expandValue(value, workspace)
	}
	return expanded
}

func expandValue(value any, workspace string) any {
	switch typed := value.(type) {
	case string:
		return expandPath(typed, workspace)
	case map[string]any:
		return expandValues(typed, workspace)
	case []any:
		items := make([]any, len(typed))
		for i, item := range typed {
			items[i] = expandValue(item, workspace)
		}
		return items
	default:
		return value
	}
}

func expandPath(value string, workspace string) string {
	if value == "" {
		return value
	}
	if strings.HasPrefix(value, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			if value == "~" {
				return home
			}
			if strings.HasPrefix(value, "~/") || strings.HasPrefix(value, `~\`) {
				return filepath.Join(home, value[2:])
			}
		}
	}
	if filepath.IsAbs(value) || !looksLikePath(value) {
		return value
	}
	return filepath.Join(workspace, value)
}

func looksLikePath(value string) bool {
	return strings.ContainsAny(value, `/\`) || strings.HasPrefix(value, ".")
}
