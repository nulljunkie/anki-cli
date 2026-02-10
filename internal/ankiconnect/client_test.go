package ankiconnect

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	errs "anki-cli/internal/errors"
)

func TestClientVersionSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":6,"error":null}`))
	}))
	t.Cleanup(ts.Close)

	client := NewClient(Config{Endpoint: ts.URL, Version: 6, Timeout: time.Second})
	version, err := client.Version(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if version != 6 {
		t.Fatalf("expected version 6, got %d", version)
	}
}

func TestClientAnkiConnectError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":null,"error":"boom"}`))
	}))
	t.Cleanup(ts.Close)

	client := NewClient(Config{Endpoint: ts.URL, Version: 6, Timeout: time.Second})
	err := client.Invoke(context.Background(), "version", nil, nil)
	ae, ok := err.(*errs.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if ae.Kind != errs.KindAnkiConnect {
		t.Fatalf("expected kind %s, got %s", errs.KindAnkiConnect, ae.Kind)
	}
}
