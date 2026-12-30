package config

import (
	"bytes"
	"os"
	"testing"

	"github.com/Snowbridge/pandocster/internal/platform/configstore"
)

func TestRunPrintsConfigName(t *testing.T) {
	workspace := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workspace); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(original) })

	store, err := configstore.Load(configstore.CLIParams{}, nil)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if code := Run(store, &stdout); code != 0 {
		t.Fatalf("Run() = %d", code)
	}
	if stdout.String() != "built-in defaults\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
