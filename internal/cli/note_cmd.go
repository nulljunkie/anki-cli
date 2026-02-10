package cli

import (
	"encoding/json"
	"fmt"
	"os"

	errs "anki-cli/internal/errors"

	"github.com/spf13/cobra"
)

func newNoteCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{Use: "note", Short: "Manage Anki notes"}
	cmd.AddCommand(
		newNoteAddCmd(state),
		newNoteAddBulkCmd(state),
		newNoteGetCmd(state),
		newNoteFindCmd(state),
		newNoteUpdateCmd(state),
		newNoteDeleteCmd(state),
		newNoteMoveCmd(state),
	)
	return cmd
}

func newNoteAddCmd(state *RootState) *cobra.Command {
	var deck, model string
	var fields, tags []string
	var allowDuplicate bool
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add one note",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if deck == "" || model == "" || len(fields) == 0 {
				return errs.New(errs.KindValidation, "--deck, --model, and at least one --field are required")
			}
			fieldMap, err := parseFieldAssignments(fields)
			if err != nil {
				return err
			}
			params := addNoteParams(deck, model, fieldMap, tags, allowDuplicate)
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "addNote", "params": params}, "Dry run: add note to %q", deck)
			}
			var id int64
			if err := state.Client.Invoke(cmd.Context(), "addNote", params, &id); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"note_id": id}, "Added note %d", id)
		},
	}
	cmd.Flags().StringVar(&deck, "deck", "", "Target deck name")
	cmd.Flags().StringVar(&model, "model", "", "Target model name")
	cmd.Flags().StringArrayVar(&fields, "field", nil, "Field assignment Key=Value (repeatable)")
	cmd.Flags().StringArrayVar(&tags, "tag", nil, "Tag to apply (repeatable)")
	cmd.Flags().BoolVar(&allowDuplicate, "allow-duplicate", false, "Allow duplicate note fields")
	return cmd
}

func newNoteAddBulkCmd(state *RootState) *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "add-bulk",
		Short: "Add notes from a JSON array file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if file == "" {
				return errs.New(errs.KindValidation, "--file is required")
			}
			payload, err := os.ReadFile(file)
			if err != nil {
				return errs.Wrap(errs.KindValidation, "failed to read file", err)
			}
			var notes []map[string]any
			if err := json.Unmarshal(payload, &notes); err != nil {
				return errs.Wrap(errs.KindValidation, "invalid bulk JSON payload", err)
			}
			params := map[string]any{"notes": notes}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "addNotes", "count": len(notes)}, "Dry run: add %d notes", len(notes))
			}
			var result []any
			if err := state.Client.Invoke(cmd.Context(), "addNotes", params, &result); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"results": result}, "Submitted %d note(s)", len(notes))
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "Path to JSON file")
	return cmd
}

func newNoteGetCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get note details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseIDArgs([]string{args[0]})
			if err != nil {
				return err
			}
			result, err := fetchNotesInfo(cmd, state, ids)
			if err != nil {
				return err
			}
			if len(result) == 0 {
				return errs.New(errs.KindNotFound, "note not found")
			}
			if err := writeSuccess(state, map[string]any{"note": result[0]}, "Loaded note %d", ids[0]); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				_, err := fmt.Fprintf(os.Stdout, "%v\n", result[0])
				return err
			}
			return nil
		},
	}
}

func newNoteFindCmd(state *RootState) *cobra.Command {
	var query string
	cmd := &cobra.Command{
		Use:   "find",
		Short: "Find note IDs by query",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if query == "" {
				return errs.New(errs.KindValidation, "--query is required")
			}
			var ids []int64
			if err := state.Client.Invoke(cmd.Context(), "findNotes", map[string]any{"query": query}, &ids); err != nil {
				return err
			}
			if err := writeSuccess(state, map[string]any{"ids": ids}, "Found %d note(s)", len(ids)); err != nil {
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

func newNoteUpdateCmd(state *RootState) *cobra.Command {
	var fields []string
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update note fields",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(fields) == 0 {
				return errs.New(errs.KindValidation, "at least one --field is required")
			}
			ids, err := parseIDArgs([]string{args[0]})
			if err != nil {
				return err
			}
			fieldMap, err := parseFieldAssignments(fields)
			if err != nil {
				return err
			}
			params := map[string]any{"note": map[string]any{"id": ids[0], "fields": fieldMap}}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "updateNoteFields", "params": params}, "Dry run: update note %d", ids[0])
			}
			if err := state.Client.Invoke(cmd.Context(), "updateNoteFields", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"note_id": ids[0]}, "Updated note %d", ids[0])
		},
	}
	cmd.Flags().StringArrayVar(&fields, "field", nil, "Field assignment Key=Value (repeatable)")
	return cmd
}

func newNoteDeleteCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id...>",
		Short: "Delete note(s)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseIDArgs(args)
			if err != nil {
				return err
			}
			if err := requireConfirmation(state, fmt.Sprintf("Delete %d note(s)?", len(ids))); err != nil {
				return err
			}
			params := map[string]any{"notes": ids}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "deleteNotes", "params": params}, "Dry run: delete %d note(s)", len(ids))
			}
			if err := state.Client.Invoke(cmd.Context(), "deleteNotes", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"deleted": ids}, "Deleted %d note(s)", len(ids))
		},
	}
}

func newNoteMoveCmd(state *RootState) *cobra.Command {
	var deck string
	cmd := &cobra.Command{
		Use:   "move <id...>",
		Short: "Move notes to another deck",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if deck == "" {
				return errs.New(errs.KindValidation, "--deck is required")
			}
			noteIDs, err := parseIDArgs(args)
			if err != nil {
				return err
			}
			cards, err := fetchCardIDsForNotes(cmd, state, noteIDs)
			if err != nil {
				return err
			}
			params := map[string]any{"cards": cards, "deck": deck}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "changeDeck", "params": params}, "Dry run: move %d note(s) to %q", len(noteIDs), deck)
			}
			if err := state.Client.Invoke(cmd.Context(), "changeDeck", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"notes": noteIDs, "cards": cards, "deck": deck}, "Moved %d note(s) to %q", len(noteIDs), deck)
		},
	}
	cmd.Flags().StringVar(&deck, "deck", "", "Target deck name")
	return cmd
}

func addNoteParams(deck, model string, fields map[string]string, tags []string, allowDuplicate bool) map[string]any {
	return map[string]any{
		"note": map[string]any{
			"deckName":  deck,
			"modelName": model,
			"fields":    fields,
			"tags":      tags,
			"options": map[string]any{
				"allowDuplicate": allowDuplicate,
			},
		},
	}
}

func fetchNotesInfo(cmd *cobra.Command, state *RootState, ids []int64) ([]map[string]any, error) {
	var notes []map[string]any
	err := state.Client.Invoke(cmd.Context(), "notesInfo", map[string]any{"notes": ids}, &notes)
	if err != nil {
		return nil, err
	}
	return notes, nil
}

func fetchCardIDsForNotes(cmd *cobra.Command, state *RootState, noteIDs []int64) ([]int64, error) {
	notes, err := fetchNotesInfo(cmd, state, noteIDs)
	if err != nil {
		return nil, err
	}
	cardIDs := []int64{}
	for _, note := range notes {
		cards, ok := note["cards"].([]any)
		if !ok {
			continue
		}
		for _, raw := range cards {
			num, ok := raw.(float64)
			if !ok {
				continue
			}
			cardIDs = append(cardIDs, int64(num))
		}
	}
	if len(cardIDs) == 0 {
		return nil, errs.New(errs.KindNotFound, "no cards found for provided notes")
	}
	return cardIDs, nil
}
