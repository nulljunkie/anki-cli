# JSON Output Contract

All commands support `--json` and return a stable envelope.

## Success Shape

```json
{
  "ok": true,
  "data": {},
  "meta": {
    "command": "deck list",
    "duration_ms": 7
  }
}
```

Notes:

- `meta` is optional in current implementation.
- `data` is command-specific and always present on success.

## Error Shape

```json
{
  "ok": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "--query is required",
    "details": {}
  }
}
```

## Error Codes

- `VALIDATION_ERROR`
- `CONNECTION_ERROR`
- `TIMEOUT_ERROR`
- `ANKI_CONNECT_ERROR`
- `NOT_FOUND`
- `INTERNAL_ERROR`

## Example Outputs

### `deck list --json`

```json
{
  "ok": true,
  "data": {
    "decks": ["Default", "Spanish"]
  }
}
```

### `note add --json`

```json
{
  "ok": true,
  "data": {
    "note_id": 123456789
  }
}
```
