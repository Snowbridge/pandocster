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
	rootKey          = "pandocster"
	sourceDefaults   = "defaults"
	sourceArgv       = "argv"
	pandocBinDefault = "pandoc"
)

const (
	configModeKey       = "config-mode"
	configModeInclusive = "inclusive"
	configModeExclusive = "exclusive"
)

var skeletonKeys = map[string]struct{}{
	configModeKey:           {},
	"variables":             {},
	"numerators":            {},
	"pandoc":                {},
	"block-code-processors": {},
}

var pandocKeys = map[string]struct{}{
	"bin":      {},
	"filters":  {},
	"metadata": {},
	"options":  {},
}

var serviceFlags = map[string]struct{}{
	"help":          {},
	"version":       {},
	"debug":         {},
	"verbose":       {},
	"workspace":     {},
	"ignore-config": {},
	"user":          {},
	"default":       {},
	"force":         {},
}

const (
	// ValueSetEffective writes the current merged parameter values.
	ValueSetEffective = "effective"
	// ValueSetDefaults writes the built-in default parameter values.
	ValueSetDefaults = "defaults"
)

// Flag describes one parsed CLI flag for ConfigStore.
type Flag struct {
	Name       string
	Value      any
	HasDefault bool
	Changed    bool
	Required   bool
}

// ChainItem is one source in merge order.
type ChainItem struct {
	ID        string
	Path      string
	Exclusive bool
}

type valueNode struct {
	value    any
	source   string
	children map[string]*valueNode
}

// Store holds effective run parameters and the source of each value.
type Store struct {
	baseDir string
	log     *logger.Logger
	flags   map[string]Flag
	root    *valueNode
	chain   []ChainItem
}

type documentHolder struct {
	document map[string]any
	siblings map[string]any
}

type yamlDecoder struct{}

type decoderRegistry struct {
	decoder yamlDecoder
}

// New creates an empty store.
func New(baseDir string, log *logger.Logger, flags []Flag) *Store {
	store := &Store{
		baseDir: baseDir,
		log:     log,
		flags:   map[string]Flag{},
		root:    &valueNode{children: map[string]*valueNode{}},
	}
	for _, flag := range flags {
		store.flags[flag.Name] = flag
	}
	return store
}

// ApplyDefaults writes built-in defaults into the store.
func (s *Store) ApplyDefaults() {
	s.mergeSource(s.root, builtInDefaults(), sourceDefaults, "")
	s.chain = append(s.chain, ChainItem{ID: sourceDefaults})
}

// ValidateRequired checks required effective fields.
func (s *Store) ValidateRequired() error {
	if s.lookup("pandoc.bin") == nil {
		return fmt.Errorf("missing required parameter pandoc.bin")
	}
	return nil
}

