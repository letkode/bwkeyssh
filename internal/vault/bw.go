package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

// nodeOptions is the fix for bw failing intermittently under WSL (ETIMEDOUT,
// "Syncing failed", "error sending request"): Node's short connection
// timeout. See PLAN.md, section 10.1.
const nodeOptions = "--dns-result-order=ipv4first --no-network-family-autoselection"

// DefaultDelays are the waits before each retry of sync, create and edit:
// up to four retries.
var DefaultDelays = []time.Duration{3 * time.Second, 6 * time.Second, 9 * time.Second, 12 * time.Second}

// BW is a Vault backed by the bw CLI. bw runs as a child process, never
// through a shell. Secrets never travel in its arguments: BW_SESSION and the
// master password go in the child's environment, and item JSON (which holds
// the private key) goes through stdin.
type BW struct {
	// Path is the bw executable; "bw" when empty.
	Path string
	// Password asks the user for the master password. It is called only
	// when there is no valid session. The slice is wiped after use.
	Password func() ([]byte, error)
	// AppData is bw's data folder, which is what tells one account from
	// another. Empty means bw's own default.
	AppData string
	// Store caches the session between commands; nil disables the cache.
	Store SessionStore
	// Environ is the base environment of bw; os.Environ() when nil.
	Environ []string
	// Delays are the waits before each retry; DefaultDelays when nil.
	Delays []time.Duration
	// Sleep waits between retries; it honours ctx when nil.
	Sleep func(ctx context.Context, d time.Duration) error

	session string
}

var _ Vault = (*BW)(nil)

// CommandError is a failed bw call. It carries bw's error text and never
// its output or arguments beyond the subcommand.
type CommandError struct {
	Command string
	Output  string
	Err     error
}

func (e *CommandError) Error() string {
	if e.Output != "" {
		return fmt.Sprintf("bw %s: %s", e.Command, e.Output)
	}
	return fmt.Sprintf("bw %s: %v", e.Command, e.Err)
}

func (e *CommandError) Unwrap() error { return e.Err }

func (b *BW) bwPath() string {
	if b.Path == "" {
		return "bw"
	}
	return b.Path
}

func (b *BW) baseEnv() []string {
	env := b.Environ
	if env == nil {
		env = os.Environ()
	}
	out := make([]string, 0, len(env)+4)
	hasNode := false
	for _, kv := range env {
		switch {
		case strings.HasPrefix(kv, "BW_SESSION="), strings.HasPrefix(kv, "BW_NOINTERACTION="):
			continue // ours replaces them
		case b.AppData != "" && strings.HasPrefix(kv, "BITWARDENCLI_APPDATA_DIR="):
			continue
		case strings.HasPrefix(kv, "NODE_OPTIONS=") && len(kv) > len("NODE_OPTIONS="):
			hasNode = true
		}
		out = append(out, kv)
	}
	if !hasNode {
		out = append(out, "NODE_OPTIONS="+nodeOptions)
	}
	if b.AppData != "" {
		out = append(out, "BITWARDENCLI_APPDATA_DIR="+b.AppData)
	}
	// bw must never prompt on its own: every secret reaches it by env or stdin.
	return append(out, "BW_NOINTERACTION=true")
}

// run executes bw and returns its standard output. extraEnv entries are set
// for this call only.
func (b *BW) run(ctx context.Context, stdin []byte, extraEnv []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, b.bwPath(), args...) //nolint:gosec // the executable is the bw CLI; arguments never hold secrets
	cmd.Env = append(b.baseEnv(), extraEnv...)
	if b.session != "" {
		cmd.Env = append(cmd.Env, "BW_SESSION="+b.session)
	}
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		clear(stdout.Bytes())
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %w", ErrNotInstalled, err)
		}
		return nil, classify(&CommandError{Command: args[0], Output: trimOutput(stderr.String()), Err: err})
	}
	return stdout.Bytes(), nil
}

