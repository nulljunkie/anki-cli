package cli

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type testRequest struct {
	Action string         `json:"action"`
	Params map[string]any `json:"params"`
}

type actionHandler func(t *testing.T, req testRequest) (any, *string)

func TestDeckListJSON(t *testing.T) {
	server := newMockAnkiServer(t, map[string]actionHandler{
		"deckNames": func(_ *testing.T, _ testRequest) (any, *string) {
			return []string{"Default", "Spanish"}, nil
		},
	})
	defer server.Close()

	out, err := runCLIForTest(t, server.URL, []string{"deck", "list", "--json"})
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	env := decodeEnvelope(t, out)
	if !env.OK {
		t.Fatalf("expected ok=true")
	}
	data := env.Data.(map[string]any)
	decks := data["decks"].([]any)
	if len(decks) != 2 {
		t.Fatalf("expected 2 decks, got %d", len(decks))
	}
}

func TestNoteAddJSON(t *testing.T) {
	server := newMockAnkiServer(t, map[string]actionHandler{
		"addNote": func(t *testing.T, req testRequest) (any, *string) {
			note := req.Params["note"].(map[string]any)
			if note["deckName"] != "Default" {
				t.Fatalf("expected deckName=Default")
			}
			return int64(42), nil
		},
	})
	defer server.Close()

	out, err := runCLIForTest(t, server.URL, []string{"note", "add", "--deck", "Default", "--model", "Basic", "--field", "Front=hola", "--field", "Back=hello", "--json"})
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	env := decodeEnvelope(t, out)
	data := env.Data.(map[string]any)
	if data["note_id"].(float64) != 42 {
		t.Fatalf("expected note_id=42, got %v", data["note_id"])
	}
}

func TestModelGetJSON(t *testing.T) {
	server := newMockAnkiServer(t, map[string]actionHandler{
		"modelFieldNames": func(_ *testing.T, _ testRequest) (any, *string) {
			return []string{"Front", "Back"}, nil
		},
		"modelTemplates": func(_ *testing.T, _ testRequest) (any, *string) {
			return map[string]any{"Card 1": map[string]any{"Front": "{{Front}}", "Back": "{{Back}}"}}, nil
		},
		"modelStyling": func(_ *testing.T, _ testRequest) (any, *string) {
			return map[string]any{"css": ".card {}"}, nil
		},
	})
	defer server.Close()

	out, err := runCLIForTest(t, server.URL, []string{"model", "get", "Basic", "--json"})
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	env := decodeEnvelope(t, out)
	data := env.Data.(map[string]any)
	if data["name"].(string) != "Basic" {
		t.Fatalf("expected model Basic")
	}
}

func TestCardListJSON(t *testing.T) {
	server := newMockAnkiServer(t, map[string]actionHandler{
		"findCards": func(_ *testing.T, _ testRequest) (any, *string) {
			return []int64{1001, 1002}, nil
		},
	})
	defer server.Close()

	out, err := runCLIForTest(t, server.URL, []string{"card", "list", "--query", "deck:Default", "--json"})
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	env := decodeEnvelope(t, out)
	data := env.Data.(map[string]any)
	ids := data["ids"].([]any)
	if len(ids) != 2 {
		t.Fatalf("expected 2 IDs")
	}
}

func TestTagAddJSON(t *testing.T) {
	server := newMockAnkiServer(t, map[string]actionHandler{
		"addTags": func(_ *testing.T, req testRequest) (any, *string) {
			if req.Params["tags"].(string) != "hard" {
				msg := "unexpected tags"
				return nil, &msg
			}
			return nil, nil
		},
	})
	defer server.Close()

	out, err := runCLIForTest(t, server.URL, []string{"tag", "add", "--notes", "1,2", "--tag", "hard", "--json"})
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	env := decodeEnvelope(t, out)
	if !env.OK {
		t.Fatalf("expected ok=true")
	}
}

func TestMediaAddAndGetJSON(t *testing.T) {
	server := newMockAnkiServer(t, map[string]actionHandler{
		"storeMediaFile": func(t *testing.T, req testRequest) (any, *string) {
			encoded := req.Params["data"].(string)
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if string(decoded) != "hola" {
				t.Fatalf("expected payload hola")
			}
			return req.Params["filename"], nil
		},
		"retrieveMediaFile": func(_ *testing.T, req testRequest) (any, *string) {
			if req.Params["filename"].(string) != "test.txt" {
				msg := "file mismatch"
				return nil, &msg
			}
			return base64.StdEncoding.EncodeToString([]byte("world")), nil
		},
	})
	defer server.Close()

	inFile := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(inFile, []byte("hola"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	outFile := filepath.Join(t.TempDir(), "out.txt")

	if _, err := runCLIForTest(t, server.URL, []string{"media", "add", inFile, "--name", "test.txt", "--json"}); err != nil {
		t.Fatalf("media add failed: %v", err)
	}
	if _, err := runCLIForTest(t, server.URL, []string{"media", "get", "test.txt", "--out", outFile, "--json"}); err != nil {
		t.Fatalf("media get failed: %v", err)
	}
	bytes, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if string(bytes) != "world" {
		t.Fatalf("expected world, got %q", string(bytes))
	}
}

func runCLIForTest(t *testing.T, endpoint string, args []string) (string, error) {
	t.Helper()
	t.Setenv("ANKI_CONNECT_URL", endpoint)
	t.Setenv("ANKI_CONNECT_VERSION", "6")
	cmd := NewRootCmd()
	cmd.SetArgs(args)
	return captureStdout(t, func() error { return cmd.Execute() })
}

func captureStdout(t *testing.T, run func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() {
		os.Stdout = old
	}()

	runErr := run()
	_ = w.Close()
	bytes, readErr := io.ReadAll(r)
	if readErr != nil {
		t.Fatalf("read output: %v", readErr)
	}
	return string(bytes), runErr
}

func decodeEnvelope(t *testing.T, output string) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal([]byte(output), &env); err != nil {
		t.Fatalf("invalid JSON output: %v\noutput: %s", err, output)
	}
	return env
}

type envelope struct {
	OK    bool           `json:"ok"`
	Data  any            `json:"data"`
	Error map[string]any `json:"error"`
}

func newMockAnkiServer(t *testing.T, handlers map[string]actionHandler) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req testRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			msg := "invalid request"
			_ = json.NewEncoder(w).Encode(map[string]any{"result": nil, "error": msg})
			return
		}
		handler, ok := handlers[req.Action]
		if !ok {
			msg := "unsupported action: " + req.Action
			_ = json.NewEncoder(w).Encode(map[string]any{"result": nil, "error": msg})
			return
		}
		result, errMsg := handler(t, req)
		_ = json.NewEncoder(w).Encode(map[string]any{"result": result, "error": errMsg})
	}))
}
