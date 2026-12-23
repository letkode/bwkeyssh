// Package ui handles everything the user sees and types: prompts, menus,
// user-facing errors and exit codes.
package ui

import (
	"errors"
	"fmt"
	"io"

	"go.letkode.cl/bwkeyssh/internal/msg"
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

// SilentExit ends the process with Code without printing anything: the
// command already said what there was to say (a program it ran failed).
type SilentExit struct{ Code int }

func (e *SilentExit) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

// UsageError builds a UserError for wrong flags or arguments (exit code 2).
func UsageError(hint, format string, args ...any) *UserError {
	return &UserError{Msg: fmt.Sprintf(format, args...), Hint: hint, Code: ExitUsage}
}

// ExitCode maps an error to the process exit code.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var se *SilentExit
	if errors.As(err, &se) {
		return se.Code
	}
	var ue *UserError
	if errors.As(err, &ue) && ue.Code != 0 {
		return ue.Code
	}
	return ExitError
}

// PrintError writes err for the user: the message and, when there is one,
// the hint. The technical cause wrapped inside a UserError is left out; use
// PrintErrorVerbose to see it.
func PrintError(w io.Writer, err error) {
	printError(w, err, false)
}

// PrintErrorVerbose is PrintError plus the technical cause of a UserError.
func PrintErrorVerbose(w io.Writer, err error) {
	printError(w, err, true)
}

func printError(w io.Writer, err error, verbose bool) {
	var se *SilentExit
	if err == nil || errors.As(err, &se) {
		return
	}
	var ue *UserError
	if !errors.As(err, &ue) {
		_, _ = fmt.Fprintf(w, msg.T("ui.error_label"), err)
		return
	}
	_, _ = fmt.Fprintf(w, msg.T("ui.error_label"), ue.Msg)
	if verbose && ue.Err != nil {
		_, _ = fmt.Fprintf(w, msg.T("ui.detail_label"), ue.Err)
	}
	if ue.Hint != "" {
		_, _ = fmt.Fprintf(w, msg.T("ui.hint_label"), ue.Hint)
	}
}
