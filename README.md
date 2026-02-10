# anki-cli

Command-line interface for Anki via AnkiConnect, written in Go.

## Requirements

- Anki desktop running
- AnkiConnect addon installed and enabled
- Default endpoint available at `http://127.0.0.1:8765`

## Quick Start

```bash
go run ./cmd/anki-cli ping
go run ./cmd/anki-cli deck list
go run ./cmd/anki-cli note find --query 'deck:Default'
```

## Common Commands

```bash
go run ./cmd/anki-cli note add --deck Default --model Basic --field Front='hola' --field Back='hello'
go run ./cmd/anki-cli card list --query 'deck:Default'
go run ./cmd/anki-cli tag add --notes 1,2 --tag difficult
go run ./cmd/anki-cli media list
go run ./cmd/anki-cli model list
```

## JSON Output

Use `--json` for machine-readable output:

```bash
go run ./cmd/anki-cli deck list --json
```

See `docs/json-output.md` for the full envelope contract.

## Configuration

Config precedence:

1. CLI flags
2. Environment variables
3. Config file
4. Defaults

Environment variables:

- `ANKI_CONNECT_URL`
- `ANKI_CONNECT_VERSION`
- `ANKI_CLI_TIMEOUT`
- `ANKI_CLI_OUTPUT` (`text` or `json`)

## CI (Build Matrix)

GitHub Actions runs tests and build on every push/PR across:

- `ubuntu-latest`
- `macos-latest`
- `windows-latest`

Workflow file: `.github/workflows/ci.yml`.

## Releases (GoReleaser)

Tagging a version like `v0.1.0` triggers a release workflow that builds and publishes binaries for:

- Linux `amd64`, `arm64`
- macOS `amd64`, `arm64`
- Windows `amd64`, `arm64`

Config file: `.goreleaser.yaml`.
Release workflow: `.github/workflows/release.yml`.
