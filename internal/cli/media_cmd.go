package cli

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	errs "anki-cli/internal/errors"

	"github.com/spf13/cobra"
)

func newMediaCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{Use: "media", Short: "Manage Anki media files"}
	cmd.AddCommand(
		newMediaListCmd(state),
		newMediaAddCmd(state),
		newMediaGetCmd(state),
		newMediaDeleteCmd(state),
	)
	return cmd
}

func newMediaListCmd(state *RootState) *cobra.Command {
	var pattern string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List media files",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if pattern == "" {
				pattern = "*"
			}
			var files []string
			if err := state.Client.Invoke(cmd.Context(), "getMediaFilesNames", map[string]any{"pattern": pattern}, &files); err != nil {
				return err
			}
			if err := writeSuccess(state, map[string]any{"files": files}, "Found %d media file(s)", len(files)); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				for _, file := range files {
					if _, err := fmt.Fprintf(os.Stdout, "%s\n", file); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&pattern, "pattern", "", "Filename match pattern")
	return cmd
}

func newMediaAddCmd(state *RootState) *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "add <file>",
		Short: "Store a local file in Anki media",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filePath := args[0]
			content, err := os.ReadFile(filePath)
			if err != nil {
				return errs.Wrap(errs.KindValidation, "failed to read media file", err)
			}
			mediaName := name
			if mediaName == "" {
				mediaName = filepath.Base(filePath)
			}
			params := map[string]any{
				"filename": mediaName,
				"data":     base64.StdEncoding.EncodeToString(content),
			}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "storeMediaFile", "filename": mediaName}, "Dry run: add media %q", mediaName)
			}
			var stored string
			if err := state.Client.Invoke(cmd.Context(), "storeMediaFile", params, &stored); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"filename": stored}, "Stored media %q", stored)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Stored filename override")
	return cmd
}

func newMediaGetCmd(state *RootState) *cobra.Command {
	var outPath string
	cmd := &cobra.Command{
		Use:   "get <name>",
		Short: "Retrieve media file from Anki",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if outPath == "" {
				return errs.New(errs.KindValidation, "--out is required")
			}
			var encoded string
			if err := state.Client.Invoke(cmd.Context(), "retrieveMediaFile", map[string]any{"filename": args[0]}, &encoded); err != nil {
				return err
			}
			if encoded == "" {
				return errs.New(errs.KindNotFound, "media file not found")
			}
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				return errs.Wrap(errs.KindInternal, "invalid media payload", err)
			}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"filename": args[0], "out": outPath}, "Dry run: write media %q to %q", args[0], outPath)
			}
			if err := os.WriteFile(outPath, decoded, 0o644); err != nil {
				return errs.Wrap(errs.KindInternal, "failed to write output file", err)
			}
			return writeSuccess(state, map[string]any{"filename": args[0], "out": outPath}, "Wrote media to %q", outPath)
		},
	}
	cmd.Flags().StringVar(&outPath, "out", "", "Output path for retrieved media file")
	return cmd
}

func newMediaDeleteCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <name...>",
		Short: "Delete media files",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirmation(state, fmt.Sprintf("Delete %d media file(s)?", len(args))); err != nil {
				return err
			}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "deleteMediaFile", "files": args}, "Dry run: delete %d media file(s)", len(args))
			}
			for _, name := range args {
				if err := state.Client.Invoke(cmd.Context(), "deleteMediaFile", map[string]any{"filename": name}, nil); err != nil {
					return err
				}
			}
			return writeSuccess(state, map[string]any{"deleted": args}, "Deleted %d media file(s)", len(args))
		},
	}
}
