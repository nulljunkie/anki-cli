package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadUsesEnvAndOverrides(t *testing.T) {
	t.Setenv("ANKI_CONNECT_URL", "http://env:8765")
	t.Setenv("ANKI_CONNECT_VERSION", "7")
	t.Setenv("ANKI_CLI_TIMEOUT", "2s")
	t.Setenv("ANKI_CLI_OUTPUT", "json")

	cfg, err := Load(Overrides{Endpoint: "http://flag:8765"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if cfg.Endpoint != "http://flag:8765" {
		t.Fatalf("expected override endpoint, got %s", cfg.Endpoint)
	}
	if cfg.Version != 7 {
		t.Fatalf("expected version 7, got %d", cfg.Version)
	}
	if cfg.Timeout != 2*time.Second {
		t.Fatalf("expected 2s timeout, got %s", cfg.Timeout)
	}
	if cfg.Output != "json" {
		t.Fatalf("expected json output, got %s", cfg.Output)
	}
}

func TestLoadReadsConfigFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	dir := filepath.Join(home, ".config", "anki-cli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	file := filepath.Join(dir, "config.yaml")
	content := []byte("endpoint: http://file:8765\nversion: 8\ntimeout: 4s\noutput: json\n")
	if err := os.WriteFile(file, content, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(Overrides{})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if cfg.Endpoint != "http://file:8765" {
		t.Fatalf("expected file endpoint, got %s", cfg.Endpoint)
	}
	if cfg.Version != 8 {
		t.Fatalf("expected version 8, got %d", cfg.Version)
	}
	if cfg.Timeout != 4*time.Second {
		t.Fatalf("expected timeout 4s, got %s", cfg.Timeout)
	}
}
