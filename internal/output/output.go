package output

import (
	"encoding/json"
	"fmt"
	"io"
)

// Envelope is the stable machine-readable response wrapper.
type Envelope struct {
	OK    bool     `json:"ok"`
	Data  any      `json:"data,omitempty"`
	Error *ErrBody `json:"error,omitempty"`
	Meta  *Meta    `json:"meta,omitempty"`
}

// ErrBody represents a serialized command error.
type ErrBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// Meta contains optional command execution metadata.
type Meta struct {
	Command    string `json:"command"`
	DurationMS int64  `json:"duration_ms"`
}

// WriteJSON marshals any value as pretty JSON.
func WriteJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

// WriteTextLine writes a single line to output.
func WriteTextLine(w io.Writer, format string, args ...any) error {
	_, err := fmt.Fprintf(w, format+"\n", args...)
	return err
}