// trimOutput keeps the useful part of bw's stderr: Node's deprecation noise
// is dropped and the rest is cut to a readable length.
func trimOutput(s string) string {
	var kept []string
	for line := range strings.SplitSeq(s, "\n") {
		if strings.HasPrefix(line, "(node:") || strings.HasPrefix(line, "(Use `node") {
			continue
		}
		kept = append(kept, line)
	}
	s = strings.TrimSpace(strings.Join(kept, "\n"))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// classify wraps a CommandError with the sentinel that describes it.
func classify(ce *CommandError) error {
	text := strings.ToLower(ce.Output)
	switch {
	// bw 2026.11.1 answers a wrong password with a crypto error, older ones
	// with "Invalid master password".
	case strings.Contains(text, "invalid master password"), strings.Contains(text, "decryption operation failed"):
		return fmt.Errorf("%w: %w", ErrInvalidPassword, ce)
	case strings.Contains(text, "not logged in"):
		return fmt.Errorf("%w: %w", ErrNotLoggedIn, ce)
	case strings.Contains(text, "vault is locked"), strings.Contains(text, "session key is invalid"):
		return fmt.Errorf("%w: %w", ErrLocked, ce)
	case strings.Contains(text, "not found"):
		return fmt.Errorf("%w: %w", ErrNotFound, ce)
	}
	return ce
}

// retryable tells transient failures (network, timeouts) from answers that
// repeating cannot change.
func retryable(err error) bool {
	for _, permanent := range []error{ErrInvalidPassword, ErrNotLoggedIn, ErrLocked, ErrNotFound, ErrNotInstalled, context.Canceled, context.DeadlineExceeded} {
		if errors.Is(err, permanent) {
			return false
		}
	}
	return true
}

func (b *BW) wait(ctx context.Context, d time.Duration) error {
	if b.Sleep != nil {
		return b.Sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("wait to retry: %w", ctx.Err())
	case <-t.C:
		return nil
	}
}

// withRetry runs op, repeating it after each configured delay while it
// fails with a transient error.
func (b *BW) withRetry(ctx context.Context, op func() error) error {
	delays := b.Delays
	if delays == nil {
		delays = DefaultDelays
	}
	err := op()
	for _, d := range delays {
		if err == nil || !retryable(err) {
			return err
		}
		if werr := b.wait(ctx, d); werr != nil {
			return werr
		}
		err = op()
	}
	return err
}

type statusResponse struct {
	Status string `json:"status"`
}

// status asks bw for the vault state: "unauthenticated", "locked" or "unlocked".
func (b *BW) status(ctx context.Context) (string, error) {
	out, err := b.run(ctx, nil, nil, "status")
	if err != nil {
		return "", err
	}
	var st statusResponse
	if err := json.Unmarshal(out, &st); err != nil {
		return "", fmt.Errorf("bw status: unexpected output: %w", err)
	}
	return st.Status, nil
}

// validSession reports whether session unlocks the vault.
func (b *BW) validSession(ctx context.Context, session string) bool {
	prev := b.session
	b.session = session
	st, err := b.status(ctx)
	if err != nil || st != "unlocked" {
		b.session = prev
		return false
	}
	return true
}

// Unlock obtains a valid session: the one already in memory, BW_SESSION from
// the environment, the cached one, or a new one made with the master
// password. A session that fails "bw status" is dropped from the cache.
func (b *BW) Unlock(ctx context.Context) error {
	if b.session != "" && b.validSession(ctx, b.session) {
		return nil
	}
	b.session = ""
	if s := b.envSession(); s != "" && b.validSession(ctx, s) {
		return nil
	}
	if b.Store != nil {
		cached, err := b.Store.Load()
		if err == nil && cached != "" {
			if b.validSession(ctx, cached) {
				return nil
			}
			_ = b.Store.Clear()
		}
	}

	st, err := b.status(ctx)
	if err != nil {
		return err
	}
	if st == "unauthenticated" {
		return ErrNotLoggedIn
	}
	if b.Password == nil {
		return ErrLocked
	}
	password, err := b.Password()
	if err != nil {
		return fmt.Errorf("read master password: %w", err)
	}
	defer clear(password)
	if len(password) == 0 {
		// bw would fail with its own English message; this asks again.
		return ErrInvalidPassword
	}

	envName := buildinfo.EnvPrefix() + "BW_PASSWORD"
	out, err := b.run(ctx, nil, []string{envName + "=" + string(password)}, "unlock", "--passwordenv", envName, "--raw")
	if err != nil {
		return err
	}
	defer clear(out)
	session := strings.TrimSpace(string(out))
	if session == "" {
		return errors.New("bw unlock returned no session")
	}
	b.session = session
	if b.Store != nil {
		if err := b.Store.Save(session); err != nil {
			// The vault is unlocked; failing to cache only costs a password next time.
			return nil //nolint:nilerr // cache is an optimisation
		}
	}
	return nil
}

// envSession is the BW_SESSION exported by the user. It belongs to bw's
// default account, so another account ignores it.
func (b *BW) envSession() string {
	if b.AppData != "" {
		return ""
	}
	env := b.Environ
	if env == nil {
		env = os.Environ()
	}
	return envValue(env, "BW_SESSION")
}

func envValue(env []string, key string) string {
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, key+"="); ok {
			return v
		}
	}
	return ""
}

