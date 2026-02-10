package cli

import (
	"fmt"
	"os"

	"anki-cli/internal/output"

	"github.com/spf13/cobra"
)

func newPingCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "ping",
		Short: "Check AnkiConnect availability",
		RunE: func(cmd *cobra.Command, _ []string) error {
			version, err := state.Client.Version(cmd.Context())
			if err != nil {
				return err
			}
			if state.Config.Output == "json" {
				return output.WriteJSON(os.Stdout, output.Envelope{
					OK:   true,
					Data: map[string]any{"version": version},
				})
			}
			_, err = fmt.Fprintf(os.Stdout, "AnkiConnect reachable (version: %d)\n", version)
			return err
		},
	}
}

func newVersionCmd(state *RootState) *cobra.Command {
	var cliOnly bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show CLI and AnkiConnect versions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			result := map[string]any{"cli": "dev"}
			if !cliOnly {
				version, err := state.Client.Version(cmd.Context())
				if err != nil {
					return err
				}
				result["ankiconnect"] = version
			}
			if state.Config.Output == "json" {
				return output.WriteJSON(os.Stdout, output.Envelope{OK: true, Data: result})
			}
			if cliOnly {
				_, err := fmt.Fprintf(os.Stdout, "anki-cli: %s\n", result["cli"])
				return err
			}
			_, err := fmt.Fprintf(
				os.Stdout,
				"anki-cli: %s\nankiconnect: %v\n",
				result["cli"],
				result["ankiconnect"],
			)
			return err
		},
	}
	cmd.Flags().BoolVar(&cliOnly, "cli-only", false, "Show only CLI version")
	return cmd
}
