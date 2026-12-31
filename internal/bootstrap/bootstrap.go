package bootstrap

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Snowbridge/pandocster/internal/cli/config"
	"github.com/Snowbridge/pandocster/internal/platform/configstore"
	"github.com/Snowbridge/pandocster/internal/platform/logger"
	"github.com/Snowbridge/pandocster/internal/version"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	userConfigID    = "user"
	localConfigID   = "local"
	localConfigName = "pandocster.yaml"
)

type options struct {
	debug        bool
	verbose      bool
	version      bool
	workspace    string
	workspaceSet bool
	ignoreConfig string
}

type repeatingValue struct {
	inner pflag.Value
	name  string
	set   bool
}

func (v *repeatingValue) String() string {
	return v.inner.String()
}

func (v *repeatingValue) Set(value string) error {
	if v.set && v.inner.String() != value && v.inner.String() != normalizeFlagValue(v.inner, value) {
		return fmt.Errorf("flag --%s repeated with conflicting value", v.name)
	}
	if err := v.inner.Set(value); err != nil {
		return err
	}
	v.set = true
	return nil
}

func (v *repeatingValue) Type() string {
	return v.inner.Type()
}

// Run parses argv and executes the selected command.
func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	startedAt := time.Now()
	opts := &options{}
	commandCode := 0

	root := &cobra.Command{
		Use:           "pandocster",
		Short:         "Build one document from a Markdown tree",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.version {
				fmt.Fprintln(stdout, version.String())
				return nil
			}
			return cmd.Help()
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolVarP(&opts.debug, "debug", "D", false, "Enable DEBUG log records")
	root.PersistentFlags().BoolVarP(&opts.verbose, "verbose", "V", false, "Duplicate the journal to stderr")
	root.PersistentFlags().BoolVarP(&opts.version, "version", "v", false, "Print the utility version")
	root.PersistentFlags().StringVarP(&opts.workspace, "workspace", "w", "", "Set the working directory")
	root.PersistentFlags().StringVar(&opts.ignoreConfig, "ignore-config", "", "Exclude a YAML config from the run")
	wrapRepeatingFlags(root.PersistentFlags())

	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Print the source chain and effective parameter values",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.version {
				fmt.Fprintln(stdout, version.String())
				return nil
			}
			opts.workspaceSet = cmd.Flags().Changed("workspace")
			code := runPrepared(cmd, args, opts, startedAt, stderr, func(store *configstore.Store, workspace string) int {
				return config.Run(store, workspace, stdout)
			})
			commandCode = code
			if code != 0 {
				return fmt.Errorf("command failed")
			}
			return nil
		},
	}

	createFlags := config.CreateFlags{}
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Write a local or user config file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.version {
				fmt.Fprintln(stdout, version.String())
				return nil
			}
			opts.workspaceSet = cmd.Flags().Changed("workspace")
			code := runPrepared(cmd, args, opts, startedAt, stderr, func(store *configstore.Store, workspace string) int {
				return config.RunCreate(store, workspace, createFlags, stdout, stderr)
			})
			commandCode = code
			if code != 0 {
				return fmt.Errorf("command failed")
			}
			return nil
		},
	}
	createCmd.Flags().BoolVar(&createFlags.User, "user", false, "Write the user config file")
	createCmd.Flags().BoolVar(&createFlags.Defaults, "default", false, "Write built-in default values")
	createCmd.Flags().BoolVar(&createFlags.Force, "force", false, "Replace an existing config file")
	wrapRepeatingFlags(createCmd.Flags())
	configCmd.AddCommand(createCmd)
	root.AddCommand(configCmd)

	if err := root.Execute(); err != nil {
		if commandCode != 0 {
			return commandCode
		}
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	return commandCode
}

func wrapRepeatingFlags(flags *pflag.FlagSet) {
	flags.VisitAll(func(flag *pflag.Flag) {
		flag.Value = &repeatingValue{inner: flag.Value, name: flag.Name}
	})
}

func normalizeFlagValue(inner pflag.Value, value string) string {
	if inner.Type() == "bool" && value == "" {
		return "true"
	}
	return value
}

