package ankiconnect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	errs "anki-cli/internal/errors"
)

// Client defines AnkiConnect operations exposed to command handlers.
type Client interface {
	Invoke(ctx context.Context, action string, params any, out any) error
	Version(ctx context.Context) (int, error)
}

// Config controls HTTP behavior for the AnkiConnect client.
type Config struct {
	Endpoint string
	Version  int
	Timeout  time.Duration
	Retries  int
}

type request struct {
	Action  string `json:"action"`
	Version int    `json:"version"`
	Params  any    `json:"params,omitempty"`
}

type response struct {
	Result json.RawMessage `json:"result"`
	Error  *string         `json:"error"`
}

type client struct {
	endpoint string
	version  int
	retries  int
	http     *http.Client
}

// NewClient creates an AnkiConnect client with sane defaults.
func NewClient(cfg Config) Client {
	timeout := cfg.Timeout
	version := cfg.Version
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if version <= 0 {
		version = 6
	}
	return &client{
		endpoint: cfg.Endpoint,
		version:  version,
		retries:  cfg.Retries,
		http:     &http.Client{Timeout: timeout},
	}
}

// Version requests the AnkiConnect API version.
func (c *client) Version(ctx context.Context) (int, error) {
	var version int
	if err := c.Invoke(ctx, "version", nil, &version); err != nil {
		return 0, err
	}
	return version, nil
}

// Invoke sends a single action request and decodes its result.
func (c *client) Invoke(ctx context.Context, action string, params any, out any) error {
	body, err := c.makeBody(action, params)
	if err != nil {
		return errs.Wrap(errs.KindInternal, "failed to encode request", err)
	}
	respBody, err := c.doWithRetry(ctx, body)
	if err != nil {
		return err
	}
	return decodeResponse(respBody, out)
}

func (c *client) makeBody(action string, params any) ([]byte, error) {
	if strings.TrimSpace(action) == "" {
		return nil, errs.New(errs.KindValidation, "action cannot be empty")
	}
	req := request{Action: action, Version: c.version, Params: params}
	return json.Marshal(req)
}

func (c *client) doWithRetry(ctx context.Context, body []byte) ([]byte, error) {
	maxAttempts := c.retries + 1
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		respBody, err := c.doOnce(ctx, body)
		if err == nil {
			return respBody, nil
		}
		if !isRetryable(err) || attempt == maxAttempts {
			return nil, err
		}
	}
	return nil, errs.New(errs.KindInternal, "unreachable retry state")
}

func (c *client) doOnce(ctx context.Context, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, errs.Wrap(errs.KindInternal, "failed to create request", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, classifyTransportError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errs.New(errs.KindConnection, fmt.Sprintf("unexpected HTTP status: %d", resp.StatusCode))
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errs.Wrap(errs.KindConnection, "failed to read response", err)
	}
	return respBody, nil
}

func decodeResponse(body []byte, out any) error {
	var resp response
	if err := json.Unmarshal(body, &resp); err != nil {
		return errs.Wrap(errs.KindInternal, "invalid response payload", err)
	}
	if resp.Error != nil {
		return errs.New(errs.KindAnkiConnect, *resp.Error)
	}
	if out == nil {
		return nil
	}
	if len(resp.Result) == 0 || string(resp.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(resp.Result, out); err != nil {
		return errs.Wrap(errs.KindInternal, "failed to decode response result", err)
	}
	return nil
}

func classifyTransportError(err error) error {
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return errs.Wrap(errs.KindTimeout, "request timed out", err)
	}
	return errs.Wrap(errs.KindConnection, "failed to reach AnkiConnect", err)
}

func isRetryable(err error) bool {
	ae, ok := err.(*errs.AppError)
	if !ok {
		return false
	}
	return ae.Kind == errs.KindConnection || ae.Kind == errs.KindTimeout
}
