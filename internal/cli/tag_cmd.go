package cli

import (
	"fmt"
	"os"
	"strings"

	errs "anki-cli/internal/errors"

	"github.com/spf13/cobra"
)

func newTagCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{Use: "tag", Short: "Manage Anki tags"}
	cmd.AddCommand(
		newTagListCmd(state),
		newTagAddCmd(state),
		newTagRemoveCmd(state),
		newTagRenameCmd(state),
	)
	return cmd
}

func newTagListCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all tags",
		RunE: func(cmd *cobra.Command, _ []string) error {
			var tags []string
			if err := state.Client.Invoke(cmd.Context(), "getTags", nil, &tags); err != nil {
				return err
			}
			if err := writeSuccess(state, map[string]any{"tags": tags}, "Found %d tag(s)", len(tags)); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				for _, tag := range tags {
					if _, err := fmt.Fprintf(os.Stdout, "%s\n", tag); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

func newTagAddCmd(state *RootState) *cobra.Command {
	return newTagModifyCmd(state, "add", "addTags", "Add tag(s) to notes")
}

func newTagRemoveCmd(state *RootState) *cobra.Command {
	return newTagModifyCmd(state, "remove", "removeTags", "Remove tag(s) from notes")
}

func newTagModifyCmd(state *RootState, use, action, short string) *cobra.Command {
	var notes []string
	var tags []string
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if len(notes) == 0 || len(tags) == 0 {
				return errs.New(errs.KindValidation, "--notes and at least one --tag are required")
			}
			noteIDs, err := parseIDArgs(notes)
			if err != nil {
				return err
			}
			joined := strings.Join(tags, " ")
			params := map[string]any{"notes": noteIDs, "tags": joined}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": action, "params": params}, "Dry run: %s tags on %d note(s)", use, len(noteIDs))
			}
			if err := state.Client.Invoke(cmd.Context(), action, params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"notes": noteIDs, "tags": tags}, "%s tags on %d note(s)", pastTense(use), len(noteIDs))
		},
	}
	cmd.Flags().StringArrayVar(&notes, "notes", nil, "Note IDs (repeat or CSV)")
	cmd.Flags().StringArrayVar(&tags, "tag", nil, "Tag to apply (repeatable)")
	return cmd
}

func pastTense(verb string) string {
	switch verb {
	case "add":
		return "Added"
	case "remove":
		return "Removed"
	default:
		return title(verb)
	}
}

func newTagRenameCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "rename <old> <new>",
		Short: "Rename a tag",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := map[string]any{"tag": args[0], "replaceWith": args[1]}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "replaceTags", "params": params}, "Dry run: rename tag %q -> %q", args[0], args[1])
			}
			if err := state.Client.Invoke(cmd.Context(), "replaceTags", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"from": args[0], "to": args[1]}, "Renamed tag %q -> %q", args[0], args[1])
		},
	}
}