// MergeYAML reads one YAML file and merges it into the store.
func (s *Store) MergeYAML(path string, sourceID string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	registry := &decoderRegistry{}
	runtime := viper.NewWithOptions(viper.WithDecoderRegistry(registry))
	runtime.SetConfigType("yaml")
	if err := runtime.ReadConfig(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	holder, ok := runtime.Get(rootKey).(documentHolder)
	if !ok {
		return fmt.Errorf("missing root key %s", rootKey)
	}
	for key := range holder.siblings {
		s.warnUnknown(key)
	}
	filtered := s.filterDocument(holder.document)
	exclusive, err := s.configModeExclusive(filtered)
	if err != nil {
		return err
	}
	if exclusive {
		s.root = &valueNode{children: map[string]*valueNode{}}
		s.chain = nil
		s.mergeSource(s.root, filtered, sourceID, "")
		s.expandSourcePaths(filtered, "")
		s.chain = append(s.chain, ChainItem{ID: sourceID, Path: path, Exclusive: true})
		return nil
	}
	s.mergeSource(s.root, filtered, sourceID, "")
	s.expandSourcePaths(filtered, "")
	s.chain = append(s.chain, ChainItem{ID: sourceID, Path: path})
	return nil
}

func (s *Store) configModeExclusive(document map[string]any) (bool, error) {
	value, exists := document[configModeKey]
	if !exists || value == nil {
		return false, nil
	}
	mode, ok := value.(string)
	if !ok {
		return false, fmt.Errorf("invalid config-mode")
	}
	switch mode {
	case configModeInclusive:
		return false, nil
	case configModeExclusive:
		return true, nil
	default:
		return false, fmt.Errorf("invalid config-mode")
	}
}

// MergeArgs merges parsed CLI flags into the store.
func (s *Store) MergeArgs(flags []Flag) error {
	selected := map[string]any{}
	for _, flag := range flags {
		s.flags[flag.Name] = flag
		if _, service := serviceFlags[flag.Name]; service {
			continue
		}
		if flag.HasDefault || flag.Changed {
			selected[flag.Name] = flag.Value
		}
	}
	s.mergeSource(s.root, selected, sourceArgv, "")
	s.expandSourcePaths(selected, "")
	s.chain = append(s.chain, ChainItem{ID: sourceArgv})
	if err := s.requireParameters(flags); err != nil {
		return err
	}
	return nil
}

// Values returns effective parameter values.
func (s *Store) Values() map[string]any {
	return cloneMap(s.root.asMap())
}

// Source returns the source identifier of one dotted key.
func (s *Store) Source(path string) string {
	node := s.lookup(path)
	if node == nil {
		return ""
	}
	return node.source
}

// WriteConflictError reports that the target config file already exists.
type WriteConflictError struct {
	Path string
}

func (e *WriteConflictError) Error() string {
	return "config file already exists: " + e.Path
}

// Chain returns sources in merge order.
func (s *Store) Chain() []ChainItem {
	items := make([]ChainItem, len(s.chain))
	copy(items, s.chain)
	return items
}

// WriteYAML writes a YAML config file and returns the resolved path.
func (s *Store) WriteYAML(path string, valueSet string, replace bool) (string, error) {
	resolved, err := s.resolveWritePath(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	if !replace {
		_, statErr := os.Stat(resolved)
		if statErr == nil {
			return "", &WriteConflictError{Path: resolved}
		}
		if !os.IsNotExist(statErr) {
			return "", fmt.Errorf("stat config: %w", statErr)
		}
	}

	values, err := s.writeValues(valueSet)
	if err != nil {
		return "", err
	}
	data, err := yaml.Marshal(map[string]any{rootKey: values})
	if err != nil {
		return "", fmt.Errorf("write config: %w", err)
	}
	if err := os.WriteFile(resolved, data, 0o644); err != nil {
		return "", fmt.Errorf("write config: %w", err)
	}
	return resolved, nil
}

func (s *Store) resolveWritePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("empty config path")
	}
	return expandPath(path, s.baseDir), nil
}

func (s *Store) writeValues(valueSet string) (map[string]any, error) {
	var values map[string]any
	switch valueSet {
	case ValueSetDefaults:
		values = builtInDefaults()
	case ValueSetEffective:
		values = s.Values()
	default:
		return nil, fmt.Errorf("unknown value set %s", valueSet)
	}
	return stripWriteKeys(values, s.flags), nil
}

func stripWriteKeys(values map[string]any, flags map[string]Flag) map[string]any {
	filtered := cloneMap(values)
	for key := range filtered {
		if _, service := serviceFlags[key]; service {
			delete(filtered, key)
			continue
		}
		flag, exists := flags[key]
		if exists && flag.HasDefault {
			delete(filtered, key)
		}
	}
	return filtered
}

func builtInDefaults() map[string]any {
	return map[string]any{
		"variables":  map[string]any{},
		"numerators": map[string]any{},
		"pandoc": map[string]any{
			"bin":     pandocBinDefault,
			"filters": []any{},
			"metadata": map[string]any{
				"lang":      "ru",
				"toc-title": "Оглавление",
				"mainfont":  "Times New Roman",
				"sansfont":  "Arial",
				"monofont":  "Consolas",
			},
			"options": map[string]any{
				"toc":             true,
				"toc-depth":       3,
				"standalone":      true,
				"embed-resources": true,
				"pdf-engine":      "lualatex",
			},
		},
		"block-code-processors": map[string]any{},
	}
}

