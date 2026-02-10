package errors

import "fmt"

// Kind identifies the class of application error.
type Kind string

const (
	KindValidation  Kind = "VALIDATION_ERROR"
	KindConnection  Kind = "CONNECTION_ERROR"
	KindTimeout     Kind = "TIMEOUT_ERROR"
	KindAnkiConnect Kind = "ANKI_CONNECT_ERROR"
	KindNotFound    Kind = "NOT_FOUND"
	KindInternal    Kind = "INTERNAL_ERROR"
)

// AppError captures a typed failure with optional context.
type AppError struct {
	Kind    Kind
	Message string
	Cause   error
	Details map[string]any
}

// Error returns a readable error message.
func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

// Unwrap exposes the underlying cause.
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// New creates a typed application error.
func New(kind Kind, message string) *AppError {
	return &AppError{Kind: kind, Message: message}
}

// Wrap creates a typed application error around another error.
func Wrap(kind Kind, message string, cause error) *AppError {
	return &AppError{Kind: kind, Message: message, Cause: cause}
}

// ExitCode maps an error to CLI exit code.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	ae, ok := err.(*AppError)
	if !ok {
		return 1
	}
	switch ae.Kind {
	case KindValidation:
		return 2
	case KindConnection, KindTimeout:
		return 3
	case KindAnkiConnect:
		return 4
	case KindNotFound:
		return 5
	default:
		return 1
	}
}
