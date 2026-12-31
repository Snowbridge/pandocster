package config

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/Snowbridge/pandocster/internal/platform/configstore"
)

// Run prints the source chain and effective parameter values.
func Run(store *configstore.Store, workspace string, stdout io.Writer) int {
	_ = workspace
	fmt.Fprintln(stdout, "chain:")
	for _, item := range store.Chain() {
		if item.Path == "" {
			fmt.Fprintln(stdout, item.ID)
			continue
		}
		if item.Exclusive {
			fmt.Fprintf(stdout, "%s  %s  exclusive\n", item.ID, item.Path)
			continue
		}
		fmt.Fprintf(stdout, "%s  %s\n", item.ID, item.Path)
	}

	fmt.Fprintln(stdout, "values:")
	for _, line := range valueLines(store, store.Values(), "") {
		fmt.Fprintln(stdout, line)
	}
	return 0
}

func valueLines(store *configstore.Store, values map[string]any, prefix string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var lines []string
	for _, key := range keys {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		value := values[key]
		if mapping, ok := value.(map[string]any); ok {
			if len(mapping) == 0 {
				lines = append(lines, formatLine(path, "{}", store.Source(path)))
				continue
			}
			lines = append(lines, valueLines(store, mapping, path)...)
			continue
		}
		lines = append(lines, formatLine(path, formatValue(value), store.Source(path)))
	}
	return lines
}

func formatLine(path string, value string, source string) string {
	return fmt.Sprintf("%s = %s  (%s)", path, value, source)
}

func formatValue(value any) string {
	switch typed := value.(type) {
	case []any:
		parts := make([]string, len(typed))
		for i, item := range typed {
			parts[i] = fmt.Sprint(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case nil:
		return ""
	default:
		return fmt.Sprint(typed)
	}
}