func runPrepared(
	cmd *cobra.Command,
	args []string,
	opts *options,
	startedAt time.Time,
	stderr io.Writer,
	run func(store *configstore.Store, workspace string) int,
) int {
	if err := validateIgnoreConfig(cmd, opts.ignoreConfig); err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}

	log, err := logger.Open(opts.debug, opts.verbose, startedAt)
	if err != nil {
		fmt.Fprintln(stderr, "failed to create log file")
		return 1
	}
	defer log.Close()

	workspace, err := effectiveWorkspace(opts)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	info, err := os.Stat(workspace)
	if err != nil || !info.IsDir() {
		fmt.Fprintln(stderr, "workspace is not a directory")
		return 1
	}

	flags := collectFlags(cmd)
	store := configstore.New(workspace, log, flags)

	mergedYAML, err := mergeConfigs(store, workspace, opts.ignoreConfig)
	if err != nil {
		fmt.Fprintf(stderr, "failed to read parameters: %v\n", err)
		return 1
	}
	if !mergedYAML {
		store.ApplyDefaults()
	}
	if err := store.MergeArgs(flags); err != nil {
		fmt.Fprintf(stderr, "failed to read parameters: %v\n", err)
		return 1
	}
	if cmd.Name() != "create" || !cmd.Flags().Changed("default") {
		if err := store.ValidateRequired(); err != nil {
			fmt.Fprintf(stderr, "failed to read parameters: %v\n", err)
			return 1
		}
	}

	commandLine := strings.TrimSpace("pandocster " + strings.Join(args, " "))
	if err := log.Info("bootstrap", "command line: "+commandLine, nil); err != nil {
		fmt.Fprintln(stderr, "failed to write log file")
		return 1
	}
	if err := log.Info("bootstrap", "working directory: "+workspace, nil); err != nil {
		fmt.Fprintln(stderr, "failed to write log file")
		return 1
	}
	if err := log.Info("bootstrap", "source chain: "+formatChain(store.Chain()), nil); err != nil {
		fmt.Fprintln(stderr, "failed to write log file")
		return 1
	}

	return run(store, workspace)
}

func validateIgnoreConfig(cmd *cobra.Command, value string) error {
	if !cmd.Flags().Changed("ignore-config") {
		return nil
	}
	switch value {
	case "user", "local", "both":
		return nil
	default:
		return fmt.Errorf("invalid value %q for --ignore-config", value)
	}
}

func effectiveWorkspace(opts *options) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if !opts.workspaceSet || opts.workspace == "" {
		return cwd, nil
	}
	workspace := opts.workspace
	if !filepath.IsAbs(workspace) {
		workspace = filepath.Join(cwd, workspace)
	}
	return filepath.Clean(workspace), nil
}

func mergeConfigs(store *configstore.Store, workspace string, ignoreConfig string) (bool, error) {
	merged := false
	if ignoreConfig != "user" && ignoreConfig != "both" {
		path, found, err := userConfigPath()
		if err != nil {
			return false, err
		}
		if found {
			if err := store.MergeYAML(path, userConfigID); err != nil {
				return false, err
			}
			merged = true
		}
	}
	if ignoreConfig != "local" && ignoreConfig != "both" {
		path := filepath.Join(workspace, localConfigName)
		found, err := configFound(path)
		if err != nil {
			return false, err
		}
		if found {
			if err := store.MergeYAML(path, localConfigID); err != nil {
				return false, err
			}
			merged = true
		}
	}
	return merged, nil
}

func userConfigPath() (string, bool, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	path := filepath.Join(home, ".config", "pandocster", localConfigName)
	found, err := configFound(path)
	return path, found, err
}

func configFound(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return true, nil
}

func collectFlags(cmd *cobra.Command) []configstore.Flag {
	var flags []configstore.Flag
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		flags = append(flags, configstore.Flag{
			Name:       flag.Name,
			Value:      flagValue(flag),
			HasDefault: flagHasDefault(flag),
			Changed:    flag.Changed,
			Required:   isRequired(cmd, flag.Name),
		})
	})
	return flags
}

func flagValue(flag *pflag.Flag) any {
	switch flag.Value.Type() {
	case "bool":
		return flag.Value.String() == "true"
	default:
		return flag.Value.String()
	}
}

func flagHasDefault(flag *pflag.Flag) bool {
	if flag.Value.Type() == "bool" {
		return true
	}
	return flag.DefValue != ""
}

func isRequired(cmd *cobra.Command, name string) bool {
	annotation := cmd.Flags().Lookup(name)
	if annotation == nil {
		return false
	}
	_, required := annotation.Annotations[cobra.BashCompOneRequiredFlag]
	return required
}

func formatChain(chain []configstore.ChainItem) string {
	parts := make([]string, 0, len(chain))
	for _, item := range chain {
		if item.Path == "" {
			parts = append(parts, item.ID)
			continue
		}
		parts = append(parts, item.ID+"  "+item.Path)
	}
	return strings.Join(parts, "; ")
}