func (s *Store) filterDocument(document map[string]any) map[string]any {
	filtered := map[string]any{}
	for key, value := range document {
		if s.unknownRootKey(key) {
			s.warnUnknown(key)
			continue
		}
		if key == "pandoc" {
			filtered[key] = s.filterPandoc(value)
			continue
		}
		filtered[key] = value
	}
	return filtered
}

func (s *Store) filterPandoc(value any) any {
	mapping, ok := asStringMap(value)
	if !ok {
		return value
	}
	filtered := map[string]any{}
	for key, nested := range mapping {
		if _, known := pandocKeys[key]; !known {
			s.warnUnknown("pandoc." + key)
			continue
		}
		filtered[key] = nested
	}
	return filtered
}

func (s *Store) unknownRootKey(key string) bool {
	if _, known := skeletonKeys[key]; known {
		return false
	}
	if _, service := serviceFlags[key]; service {
		return true
	}
	flag, exists := s.flags[key]
	if exists && flag.HasDefault {
		return true
	}
	if exists && !flag.HasDefault {
		return false
	}
	return true
}

func (s *Store) warnUnknown(key string) {
	if s.log == nil {
		return
	}
	_ = s.log.Warn("configstore", "unknown key "+key, nil)
}

func (s *Store) mergeSource(current *valueNode, incoming map[string]any, sourceID string, prefix string) {
	if current.children == nil {
		current.children = map[string]*valueNode{}
		current.value = nil
		current.source = sourceID
	}
	for key, value := range incoming {
		path := joinPath(prefix, key)
		s.mergeKey(current, key, value, sourceID, path)
	}
}

func (s *Store) mergeKey(parent *valueNode, key string, incoming any, sourceID string, path string) {
	child := parent.children[key]
	if incoming == nil {
		delete(parent.children, key)
		return
	}
	if mapping, ok := asStringMap(incoming); ok {
		if child == nil || child.children == nil {
			child = &valueNode{children: map[string]*valueNode{}, source: sourceID}
			parent.children[key] = child
		}
		s.mergeSource(child, mapping, sourceID, path)
		return
	}
	if array, ok := incoming.([]any); ok {
		parent.children[key] = &valueNode{value: cloneValue(array), source: sourceID}
		return
	}
	parent.children[key] = &valueNode{value: incoming, source: sourceID}
}

func (s *Store) expandSourcePaths(incoming map[string]any, prefix string) {
	for key := range incoming {
		path := joinPath(prefix, key)
		node := s.lookup(path)
		if node == nil {
			continue
		}
		if mapping, ok := asStringMap(incoming[key]); ok {
			s.expandSourcePaths(mapping, path)
			continue
		}
		s.expandNode(path, node)
	}
}

func (s *Store) expandNode(path string, node *valueNode) {
	switch path {
	case "pandoc.bin":
		text, ok := node.value.(string)
		if !ok {
			return
		}
		node.value = expandBin(text, s.baseDir)
	case "pandoc.filters":
		items, ok := node.value.([]any)
		if !ok {
			return
		}
		expanded := make([]any, len(items))
		for i, item := range items {
			text, ok := item.(string)
			if !ok {
				expanded[i] = item
				continue
			}
			expanded[i] = expandFilter(text, s.baseDir)
		}
		node.value = expanded
	}
}

func (s *Store) requireParameters(flags []Flag) error {
	for _, flag := range flags {
		if !flag.Required {
			continue
		}
		if s.lookup(flag.Name) == nil {
			return fmt.Errorf("missing required parameter %s", flag.Name)
		}
	}
	return nil
}

