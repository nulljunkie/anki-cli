package cli

import (
	"fmt"
	"os"

	"anki-cli/internal/output"

	"github.com/spf13/cobra"
)

func newConfigCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect CLI configuration",
	}
	cmd.AddCommand(newConfigShowCmd(state))
	return cmd
}

func newConfigShowCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show effective configuration",
		RunE: func(_ *cobra.Command, _ []string) error {
			if state.Config.Output == "json" {
				return output.WriteJSON(os.Stdout, output.Envelope{OK: true, Data: state.Config})
			}
			if _, err := fmt.Fprintf(os.Stdout, "endpoint: %s\n", state.Config.Endpoint); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(os.Stdout, "version: %d\n", state.Config.Version); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(os.Stdout, "timeout: %s\n", state.Config.Timeout); err != nil {
				return err
			}
			_, err := fmt.Fprintf(os.Stdout, "output: %s\n", state.Config.Output)
			return err
		},
	}
}
