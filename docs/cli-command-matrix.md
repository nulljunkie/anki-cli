# CLI Command and Flag Matrix

This document defines the command contracts for `anki-cli` v1.

## Global Flags

- `--json`: return JSON envelope output
- `--timeout <duration>`: request timeout (default `10s`)
- `--quiet`: suppress non-error text output
- `--verbose`: add diagnostic details
- `--no-color`: disable ANSI color output
- `--yes`: skip confirmation prompts for destructive actions
- `--dry-run`: print intended mutation payload without executing

## health

### `anki-cli ping`

- Purpose: check if AnkiConnect is reachable and responsive.
- Flags: none
- Success output:
  - text: `AnkiConnect reachable (version: 6)`
  - json: `{ok,data:{version:number}}`

### `anki-cli version`

- Purpose: print CLI build version and AnkiConnect version.
- Flags: `--cli-only`

## config

### `anki-cli config show`

- Purpose: print effective configuration and source precedence.
- Flags: `--show-source`

## deck

### `anki-cli deck list`

- Flags: `--match <glob|regex>`, `--limit <n>`, `--offset <n>`

### `anki-cli deck create <name>`

- Args: `name` required

### `anki-cli deck rename <from> <to>`

- Args: `from`, `to` required

### `anki-cli deck delete <name>`

- Flags:
  - `--cards-too` (delete cards in deck)
  - `--yes`

### `anki-cli deck stats <name>`

- Args: `name` required

## note

### `anki-cli note add`

- Required flags:
  - `--deck <name>`
  - `--model <name>`
  - `--field <Name=Value>` (repeatable)
- Optional flags:
  - `--tag <name>` (repeatable)
  - `--allow-duplicate`

### `anki-cli note add-bulk`

- Required one-of:
  - `--file <path>`
  - `--stdin`
- Input format: JSON array of add-note payloads.

### `anki-cli note get <id>`

- Args: single numeric note ID

### `anki-cli note find`

- Required: `--query '<anki query>'`
- Optional: `--limit`, `--offset`

### `anki-cli note update <id>`

- Required:
  - note ID argument
  - at least one `--field <Name=Value>`

### `anki-cli note delete <id...>`

- Args: one or more IDs or `--notes 1,2,3`
- Flags: `--yes`

### `anki-cli note move <id...>`

- Required:
  - note/card identifiers (implementation chooses one canonical form)
  - `--deck <target deck>`

## model

### `anki-cli model list`

- Flags: `--with-ids`

### `anki-cli model get <name>`

- Flags: `--include css,fields,templates`

### `anki-cli model create`

- Required:
  - `--name <model name>`
  - `--field <field name>` (repeatable)
  - `--template-file <path>` (JSON)
- Optional:
  - `--css-file <path>`

### `anki-cli model update <name>`

- Optional updates:
  - `--css-file <path>`
  - `--template-file <path>`
  - `--add-field <name>`
  - `--rename-field <old=new>`

### `anki-cli model delete <name>`

- Flags: `--yes`

## card

### `anki-cli card list`

- Required: `--query '<anki query>'`
- Optional: `--limit`, `--offset`

### `anki-cli card get <id>`

- Args: single card ID

### `anki-cli card suspend <id...>`
### `anki-cli card unsuspend <id...>`
### `anki-cli card bury <id...>`
### `anki-cli card unbury <id...>`

- Args: one or more card IDs

### `anki-cli card answer <id>`

- Required:
  - `--ease <1|2|3|4>`
- Optional:
  - `--time-ms <int>`

## tag

### `anki-cli tag list`

- Flags: `--match <regex>`

### `anki-cli tag add`
### `anki-cli tag remove`

- Required:
  - `--notes <csv IDs>`
  - `--tag <name>` (repeatable)

### `anki-cli tag rename <old> <new>`

- Args: old/new tag names

## media

### `anki-cli media list`

- Optional: `--pattern <glob>`

### `anki-cli media add <file>`

- Args: local file path
- Optional: `--name <media name override>`

### `anki-cli media get <name>`

- Required: `--out <path>`

### `anki-cli media delete <name...>`

- Args: one or more media filenames
- Flags: `--yes`

## Validation Summary

- Numeric IDs must be positive 64-bit integers.
- `--field` must match `Key=Value` with non-empty key.
- Destructive commands require confirmation unless `--yes`.
- Unknown model fields should fail fast before request submission.
