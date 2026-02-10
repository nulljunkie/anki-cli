package cli

import (
	"encoding/json"
	"fmt"
	"os"

	errs "anki-cli/internal/errors"

	"github.com/spf13/cobra"
)

func newModelCmd(state *RootState) *cobra.Command {
	cmd := &cobra.Command{Use: "model", Short: "Manage Anki note types (models)"}
	cmd.AddCommand(
		newModelListCmd(state),
		newModelGetCmd(state),
		newModelCreateCmd(state),
		newModelUpdateCmd(state),
		newModelDeleteCmd(state),
	)
	return cmd
}

func newModelListCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List model names",
		RunE: func(cmd *cobra.Command, _ []string) error {
			var models []string
			if err := state.Client.Invoke(cmd.Context(), "modelNames", nil, &models); err != nil {
				return err
			}
			if err := writeSuccess(state, map[string]any{"models": models}, "Found %d model(s)", len(models)); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				for _, model := range models {
					if _, err := fmt.Fprintf(os.Stdout, "%s\n", model); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

func newModelGetCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "get <name>",
		Short: "Get model fields/templates/css",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			fields, err := getModelFields(cmd, state, name)
			if err != nil {
				return err
			}
			templates, err := getModelTemplates(cmd, state, name)
			if err != nil {
				return err
			}
			styling, err := getModelStyling(cmd, state, name)
			if err != nil {
				return err
			}
			payload := map[string]any{
				"name":      name,
				"fields":    fields,
				"templates": templates,
				"styling":   styling,
			}
			if err := writeSuccess(state, payload, "Loaded model %q", name); err != nil {
				return err
			}
			if state.Config.Output == "text" && !state.Flags.Quiet {
				_, err := fmt.Fprintf(os.Stdout, "%v\n", payload)
				return err
			}
			return nil
		},
	}
}

func newModelCreateCmd(state *RootState) *cobra.Command {
	var name string
	var fields []string
	var templateFile string
	var cssFile string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a model",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if name == "" || len(fields) == 0 || templateFile == "" {
				return errs.New(errs.KindValidation, "--name, --field, and --template-file are required")
			}
			templates, err := loadJSONFile(templateFile)
			if err != nil {
				return err
			}
			css, err := loadOptionalTextFile(cssFile)
			if err != nil {
				return err
			}
			params := map[string]any{
				"modelName":     name,
				"inOrderFields": fields,
				"cardTemplates": templates,
				"css":           css,
			}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "createModel", "params": params}, "Dry run: create model %q", name)
			}
			if err := state.Client.Invoke(cmd.Context(), "createModel", params, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"model": name}, "Created model %q", name)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Model name")
	cmd.Flags().StringArrayVar(&fields, "field", nil, "Field name (repeatable)")
	cmd.Flags().StringVar(&templateFile, "template-file", "", "Path to templates JSON file")
	cmd.Flags().StringVar(&cssFile, "css-file", "", "Path to CSS file")
	return cmd
}

func newModelUpdateCmd(state *RootState) *cobra.Command {
	var cssFile string
	var templateFile string
	cmd := &cobra.Command{
		Use:   "update <name>",
		Short: "Update model CSS and/or templates",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cssFile == "" && templateFile == "" {
				return errs.New(errs.KindValidation, "provide --css-file and/or --template-file")
			}
			name := args[0]
			updates := map[string]any{}
			if cssFile != "" {
				css, err := loadOptionalTextFile(cssFile)
				if err != nil {
					return err
				}
				params := map[string]any{"model": map[string]any{"name": name, "css": css}}
				updates["styling"] = params
				if !state.Flags.DryRun {
					if err := state.Client.Invoke(cmd.Context(), "updateModelStyling", params, nil); err != nil {
						return err
					}
				}
			}
			if templateFile != "" {
				templates, err := loadJSONFile(templateFile)
				if err != nil {
					return err
				}
				params := map[string]any{"model": map[string]any{"name": name, "templates": templates}}
				updates["templates"] = params
				if !state.Flags.DryRun {
					if err := state.Client.Invoke(cmd.Context(), "updateModelTemplates", params, nil); err != nil {
						return err
					}
				}
			}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"actions": updates}, "Dry run: update model %q", name)
			}
			return writeSuccess(state, map[string]any{"model": name, "updated": updates}, "Updated model %q", name)
		},
	}
	cmd.Flags().StringVar(&cssFile, "css-file", "", "Path to CSS file")
	cmd.Flags().StringVar(&templateFile, "template-file", "", "Path to templates JSON file")
	return cmd
}

func newModelDeleteCmd(state *RootState) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a model",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := requireConfirmation(state, "Delete model \""+name+"\"?"); err != nil {
				return err
			}
			if state.Flags.DryRun {
				return writeSuccess(state, map[string]any{"action": "deleteModel", "model": name}, "Dry run: delete model %q", name)
			}
			if err := state.Client.Invoke(cmd.Context(), "deleteModel", map[string]any{"modelName": name}, nil); err != nil {
				return err
			}
			return writeSuccess(state, map[string]any{"model": name}, "Deleted model %q", name)
		},
	}
}

func getModelFields(cmd *cobra.Command, state *RootState, name string) ([]string, error) {
	var fields []string
	err := state.Client.Invoke(cmd.Context(), "modelFieldNames", map[string]any{"modelName": name}, &fields)
	if err != nil {
		return nil, err
	}
	return fields, nil
}

func getModelTemplates(cmd *cobra.Command, state *RootState, name string) (map[string]any, error) {
	var templates map[string]any
	err := state.Client.Invoke(cmd.Context(), "modelTemplates", map[string]any{"modelName": name}, &templates)
	if err != nil {
		return nil, err
	}
	return templates, nil
}

func getModelStyling(cmd *cobra.Command, state *RootState, name string) (map[string]any, error) {
	var styling map[string]any
	err := state.Client.Invoke(cmd.Context(), "modelStyling", map[string]any{"modelName": name}, &styling)
	if err != nil {
		return nil, err
	}
	return styling, nil
}

func loadJSONFile(path string) (any, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, errs.Wrap(errs.KindValidation, "failed to read JSON file", err)
	}
	var parsed any
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil, errs.Wrap(errs.KindValidation, "invalid JSON file", err)
	}
	return parsed, nil
}

func loadOptionalTextFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", errs.Wrap(errs.KindValidation, "failed to read text file", err)
	}
	return string(content), nil
}
