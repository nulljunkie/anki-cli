# Go Package Contracts

This document defines package boundaries and core interfaces for `anki-cli`.

## Package Layout

```text
cmd/anki-cli/main.go
internal/cli/
internal/app/
internal/ankiconnect/
internal/domain/
internal/config/
internal/output/
internal/errors/
```

## Core Interfaces

```go
package ankiconnect

import "context"

type Client interface {
    Invoke(ctx context.Context, action string, params any, out any) error
    Version(ctx context.Context) (int, error)
}
```

```go
package app

import "context"

type DeckService interface {
    List(ctx context.Context, in ListDecksInput) (ListDecksOutput, error)
    Create(ctx context.Context, in CreateDeckInput) error
    Rename(ctx context.Context, in RenameDeckInput) error
    Delete(ctx context.Context, in DeleteDeckInput) error
    Stats(ctx context.Context, in DeckStatsInput) (DeckStatsOutput, error)
}

type NoteService interface {
    Add(ctx context.Context, in AddNoteInput) (AddNoteOutput, error)
    AddBulk(ctx context.Context, in AddBulkNotesInput) (AddBulkNotesOutput, error)
    Get(ctx context.Context, in GetNoteInput) (GetNoteOutput, error)
    Find(ctx context.Context, in FindNotesInput) (FindNotesOutput, error)
    Update(ctx context.Context, in UpdateNoteInput) error
    Delete(ctx context.Context, in DeleteNotesInput) error
    Move(ctx context.Context, in MoveNotesInput) error
}

type ModelService interface {
    List(ctx context.Context, in ListModelsInput) (ListModelsOutput, error)
    Get(ctx context.Context, in GetModelInput) (GetModelOutput, error)
    Create(ctx context.Context, in CreateModelInput) error
    Update(ctx context.Context, in UpdateModelInput) error
    Delete(ctx context.Context, in DeleteModelInput) error
}

type CardService interface {
    List(ctx context.Context, in ListCardsInput) (ListCardsOutput, error)
    Get(ctx context.Context, in GetCardInput) (GetCardOutput, error)
    Suspend(ctx context.Context, in CardIDsInput) error
    Unsuspend(ctx context.Context, in CardIDsInput) error
    Bury(ctx context.Context, in CardIDsInput) error
    Unbury(ctx context.Context, in CardIDsInput) error
    Answer(ctx context.Context, in AnswerCardInput) error
}

type TagService interface {
    List(ctx context.Context, in ListTagsInput) (ListTagsOutput, error)
    Add(ctx context.Context, in ModifyTagsInput) error
    Remove(ctx context.Context, in ModifyTagsInput) error
    Rename(ctx context.Context, in RenameTagInput) error
}

type MediaService interface {
    List(ctx context.Context, in ListMediaInput) (ListMediaOutput, error)
    Add(ctx context.Context, in AddMediaInput) (AddMediaOutput, error)
    Get(ctx context.Context, in GetMediaInput) (GetMediaOutput, error)
    Delete(ctx context.Context, in DeleteMediaInput) error
}
```

## Domain Types (Examples)

```go
package domain

type NoteID int64
type CardID int64

type Note struct {
    ID     NoteID
    Model  string
    Fields map[string]string
    Tags   []string
}

type Deck struct {
    Name string
}

type Model struct {
    Name      string
    Fields    []string
    CSS       string
    Templates []Template
}

type Template struct {
    Name  string
    Front string
    Back  string
}
```

## AnkiConnect Request/Response Types

```go
package ankiconnect

type Request struct {
    Action  string `json:"action"`
    Version int    `json:"version"`
    Params  any    `json:"params,omitempty"`
}

type Response[T any] struct {
    Result T      `json:"result"`
    Error  *string `json:"error"`
}
```

## Output Contracts

```go
package output

type Envelope struct {
    OK    bool      `json:"ok"`
    Data  any       `json:"data,omitempty"`
    Error *ErrBody  `json:"error,omitempty"`
    Meta  *MetaBody `json:"meta,omitempty"`
}

type ErrBody struct {
    Code    string         `json:"code"`
    Message string         `json:"message"`
    Details map[string]any `json:"details,omitempty"`
}

type MetaBody struct {
    Command    string `json:"command"`
    DurationMS int64  `json:"duration_ms"`
}
```

## Error Contracts

```go
package errors

type Kind string

const (
    KindValidation   Kind = "VALIDATION_ERROR"
    KindConnection   Kind = "CONNECTION_ERROR"
    KindTimeout      Kind = "TIMEOUT_ERROR"
    KindAnkiConnect  Kind = "ANKI_CONNECT_ERROR"
    KindNotFound     Kind = "NOT_FOUND"
    KindInternal     Kind = "INTERNAL_ERROR"
)

type AppError struct {
    Kind    Kind
    Message string
    Cause   error
    Details map[string]any
}
```

Exit-code mapping:

- `VALIDATION_ERROR` -> `2`
- `CONNECTION_ERROR` / `TIMEOUT_ERROR` -> `3`
- `ANKI_CONNECT_ERROR` -> `4`
- `NOT_FOUND` -> `5`
- `INTERNAL_ERROR` -> `1`

## CLI Command Handler Pattern

Each command handler should:

1. Parse args/flags into input DTO.
2. Validate input DTO.
3. Call one service method.
4. Render output through output package.

No command should contain AnkiConnect HTTP logic directly.