// Sync refreshes the local copy of the vault, retrying transient failures.
// After the last failure it returns ErrSyncFailed: the caller must stop
// without changing anything.
func (b *BW) Sync(ctx context.Context) error {
	err := b.withRetry(ctx, func() error {
		out, err := b.run(ctx, nil, nil, "sync")
		clear(out)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrLocked) || errors.Is(err, ErrNotLoggedIn) || ctx.Err() != nil {
			return err
		}
		return fmt.Errorf("%w: %w", ErrSyncFailed, err)
	}
	return nil
}

// bwItem holds the fields of a vault item that this command reads. privateKey
// is deliberately absent from the list view.
type bwItem struct {
	ID             string   `json:"id"`
	Type           int      `json:"type"`
	Name           string   `json:"name"`
	Notes          *string  `json:"notes"`
	OrganizationID *string  `json:"organizationId"`
	CollectionIDs  []string `json:"collectionIds"`
	SSHKey         *struct {
		PublicKey   string `json:"publicKey"`
		Fingerprint string `json:"keyFingerprint"`
	} `json:"sshKey"`
}

const itemTypeSSHKey = 5

func (r bwItem) item() Item {
	it := Item{ID: r.ID, Name: r.Name, CollectionIDs: r.CollectionIDs}
	if r.Notes != nil {
		it.Notes = *r.Notes
	}
	if r.OrganizationID != nil {
		it.OrganizationID = *r.OrganizationID
	}
	if r.SSHKey != nil {
		it.PublicKey = r.SSHKey.PublicKey
		it.Fingerprint = r.SSHKey.Fingerprint
	}
	return it
}

// ListSSHKeys returns the SSH key items inside scope, without private keys.
func (b *BW) ListSSHKeys(ctx context.Context, scope Scope) ([]Item, error) {
	out, err := b.run(ctx, nil, nil, "list", "items")
	if err != nil {
		return nil, err
	}
	defer clear(out) // the list also holds logins and notes
	var raw []bwItem
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, errors.New("bw list items: unexpected output")
	}
	var items []Item
	for _, r := range raw {
		if r.Type != itemTypeSSHKey {
			continue
		}
		if it := r.item(); scope.Matches(it) {
			items = append(items, it)
		}
	}
	return items, nil
}

