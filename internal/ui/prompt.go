package ui

import (
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/huh"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"golang.org/x/term"
)

// Question describes a piece of data the user may be asked for.
type Question struct {
	// Title is what the user is asked, e.g. "Nombre de la llave".
	Title string
	// Flag is the flag that provides the same data without asking,
	// e.g. "--key". It is named in the error when nobody can answer.
	Flag string
	// Default is the initial value of a text question.
	Default string
	// Validate, when set, checks a text answer.
	Validate func(string) error
}

// ConfirmQuestion is a yes/no question.
type ConfirmQuestion struct {
	Question
	// Default is the answer preselected in the terminal.
	Default bool
	// Destructive confirmations are never answered by --yes.
	Destructive bool
}

// Option is one choice of a Select question.
type Option struct {
	Label string
	Value string
}

// Prompter asks the user for missing data.
type Prompter interface {
	// Interactive reports whether questions can be answered at all.
	Interactive() bool
	Text(q Question) (string, error)
	// Password reads a secret without echo. It returns bytes so that the
	// caller can wipe them with clear() after use; callers must never log it.
	Password(q Question) ([]byte, error)
	Confirm(q ConfirmQuestion) (bool, error)
	// Select shows a list that can be filtered by typing.
	Select(q Question, options []Option) (string, error)
}

// NewPrompter returns a prompter for the process streams. It only asks when
// noInput is false and both stdin and out are terminals; otherwise every
// question fails with a usage error naming its flag.
func NewPrompter(in, out *os.File, noInput, yes bool) Prompter {
	if noInput || !isTerminal(in) || !isTerminal(out) {
		return NoInput{Yes: yes}
	}
	return &terminal{in: in, out: out, yes: yes, readPassword: term.ReadPassword}
}

func isTerminal(f *os.File) bool {
	return f != nil && term.IsTerminal(int(f.Fd())) //nolint:gosec // file descriptors fit in an int
}

// NoInput answers no question: it is used without a terminal or with
// --no-input. Non-destructive confirmations are accepted when Yes is set.
type NoInput struct {
	Yes bool
}

// MissingError is the usage error returned when a question cannot be asked.
func MissingError(q Question) error {
	if q.Flag == "" {
		return UsageError(msg.T("prompt.run_the_command_in_a"), msg.T("prompt.a_required_value_is_missing"), q.Title)
	}
	return UsageError(fmt.Sprintf(msg.T("prompt.give_it_with_s"), q.Flag), msg.T("prompt.a_required_value_is_missing"), q.Title)
}

func (NoInput) Interactive() bool                   { return false }
func (NoInput) Text(q Question) (string, error)     { return "", MissingError(q) }
func (NoInput) Password(q Question) ([]byte, error) { return nil, MissingError(q) }
func (NoInput) Select(q Question, _ []Option) (string, error) {
	return "", MissingError(q)
}

func (n NoInput) Confirm(q ConfirmQuestion) (bool, error) {
	if n.Yes && !q.Destructive {
		return true, nil
	}
	if q.Flag == "" && !q.Destructive {
		q.Flag = "--yes"
	}
	return false, MissingError(q.Question)
}

// terminal asks with interactive forms. Forms are drawn on out so that
// stdout stays clean for --json.
type terminal struct {
	in, out *os.File
	yes     bool
	// readPassword reads a line without echo from a terminal fd.
	readPassword func(fd int) ([]byte, error)
}

func (t *terminal) Interactive() bool { return true }

func (t *terminal) run(field huh.Field) error {
	err := huh.NewForm(huh.NewGroup(field)).
		WithInput(t.in).
		WithOutput(t.out).
		WithShowHelp(false).
		Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return &UserError{Msg: msg.T("prompt.operation_cancelled"), Code: ExitError}
	}
	if err != nil {
		return fmt.Errorf("prompt %q: %w", field.GetKey(), err)
	}
	return nil
}

func (t *terminal) Text(q Question) (string, error) {
	value := q.Default
	field := huh.NewInput().Title(q.Title).Value(&value)
	if q.Validate != nil {
		field.Validate(q.Validate)
	}
	if err := t.run(field); err != nil {
		return "", err
	}
	return value, nil
}

// Password reads with x/term instead of a huh form: huh keeps the value in
// strings, which cannot be wiped.
func (t *terminal) Password(q Question) ([]byte, error) {
	if _, err := fmt.Fprintf(t.out, "%s: ", q.Title); err != nil {
		return nil, fmt.Errorf("prompt %q: %w", q.Title, err)
	}
	secret, err := t.readPassword(int(t.in.Fd())) //nolint:gosec // file descriptors fit in an int
	_, _ = fmt.Fprintln(t.out)
	if err != nil {
		clear(secret)
		return nil, fmt.Errorf("read %q: %w", q.Title, err)
	}
	return secret, nil
}

func (t *terminal) Confirm(q ConfirmQuestion) (bool, error) {
	if t.yes && !q.Destructive {
		return true, nil
	}
	value := q.Default
	field := huh.NewConfirm().Title(q.Title).Affirmative(msg.T("ui.yes")).Negative("No").Value(&value)
	if err := t.run(field); err != nil {
		return false, err
	}
	return value, nil
}

func (t *terminal) Select(q Question, options []Option) (string, error) {
	if len(options) == 0 {
		return "", &UserError{Msg: fmt.Sprintf(msg.T("prompt.there_are_no_options_for"), q.Title)}
	}
	opts := make([]huh.Option[string], len(options))
	for i, o := range options {
		opts[i] = huh.NewOption(o.Label, o.Value)
	}
	value := q.Default
	field := huh.NewSelect[string]().Title(q.Title).Options(opts...).Filtering(true).Value(&value)
	if err := t.run(field); err != nil {
		return "", err
	}
	return value, nil
}

// Compile-time interface checks.
var (
	_ Prompter = NoInput{}
	_ Prompter = (*terminal)(nil)
)
