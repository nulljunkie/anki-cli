package cli

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	errs "anki-cli/internal/errors"
	"anki-cli/internal/output"
)

func writeSuccess(state *RootState, data any, text string, args ...any) error {
	if state.Config.Output == "json" {
		return output.WriteJSON(os.Stdout, output.Envelope{OK: true, Data: data})
	}
	if state.Flags.Quiet {
		return nil
	}
	_, err := fmt.Fprintf(os.Stdout, text+"\n", args...)
	return err
}

func requireConfirmation(state *RootState, prompt string) error {
	if state.Flags.Yes {
		return nil
	}
	if state.Config.Output == "json" {
		return errs.New(errs.KindValidation, "use --yes for destructive operations in JSON mode")
	}
	reader := bufio.NewReader(os.Stdin)
	if _, err := fmt.Fprintf(os.Stdout, "%s [y/N]: ", prompt); err != nil {
		return err
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	if answer != "y" && answer != "yes" {
		return errs.New(errs.KindValidation, "operation cancelled")
	}
	return nil
}

func parseFieldAssignments(fields []string) (map[string]string, error) {
	parsed := map[string]string{}
	for _, pair := range fields {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, errs.New(errs.KindValidation, "invalid --field value, expected Key=Value")
		}
		key := strings.TrimSpace(parts[0])
		parsed[key] = parts[1]
	}
	return parsed, nil
}

func parseIDArgs(values []string) ([]int64, error) {
	ids := make([]int64, 0, len(values))
	seen := map[int64]struct{}{}
	for _, value := range values {
		pieces := strings.Split(value, ",")
		for _, piece := range pieces {
			item := strings.TrimSpace(piece)
			if item == "" {
				continue
			}
			id, err := strconv.ParseInt(item, 10, 64)
			if err != nil || id <= 0 {
				return nil, errs.New(errs.KindValidation, "IDs must be positive integers")
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, errs.New(errs.KindValidation, "at least one ID is required")
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}
