# Implementation Plan

This plan turns the specification into incremental deliverables with clear acceptance checks.

## Phase 0: Bootstrap

### Tasks

- Initialize Go module and directory layout.
- Add CLI framework (Cobra), config loader, and basic logger/output package.
- Add shared error types and exit-code mapping.

### Deliverables

- Runnable `anki-cli --help`
- `ping`, `version`, and `config show` commands wired

### Acceptance checks

- `anki-cli ping` returns success against mock server
- `--json` output envelope present and valid JSON

## Phase 1: AnkiConnect client foundation

### Tasks

- Implement HTTP client with timeout and optional retry.
- Implement generic `Invoke` method and `Version` shortcut.
- Add request/response validation and standardized error mapping.

### Deliverables

- `internal/ankiconnect/client.go`
- Unit tests for transport and error paths

### Acceptance checks

- Handles unreachable endpoint with connection exit code `3`
- Handles API logical errors with exit code `4`

## Phase 2: Deck and Note operations

### Tasks

- Implement deck services and commands.
- Implement note add/get/find/update/delete/move.
- Add parsing helpers for `--field`, CSV IDs, and search queries.

### Deliverables

- `deck` and `note` command groups complete
- Integration tests with mock fixtures

### Acceptance checks

- End-to-end CRUD for decks and notes through CLI
- Validation catches missing model/deck/required fields

## Phase 3: Model operations

### Tasks

- Implement model list/get/create/update/delete.
- Add file loaders for CSS/templates JSON input.
- Add compatibility handling for API differences by action availability.

### Deliverables

- `model` command group complete
- fixtures for model responses

### Acceptance checks

- Create and retrieve model with fields/templates/CSS
- Clear error when operation unsupported by installed addon

## Phase 4: Card, Tag, Media operations

### Tasks

- Implement card list/get/suspend/unsuspend/bury/unbury/answer.
- Implement tag list/add/remove/rename.
- Implement media list/add/get/delete.

### Deliverables

- `card`, `tag`, `media` command groups complete
- bulk command consistency for ID parsing and output

### Acceptance checks

- Bulk operations work with CSV and repeated args
- media add/get roundtrip preserves file bytes

## Phase 5: Bulk, UX, and hardening

### Tasks

- Add `multi` batching where beneficial.
- Add `--dry-run`, destructive confirmation guards, and `--yes` bypass.
- Improve text tables and concise messaging.
- Add docs and JSON contract golden tests.

### Deliverables

- polished UX and docs
- stable CI test suite

### Acceptance checks

- All commands support `--json`
- Error taxonomy and exit-code mapping fully consistent

## Suggested Backlog (Post-v1)

- Import/export helper commands for curated JSON/YAML formats
- Sync command wrapper with preflight checks
- Optional interactive picker mode for manual workflows
- Shell completions and manpage generation
