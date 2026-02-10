# anki-cli Product Specification

## 1. Overview

`anki-cli` is a local-first command-line application written in Go that exposes Anki operations through AnkiConnect.

Primary objective: provide complete automation-friendly access to notes, decks, models (schemas), cards, tags, media, and review actions with robust validation, consistent output contracts, and safe defaults.

## 2. Goals and Scope

### 2.1 Goals

- Full CRUD and operational coverage for:
  - Notes
  - Decks
  - Models (Anki note types / schemas)
  - Cards
  - Tags
  - Media
- Predictable CLI behavior for scripting:
  - Stable exit codes
  - Structured JSON output on all commands
  - Non-interactive operation with explicit flags
- Strong reliability and diagnostics:
  - Connection checks
  - Input validation
  - Actionable error messages

### 2.2 Non-goals (v1)

- Replacing all advanced Anki browser UI workflows
- Cloud-hosted multi-user control plane
- Custom scheduling engine independent of Anki

## 3. Users and Use Cases

### 3.1 Primary users

- Power users automating study workflows
- Developers integrating Anki into scripts/tools
- Content maintainers doing bulk updates/imports

### 3.2 Core use cases

- Add notes to a specific deck and model with tags
- Query notes/cards using Anki browser search syntax
- Bulk update fields/tags/deck assignment
- Manage models and templates programmatically
- Upload and retrieve media files
- Suspend/bury/answer cards from terminal workflows

## 4. External Dependencies

- Anki desktop must be running
- AnkiConnect addon installed and enabled
- Default endpoint: `http://127.0.0.1:8765`
- Target AnkiConnect API version: `6`

## 5. Functional Requirements

### 5.1 Global behavior

- Provide root command `anki-cli`
- Global flags:
  - `--json` (machine-readable output)
  - `--timeout <duration>` (default `10s`)
  - `--quiet`
  - `--verbose`
  - `--no-color`
  - `--yes` (skip destructive confirmations)
  - `--dry-run` (simulate mutating operations where feasible)
- Configuration precedence:
  1. Flags
  2. Environment variables
  3. Config file
  4. Built-in defaults

### 5.2 Health and config

- `ping`: verify endpoint reachability and response validity
- `version`: show CLI version + AnkiConnect version
- `config show`: print effective config (redact sensitive data if added later)

### 5.3 Deck operations

- List deck names
- Create deck
- Rename deck
- Delete deck with explicit card deletion behavior
- Get deck stats

### 5.4 Note operations

- Add one note
- Add many notes from JSON file/stdin
- Get note details by ID
- Find note IDs by query
- Update note fields
- Delete notes
- Move notes/cards to another deck

### 5.5 Model operations

- List models
- Get model details (fields, templates, CSS)
- Create model with fields, templates, CSS
- Update model metadata/components where supported
- Delete model (with safe confirmation)

### 5.6 Card operations

- Find cards by query
- Get card details
- Suspend/unsuspend cards
- Bury/unbury cards
- Answer cards with ease/rating

### 5.7 Tag operations

- List tags
- Add tags to notes
- Remove tags from notes
- Rename/replace tags

### 5.8 Media operations

- List media by pattern
- Add/store media file
- Retrieve media file to disk
- Delete media file

## 6. Non-Functional Requirements

### 6.1 Reliability

- HTTP timeout default: `10s`
- Retry transient connection failures at most 2 times
- Strict response validation (`result` XOR `error`)

### 6.2 Performance

- Use AnkiConnect `multi` for bulk operations when available
- Support `--limit` and `--offset` on list-like outputs where meaningful
- Optional bounded parallelism for batch operations (`--concurrency`, safe defaults)

### 6.3 Security

- Default and recommended endpoint is localhost
- Warn when endpoint host is not loopback/local
- Never execute shell using user-provided values

### 6.4 Usability

- Human-readable text output by default
- JSON output contract stable across patch releases
- Helpful error messages with likely resolution steps

## 7. CLI Command Tree (v1)

Detailed command/flag matrix lives in `docs/cli-command-matrix.md`.

Top-level groups:

- `health`: `ping`, `version`
- `config`: `show`
- `deck`: `list`, `create`, `rename`, `delete`, `stats`
- `note`: `add`, `add-bulk`, `get`, `find`, `update`, `delete`, `move`
- `model`: `list`, `get`, `create`, `update`, `delete`
- `card`: `list`, `get`, `suspend`, `unsuspend`, `bury`, `unbury`, `answer`
- `tag`: `list`, `add`, `remove`, `rename`
- `media`: `list`, `add`, `get`, `delete`

## 8. Output Contract

### 8.1 Text mode

- Concise success/error lines
- Tabular output for list commands
- Optional `--quiet` suppresses non-error chatter

### 8.2 JSON mode

Envelope for all commands:

```json
{
  "ok": true,
  "data": {},
  "error": null,
  "meta": {
    "command": "note add",
    "duration_ms": 42
  }
}
```

Error shape:

```json
{
  "ok": false,
  "data": null,
  "error": {
    "code": "ANKI_CONNECT_ERROR",
    "message": "model was not found",
    "details": {
      "action": "addNote"
    }
  }
}
```

## 9. Exit Codes

- `0`: success
- `1`: unknown/internal failure
- `2`: validation error
- `3`: connection/transport error
- `4`: AnkiConnect returned logical error
- `5`: not found/no matches

## 10. Validation and Safety

- IDs must be positive integers
- Mutating commands validate required flags
- Destructive operations require confirmation unless `--yes`
- Note creation validates deck/model existence and required model fields
- `--dry-run` returns planned action payload without mutation where possible

## 11. Error Taxonomy

- `ValidationError`
- `ConnectionError`
- `TimeoutError`
- `AnkiConnectError`
- `NotFoundError`
- `InternalError`

Each error maps to one exit code and one JSON `error.code`.

## 12. Architecture

```
cmd/anki-cli/main.go
internal/cli/...
internal/app/...
internal/ankiconnect/client.go
internal/ankiconnect/actions.go
internal/domain/...
internal/output/...
internal/config/...
internal/errors/...
```

Design principles:

- Thin command handlers
- Business logic in application services
- Strongly typed request/response DTOs
- Small focused functions and clear naming

## 13. Testing Strategy

- Unit tests:
  - flag/arg parsing
  - validation
  - output formatting
  - error mapping
- Integration tests:
  - mock AnkiConnect HTTP server fixtures
  - command execution against mock responses
- Contract tests:
  - golden files for JSON output shapes

Test naming conventions and style follow project guidelines.

## 14. Release and Versioning

- SemVer for CLI
- Backward-compatible JSON contracts in minor/patch versions
- Breaking contract changes only in major versions

## 15. Milestones

- M1: foundation (`ping`, `version`, config, client, error model)
- M2: deck + note operations
- M3: model operations
- M4: card + tag + media operations
- M5: bulk ops, dry-run, polish, docs, test hardening

## 16. Acceptance Criteria (v1)

- Complete command coverage in matrix implemented and documented
- All commands support `--json`
- Errors are consistent and map to documented exit codes
- Integration tests cover success/failure paths for all command groups
- Usability verified on Linux/macOS/Windows for core flows
