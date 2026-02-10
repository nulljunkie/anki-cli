package cli

import (
	"fmt"
	"os"
	"sort"

	errs "anki-cli/internal/errors"

	"github.com/spf13/cobra"
)

func newDeckCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{Use: "deck", Short: "Manage Anki decks"}
	cmd.AddCommand(
		newDeckListCmd(state),
		newDeckCreateCmd(state),
		newDeckRenameCmd(state),
		newDeckDeleteCmd(state),
		newDeckStatsCmd(state),
	)
	return cmd
}

func newDeckListCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all decks",
		RunE: func(cmd *cobra.Command, _ []string) error {
			var decks []string
			if err := state.Client.Invoke(cmd.Context(), "deckNames", nil, &decks); err != nil {
				return err
			}
			sort.Strings(decks)
			if err := writeSuccess(state, map[string]any{"decks": decks}, "Found %d deck(s)", len(decks)); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				for _, deck := range decks {
					if _, err := fmt.Fprintf(os.Stdout, "- %s\n", deck); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

func newDeckCreateCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "create <name>",
		Short: "Create a deck",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deck := args[0]
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "createDeck", "deck": deck}, "Dry run: create deck %q", deck)
			}
			if err := state.Client.Invoke(cmd.Context(), "createDeck", map[string]any{"deck": deck}, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"deck": deck}, "Created deck %q", deck)
		},
	}
}

func newDeckRenameCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "rename <from> <to>",
		Short: "Rename a deck",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			from := args[0]
			to := args[1]
			params := map[string]any{"deck": from, "newDeck": to}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "renameDeck", "params": params}, "Dry run: rename deck %q -> %q", from, to)
			}
			if err := state.Client.Invoke(cmd.Context(), "renameDeck", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"from": from, "to": to}, "Renamed deck %q -> %q", from, to)
		},
	}
}

func newDeckDeleteCmd(state *RootState) *cobra.Command {
	var cardsToo bool
	cmd := &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a deck",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := requireConfirmation(state, "Delete deck \""+name+"\"?"); err != nil {
				return err
			}
			params := map[string]any{"decks": []string{name}, "cardsToo": cardsToo}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "deleteDecks", "params": params}, "Dry run: delete deck %q", name)
			}
			if err := state.Client.Invoke(cmd.Context(), "deleteDecks", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"deck": name, "cards_too": cardsToo}, "Deleted deck %q", name)
		},
	}
	cmd.Flags().BoolVar(&cardsToo, "cards-too", false, "Delete cards in the deck")
	return cmd
}

func newDeckStatsCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "stats <name>",
		Short: "Show deck stats",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deck := args[0]
			var stats map[string]any
			if err := state.Client.Invoke(cmd.Context(), "getDeckStats", map[string]any{"decks": []string{deck}}, &stats); err != nil {
				return err
			}
			entry, ok := stats[deck]
			if !ok {
				return errs.New(errs.KindNotFound, "deck stats not found")
			}
			if err := writeSuccess(state, map[string]any{"deck": deck, "stats": entry}, "Deck %q stats loaded", deck); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				_, err := fmt.Fprintf(os.Stdout, "%v\n", entry)
				return err
			}
			return nil
		},
	}
}
