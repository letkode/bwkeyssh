// Package ui handles everything the user sees and types: prompts, menus,
// user-facing errors and exit codes.
package ui

import (
	"errors"
	"fmt"
	"io"
)

// Exit codes returned by the command.
const (
	ExitOK          = 0
	ExitError       = 1
	ExitUsage       = 2
	ExitVaultLocked = 3
	ExitNoAgent     = 4
)

// UserError is an error meant to be shown to the user: a message in Spanish,
// an optional hint and the exit code it maps to (ExitError when zero).
type UserError struct {
	Msg  string
	Hint string
	Code int
	Err  error
}

func (e *UserError) Error() string {
	if e.Err != nil {
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

func (e *UserError) Unwrap() error { return e.Err }

// UsageError builds a UserError for wrong flags or arguments (exit code 2).
func UsageError(hint, format string, args ...any) *UserError {
	return &UserError{Msg: fmt.Sprintf(format, args...), Hint: hint, Code: ExitUsage}
}

// ExitCode maps an error to the process exit code.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var ue *UserError
	if errors.As(err, &ue) && ue.Code != 0 {
		return ue.Code
	}
	return ExitError
}

// PrintError writes err for the user, with its hint when it has one.
func PrintError(w io.Writer, err error) {
	if err == nil {
		return
	}
	_, _ = fmt.Fprintf(w, "Error: %s\n", err)
	var ue *UserError
	if errors.As(err, &ue) && ue.Hint != "" {
		_, _ = fmt.Fprintf(w, "Sugerencia: %s\n", ue.Hint)
	}
}
