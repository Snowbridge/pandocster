package bootstrap

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Snowbridge/pandocster/internal/cli/config"
	"github.com/Snowbridge/pandocster/internal/platform/configstore"
	"github.com/Snowbridge/pandocster/internal/platform/logger"
	"github.com/Snowbridge/pandocster/internal/version"
	"github.com/spf13/cobra"
)

type options struct {
	debug        bool
	verbose      bool
	workspace    string
	workspaceSet bool
}

// Run parses argv and executes the selected command.
func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	startedAt := time.Now()
	opts := &options{}
	commandCode := 0

	root := &cobra.Command{
		Use:           "pandocster",
		Short:         "Build one document from a Markdown tree",
		Version:       version.String(),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolVarP(&opts.debug, "debug", "D", false, "Enable DEBUG log records")
	root.PersistentFlags().BoolVarP(&opts.verbose, "verbose", "V", false, "Duplicate the journal to stderr")
	root.PersistentFlags().StringVarP(&opts.workspace, "workspace", "w", "", "Set the working directory")

	root.AddCommand(&cobra.Command{
		Use:   "config",
		Short: "Print the effective config name",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.workspaceSet = cmd.Flags().Changed("workspace")
			code := runPrepared(args, opts, startedAt, stdout, stderr, func(store *configstore.Store) int {
				return config.Run(store, stdout)
			})
			commandCode = code
			if code != 0 {
				return fmt.Errorf("command failed")
			}
			return nil
		},
	})

	if err := root.Execute(); err != nil {
		if commandCode != 0 {
			return commandCode
		}
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	return commandCode
}

func runPrepared(
	args []string,
	opts *options,
	startedAt time.Time,
	stdout io.Writer,
	stderr io.Writer,
	run func(store *configstore.Store) int,
) int {
	log, err := logger.Open(opts.debug, opts.verbose, startedAt)
	if err != nil {
		fmt.Fprintln(stderr, "failed to create log file")
		return 1
	}
	defer log.Close()

	store, err := configstore.Load(configstore.CLIParams{
		Workspace:    opts.workspace,
		WorkspaceSet: opts.workspaceSet,
	}, log)
	if err != nil {
		fmt.Fprintln(stderr, "failed to read parameters")
		return 1
	}

	info, err := os.Stat(store.Workspace())
	if err != nil || !info.IsDir() {
		fmt.Fprintln(stderr, "workspace is not a directory")
		return 1
	}

	commandLine := strings.TrimSpace("pandocster " + strings.Join(args, " "))
	_ = log.Info("bootstrap", "command line: "+commandLine, nil)
	_ = log.Info("bootstrap", "working directory: "+store.Workspace(), nil)
	_ = log.Info("bootstrap", "effective config: "+store.ConfigName(), nil)

	return run(store)
}