func (s *Store) lookup(path string) *valueNode {
	if path == "" {
		return s.root
	}
	current := s.root
	for _, part := range strings.Split(path, ".") {
		if current == nil || current.children == nil {
			return nil
		}
		current = current.children[part]
	}
	return current
}

func (n *valueNode) asMap() map[string]any {
	if n == nil {
		return map[string]any{}
	}
	if n.children == nil {
		return map[string]any{}
	}
	result := map[string]any{}
	for key, child := range n.children {
		if child.children != nil {
			result[key] = child.asMap()
			continue
		}
		result[key] = cloneValue(child.value)
	}
	return result
}

func (r *decoderRegistry) Decoder(format string) (viper.Decoder, error) {
	if strings.ToLower(format) != "yaml" {
		return nil, fmt.Errorf("unsupported format %s", format)
	}
	return r.decoder, nil
}

func (yamlDecoder) Decode(data []byte, dest map[string]any) error {
	document, siblings, err := parseDocument(data)
	if err != nil {
		return err
	}
	dest[rootKey] = documentHolder{document: document, siblings: siblings}
	return nil
}

func parseDocument(data []byte) (map[string]any, map[string]any, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, nil, fmt.Errorf("yaml syntax: %w", err)
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return nil, nil, fmt.Errorf("missing root key %s", rootKey)
	}
	doc := root.Content[0]
	if err := checkDuplicateKeys(doc); err != nil {
		return nil, nil, err
	}
	if doc.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("missing root key %s", rootKey)
	}

	var decoded map[string]any
	if err := doc.Decode(&decoded); err != nil {
		return nil, nil, fmt.Errorf("yaml syntax: %w", err)
	}
	if decoded == nil {
		return nil, nil, fmt.Errorf("missing root key %s", rootKey)
	}
	raw, exists := decoded[rootKey]
	if !exists {
		return nil, nil, fmt.Errorf("missing root key %s", rootKey)
	}
	siblings := map[string]any{}
	for key, value := range decoded {
		if key != rootKey {
			siblings[key] = value
		}
	}
	if raw == nil {
		return map[string]any{}, siblings, nil
	}
	document, ok := asStringMap(raw)
	if !ok {
		return nil, nil, fmt.Errorf("missing root key %s", rootKey)
	}
	return document, siblings, nil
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

func asStringMap(value any) (map[string]any, bool) {
	switch typed := value.(type) {
	case map[string]any:
		return typed, true
	case map[any]any:
		converted := map[string]any{}
		for key, nested := range typed {
			converted[fmt.Sprint(key)] = nested
		}
		return converted, true
	default:
		return nil, false
	}
}

func cloneMap(values map[string]any) map[string]any {
	cloned := map[string]any{}
	for key, value := range values {
		cloned[key] = cloneValue(value)
	}
	return cloned
}

func cloneValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneMap(typed)
	case []any:
		items := make([]any, len(typed))
		for i, item := range typed {
			items[i] = cloneValue(item)
		}
		return items
	default:
		return typed
	}
}

func joinPath(prefix string, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

func expandBin(value string, baseDir string) string {
	if value == "" {
		return value
	}
	if !looksLikePath(value) && !strings.HasPrefix(value, "~") {
		return value
	}
	return expandPath(value, baseDir)
}

func expandFilter(value string, baseDir string) string {
	if value == "" {
		return value
	}
	return expandPath(value, baseDir)
}

func expandPath(value string, baseDir string) string {
	expanded := value
	if strings.HasPrefix(expanded, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			if expanded == "~" {
				expanded = home
			} else if strings.HasPrefix(expanded, "~/") || strings.HasPrefix(expanded, `~\`) {
				expanded = filepath.Join(home, expanded[2:])
			}
		}
	}
	if filepath.IsAbs(expanded) {
		return filepath.Clean(expanded)
	}
	return filepath.Join(baseDir, expanded)
}

func looksLikePath(value string) bool {
	return strings.ContainsAny(value, `/\`) || strings.HasPrefix(value, ".")
}
