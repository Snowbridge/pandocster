package config

import (
	"fmt"
	"io"

	"github.com/Snowbridge/pandocster/internal/platform/configstore"
)

// Run prints the effective config name.
func Run(store *configstore.Store, stdout io.Writer) int {
	fmt.Fprintln(stdout, store.ConfigName())
	return 0
}
