package cli

import (
	"fmt"
	"os"

	errs "anki-cli/internal/errors"

	"github.com/spf13/cobra"
)

func newCardCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{Use: "card", Short: "Manage Anki cards"}
	cmd.AddCommand(
		newCardListCmd(state),
		newCardGetCmd(state),
		newCardSuspendCmd(state),
		newCardUnsuspendCmd(state),
		newCardBuryCmd(state),
		newCardUnburyCmd(state),
		newCardAnswerCmd(state),
	)
	return cmd
}

func newCardListCmd(state *RootState) *cobra.Command {
	var query string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List card IDs by query",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if query == "" {
				return errs.New(errs.KindValidation, "--query is required")
			}
			var ids []int64
			if err := state.Client.Invoke(cmd.Context(), "findCards", map[string]any{"query": query}, &ids); err != nil {
				return err
			}
			if err := writeSuccess(state, map[string]any{"ids": ids}, "Found %d card(s)", len(ids)); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				for _, id := range ids {
					if _, err := fmt.Fprintf(os.Stdout, "%d\n", id); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&query, "query", "", "Anki browser search query")
	return cmd
}

func newCardGetCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get card details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseIDArgs([]string{args[0]})
			if err != nil {
				return err
			}
			var cards []map[string]any
			if err := state.Client.Invoke(cmd.Context(), "cardsInfo", map[string]any{"cards": ids}, &cards); err != nil {
				return err
			}
			if len(cards) == 0 {
				return errs.New(errs.KindNotFound, "card not found")
			}
			if err := writeSuccess(state, map[string]any{"card": cards[0]}, "Loaded card %d", ids[0]); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				_, err := fmt.Fprintf(os.Stdout, "%v\n", cards[0])
				return err
			}
			return nil
		},
	}
}

func newCardSuspendCmd(state *RootState) *cobra.Command {
	return newCardIDsActionCmd(state, "suspend", "Suspend cards", "suspend")
}

func newCardUnsuspendCmd(state *RootState) *cobra.Command {
	return newCardIDsActionCmd(state, "unsuspend", "Unsuspend cards", "unsuspend")
}

func newCardBuryCmd(state *RootState) *cobra.Command {
	return newCardIDsActionCmd(state, "bury", "Bury cards", "bury")
}

func newCardUnburyCmd(state *RootState) *cobra.Command {
	return newCardIDsActionCmd(state, "unbury", "Unbury cards", "unbury")
}

func newCardIDsActionCmd(state *RootState, use, short, action string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <id...>",
		Short: short,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseIDArgs(args)
			if err != nil {
				return err
			}
			params := map[string]any{"cards": ids}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": action, "params": params}, "Dry run: %s %d card(s)", action, len(ids))
			}
			if err := state.Client.Invoke(cmd.Context(), action, params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"cards": ids}, "%s %d card(s)", title(action), len(ids))
		},
	}
}

func newCardAnswerCmd(state *RootState) *cobra.Command {
	var ease int
	var timeMS int
	cmd := &cobra.Command{
		Use:   "answer <id>",
		Short: "Answer one card with an ease value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if ease < 1 || ease > 4 {
				return errs.New(errs.KindValidation, "--ease must be one of 1,2,3,4")
			}
			ids, err := parseIDArgs([]string{args[0]})
			if err != nil {
				return err
			}
			answer := map[string]any{"cardId": ids[0], "ease": ease}
			if timeMS > 0 {
				answer["time"] = timeMS
			}
			params := map[string]any{"answers": []map[string]any{answer}}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "answerCards", "params": params}, "Dry run: answer card %d", ids[0])
			}
			if err := state.Client.Invoke(cmd.Context(), "answerCards", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"card": ids[0], "ease": ease}, "Answered card %d with ease %d", ids[0], ease)
		},
	}
	cmd.Flags().IntVar(&ease, "ease", 0, "Answer ease (1-4)")
	cmd.Flags().IntVar(&timeMS, "time-ms", 0, "Time taken in milliseconds")
	return cmd
}

func title(value string) string {
	if value == "" {
		return value
	}
	first := value[:1]
	if first >= "a" && first <= "z" {
		first = string(first[0] - ('a' - 'A'))
	}
	return first + value[1:]
}
