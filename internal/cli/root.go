package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"anki-cli/internal/ankiconnect"
	"anki-cli/internal/config"
	errs "anki-cli/internal/errors"
	"anki-cli/internal/output"

	"github.com/spf13/cobra"
)

// Execute runs the CLI and returns a process exit code.
func Execute() int {
	cmd, state := newRootCmdWithState()
	err := cmd.Execute()
	if err == nil {
		return 0
	}
	renderError(state, err)
	return errs.ExitCode(err)
}

// RootState carries runtime resources shared by commands.
type RootState struct {
	Flags  GlobalFlags
	Config config.Config
	Client ankiconnect.Client
}

// GlobalFlags captures root-level options.
type GlobalFlags struct {
	JSON     bool
	Timeout  time.Duration
	Quiet    bool
	Verbose  bool
	NoColor  bool
	Yes      bool
	DryRun   bool
	Endpoint string
	Version  int
}

// NewRootCmd builds the command tree.
func NewRootCmd() *cobra.Command {
	cmd, _ := newRootCmdWithState()
	return cmd
}

func newRootCmdWithState() (*cobra.Command, *RootState) {
	state := &RootState{}
	cmd := &cobra.Command{
		Use:   "anki-cli",
		Short: "Command line interface for Anki via AnkiConnect",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return initializeState(cmd, state)
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	bindGlobalFlags(cmd, &state.Flags)
	cmd.AddCommand(
		newPingCmd(state),
		newVersionCmd(state),
		newConfigCmd(state),
		newDeckCmd(state),
		newNoteCmd(state),
		newModelCmd(state),
		newCardCmd(state),
		newTagCmd(state),
		newMediaCmd(state),
	)
	return cmd, state
}

func bindGlobalFlags(cmd *cobra.Command, flags *GlobalFlags) {
	cmd.PersistentFlags().BoolVar(&flags.JSON, "json", false, "Output machine-readable JSON")
	cmd.PersistentFlags().DurationVar(&flags.Timeout, "timeout", 0, "Request timeout (e.g. 10s)")
	cmd.PersistentFlags().BoolVar(&flags.Quiet, "quiet", false, "Suppress non-error text output")
	cmd.PersistentFlags().BoolVar(&flags.Verbose, "verbose", false, "Show verbose diagnostics")
	cmd.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "Disable color output")
	cmd.PersistentFlags().BoolVar(&flags.Yes, "yes", false, "Skip confirmation prompts")
	cmd.PersistentFlags().BoolVar(&flags.DryRun, "dry-run", false, "Print planned mutations only")
	cmd.PersistentFlags().StringVar(&flags.Endpoint, "endpoint", "", "AnkiConnect endpoint URL")
	cmd.PersistentFlags().IntVar(&flags.Version, "anki-version", 0, "AnkiConnect API version")
}

func initializeState(cmd *cobra.Command, state *RootState) error {
	overrides := config.Overrides{
		Endpoint: state.Flags.Endpoint,
		Version:  state.Flags.Version,
		Timeout:  state.Flags.Timeout,
	}
	if state.Flags.JSON {
		overrides.Output = "json"
	}
	loaded, err := config.Load(overrides)
	if err != nil {
		return errs.Wrap(errs.KindValidation, "failed to load config", err)
	}
	state.Config = loaded
	state.Client = ankiconnect.NewClient(ankiconnect.Config{
		Endpoint: loaded.Endpoint,
		Version:  loaded.Version,
		Timeout:  loaded.Timeout,
		Retries:  1,
	})
	cmd.SetContext(context.Background())
	return nil
}

func renderError(state *RootState, err error) {
	if state != nil && state.Config.Output == "json" {
		env := output.Envelope{
			OK: false,
			Error: &output.ErrBody{
				Code:    codeForError(err),
				Message: err.Error(),
			},
		}
		_ = output.WriteJSON(os.Stderr, env)
		return
	}
	_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}

func codeForError(err error) string {
	ae, ok := err.(*errs.AppError)
	if !ok {
		return string(errs.KindInternal)
	}
	return string(ae.Kind)
}
