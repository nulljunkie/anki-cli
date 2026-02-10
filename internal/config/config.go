package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	defaultEndpoint = "http://127.0.0.1:8765"
	defaultVersion  = 6
	defaultTimeout  = 10 * time.Second
	defaultOutput   = "text"
)

// Config stores effective runtime settings.
type Config struct {
	Endpoint string        `yaml:"endpoint" json:"endpoint"`
	Version  int           `yaml:"version" json:"version"`
	Timeout  time.Duration `yaml:"timeout" json:"timeout"`
	Output   string        `yaml:"output" json:"output"`
}

// Overrides represent explicit values passed by CLI flags.
type Overrides struct {
	Endpoint string
	Version  int
	Timeout  time.Duration
	Output   string
}

type fileConfig struct {
	Endpoint string `yaml:"endpoint"`
	Version  int    `yaml:"version"`
	Timeout  string `yaml:"timeout"`
	Output   string `yaml:"output"`
}

// Load resolves config from defaults, file, env, then explicit overrides.
func Load(overrides Overrides) (Config, error) {
	cfg := Config{
		Endpoint: defaultEndpoint,
		Version:  defaultVersion,
		Timeout:  defaultTimeout,
		Output:   defaultOutput,
	}
	applyFile(&cfg)
	if err := applyEnv(&cfg); err != nil {
		return Config{}, err
	}
	applyOverrides(&cfg, overrides)
	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyFile(cfg *Config) {
	path, err := configPath()
	if err != nil {
		return
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var file fileConfig
	if yaml.Unmarshal(bytes, &file) != nil {
		return
	}
	if file.Endpoint != "" {
		cfg.Endpoint = file.Endpoint
	}
	if file.Version > 0 {
		cfg.Version = file.Version
	}
	if file.Timeout != "" {
		if d, err := time.ParseDuration(file.Timeout); err == nil {
			cfg.Timeout = d
		}
	}
	if file.Output != "" {
		cfg.Output = strings.ToLower(file.Output)
	}
}

func applyEnv(cfg *Config) error {
	if endpoint := os.Getenv("ANKI_CONNECT_URL"); endpoint != "" {
		cfg.Endpoint = endpoint
	}
	if version := os.Getenv("ANKI_CONNECT_VERSION"); version != "" {
		v, err := strconv.Atoi(version)
		if err != nil {
			return fmt.Errorf("invalid ANKI_CONNECT_VERSION: %w", err)
		}
		cfg.Version = v
	}
	if timeout := os.Getenv("ANKI_CLI_TIMEOUT"); timeout != "" {
		d, err := time.ParseDuration(timeout)
		if err != nil {
			return fmt.Errorf("invalid ANKI_CLI_TIMEOUT: %w", err)
		}
		cfg.Timeout = d
	}
	if output := os.Getenv("ANKI_CLI_OUTPUT"); output != "" {
		cfg.Output = strings.ToLower(output)
	}
	return nil
}

func applyOverrides(cfg *Config, overrides Overrides) {
	if overrides.Endpoint != "" {
		cfg.Endpoint = overrides.Endpoint
	}
	if overrides.Version > 0 {
		cfg.Version = overrides.Version
	}
	if overrides.Timeout > 0 {
		cfg.Timeout = overrides.Timeout
	}
	if overrides.Output != "" {
		cfg.Output = strings.ToLower(overrides.Output)
	}
}

func validate(cfg Config) error {
	if cfg.Endpoint == "" {
		return fmt.Errorf("endpoint cannot be empty")
	}
	if cfg.Version <= 0 {
		return fmt.Errorf("version must be > 0")
	}
	if cfg.Timeout <= 0 {
		return fmt.Errorf("timeout must be > 0")
	}
	if cfg.Output != "text" && cfg.Output != "json" {
		return fmt.Errorf("output must be 'text' or 'json'")
	}
	return nil
}

func configPath() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "anki-cli", "config.yaml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "anki-cli", "config.yaml"), nil
}
