package config

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/Snowbridge/pandocster/internal/platform/configstore"
)

const (
	localConfigName = "pandocster.yaml"
	userConfigPath  = "~/.config/pandocster/pandocster.yaml"
)

// CreateFlags holds config create subcommand flags.
type CreateFlags struct {
	User     bool
	Defaults bool
	Force    bool
}

// RunCreate writes a local or user config file.
func RunCreate(store *configstore.Store, workspace string, flags CreateFlags, stdout io.Writer) int {
	path := filepath.Join(workspace, localConfigName)
	if flags.User {
		path = userConfigPath
	}

	valueSet := configstore.ValueSetEffective
	if flags.Defaults {
		valueSet = configstore.ValueSetDefaults
	}

	written, err := store.WriteYAML(path, valueSet, flags.Force)
	if err != nil {
		return 2
	}
	fmt.Fprintf(stdout, "created: %s\n", written)
	return 0
}