// GetSSHKey returns one item including its private key.
func (b *BW) GetSSHKey(ctx context.Context, id string) (Item, error) {
	out, err := b.run(ctx, nil, nil, "get", "item", id)
	if err != nil {
		return Item{}, err
	}
	defer clear(out)
	var raw struct {
		bwItem
		SSHKey *struct {
			PrivateKey  string `json:"privateKey"`
			PublicKey   string `json:"publicKey"`
			Fingerprint string `json:"keyFingerprint"`
		} `json:"sshKey"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return Item{}, errors.New("bw get item: unexpected output")
	}
	if raw.Type != itemTypeSSHKey || raw.SSHKey == nil {
		return Item{}, fmt.Errorf("%w: item %s is not an SSH key", ErrNotFound, id)
	}
	it := raw.item()
	it.PublicKey, it.Fingerprint = raw.SSHKey.PublicKey, raw.SSHKey.Fingerprint
	it.PrivateKey = []byte(raw.SSHKey.PrivateKey)
	return it, nil
}

// CreateSSHKey creates an SSH key item: bw get template item, fill it in,
// bw encode, bw create item. The JSON goes through stdin, so the private
// key never appears in a process's arguments.
func (b *BW) CreateSSHKey(ctx context.Context, n NewItem) (Item, error) {
	tmpl, err := b.run(ctx, nil, nil, "get", "template", "item")
	if err != nil {
		return Item{}, err
	}
	var doc map[string]any
	err = json.Unmarshal(tmpl, &doc)
	clear(tmpl)
	if err != nil {
		return Item{}, errors.New("bw get template item: unexpected output")
	}
	doc["type"] = itemTypeSSHKey
	doc["name"] = n.Name
	doc["notes"] = n.Notes
	for _, k := range []string{"login", "card", "identity", "secureNote"} {
		doc[k] = nil
	}
	doc["sshKey"] = map[string]any{
		"privateKey":     string(n.PrivateKey),
		"publicKey":      n.PublicKey,
		"keyFingerprint": n.Fingerprint,
	}
	doc["organizationId"] = nil
	doc["collectionIds"] = []string{}
	if n.OrganizationID != "" {
		doc["organizationId"] = n.OrganizationID
		doc["collectionIds"] = n.CollectionIDs
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		return Item{}, fmt.Errorf("encode item: %w", err)
	}
	defer clear(payload)

	var created []byte
	err = b.withRetry(ctx, func() error {
		encoded, err := b.run(ctx, payload, nil, "encode")
		if err != nil {
			return err
		}
		defer clear(encoded)
		created, err = b.run(ctx, bytes.TrimSpace(encoded), nil, "create", "item")
		return err
	})
	if err != nil {
		return Item{}, err
	}
	defer clear(created)
	var raw bwItem
	if err := json.Unmarshal(created, &raw); err != nil {
		return Item{}, errors.New("bw create item: unexpected output")
	}
	return raw.item(), nil
}

// UpdateNotes replaces the notes of an item, keeping every other field.
func (b *BW) UpdateNotes(ctx context.Context, id, notes string) error {
	current, err := b.run(ctx, nil, nil, "get", "item", id)
	if err != nil {
		return err
	}
	var doc map[string]any
	err = json.Unmarshal(current, &doc)
	clear(current)
	if err != nil {
		return errors.New("bw get item: unexpected output")
	}
	doc["notes"] = notes
	payload, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("encode item: %w", err)
	}
	defer clear(payload)
	return b.withRetry(ctx, func() error {
		encoded, err := b.run(ctx, payload, nil, "encode")
		if err != nil {
			return err
		}
		defer clear(encoded)
		out, err := b.run(ctx, bytes.TrimSpace(encoded), nil, "edit", "item", id)
		clear(out)
		return err
	})
}

// resolve finds the reference whose ID or name matches (names ignore case).
func resolve(list []Ref, nameOrID, what string) (string, error) {
	var found []string
	for _, r := range list {
		if r.ID == nameOrID {
			return r.ID, nil
		}
		if strings.EqualFold(r.Name, nameOrID) {
			found = append(found, r.ID)
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("%w: %s %q", ErrNotFound, what, nameOrID)
	case 1:
		return found[0], nil
	default:
		return "", fmt.Errorf("%s %q is ambiguous (%d matches): use its ID", what, nameOrID, len(found))
	}
}

func (b *BW) listRefs(ctx context.Context, args ...string) ([]Ref, error) {
	out, err := b.run(ctx, nil, nil, args...)
	if err != nil {
		return nil, err
	}
	defer clear(out)
	var refs []Ref
	if err := json.Unmarshal(out, &refs); err != nil {
		return nil, fmt.Errorf("bw %s: unexpected output", args[0])
	}
	return refs, nil
}

// ListOrganizations returns the organizations of the account.
func (b *BW) ListOrganizations(ctx context.Context) ([]Ref, error) {
	return b.listRefs(ctx, "list", "organizations")
}

// ListCollections returns the collections of an organization.
func (b *BW) ListCollections(ctx context.Context, organizationID string) ([]Ref, error) {
	return b.listRefs(ctx, "list", "org-collections", "--organizationid", organizationID)
}

// ResolveOrganization turns an organization name or ID into its ID.
func (b *BW) ResolveOrganization(ctx context.Context, nameOrID string) (string, error) {
	refs, err := b.ListOrganizations(ctx)
	if err != nil {
		return "", err
	}
	return resolve(refs, nameOrID, "organization")
}

// ResolveCollection turns a collection name or ID into its ID.
func (b *BW) ResolveCollection(ctx context.Context, organizationID, nameOrID string) (string, error) {
	refs, err := b.ListCollections(ctx, organizationID)
	if err != nil {
		return "", err
	}
	return resolve(refs, nameOrID, "collection")
}

// Lock locks the vault with bw and forgets the cached session.
func (b *BW) Lock(ctx context.Context) error {
	var storeErr error
	if b.Store != nil {
		storeErr = b.Store.Clear()
	}
	_, err := b.run(ctx, nil, nil, "lock")
	b.session = ""
	if err != nil {
		return err
	}
	return storeErr
}
