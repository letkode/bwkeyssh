// Package vault talks to a Bitwarden vault: the Vault interface, an
// implementation on top of the bw CLI, the in-memory session cache and, in
// vault/fake, an in-memory implementation for tests.
package vault

import (
	"context"
	"errors"
	"strings"
)

// Scope selects which SSH keys are listed.
type Scope struct {
	// Kind is ScopePersonal, ScopeOrg or ScopeAll.
	Kind string
	// OrganizationID narrows ScopeOrg and ScopeAll to one organization.
	OrganizationID string
}

// Scope kinds, matching bitwarden.scope in the configuration.
const (
	ScopePersonal = "personal"
	ScopeOrg      = "org"
	ScopeAll      = "all"
)

// Item is an SSH key item of the vault (Bitwarden item type 5).
type Item struct {
	ID             string
	Name           string
	Notes          string
	OrganizationID string // empty for personal items
	CollectionIDs  []string
	PublicKey      string
	Fingerprint    string
	// PrivateKey is only filled by GetSSHKey. The caller must clear() it.
	PrivateKey []byte
}

// NewItem describes an SSH key item to create.
type NewItem struct {
	Name           string
	Notes          string
	PrivateKey     []byte // OpenSSH format, without passphrase
	PublicKey      string
	Fingerprint    string
	OrganizationID string
	CollectionIDs  []string
}

// Ref is a named object of the vault: an organization or a collection.
type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Vault is the Bitwarden operations the command needs.
type Vault interface {
	// Unlock makes the vault usable, asking for the master password only
	// when no valid session exists.
	Unlock(ctx context.Context) error
	// Sync refreshes the local copy. Without a successful Sync the list of
	// existing keys cannot be trusted, so callers must stop if it fails.
	Sync(ctx context.Context) error
	ListSSHKeys(ctx context.Context, scope Scope) ([]Item, error)
	GetSSHKey(ctx context.Context, id string) (Item, error)
	CreateSSHKey(ctx context.Context, item NewItem) (Item, error)
	UpdateNotes(ctx context.Context, id, notes string) error
	// ResolveOrganization turns an organization name or ID into its ID.
	ResolveOrganization(ctx context.Context, nameOrID string) (string, error)
	// ResolveCollection turns a collection name or ID into its ID.
	ResolveCollection(ctx context.Context, organizationID, nameOrID string) (string, error)
	ListOrganizations(ctx context.Context) ([]Ref, error)
	ListCollections(ctx context.Context, organizationID string) ([]Ref, error)
	// Lock locks the vault and forgets the cached session.
	Lock(ctx context.Context) error
}

// Errors the callers map to exit codes and messages.
var (
	// ErrNotInstalled means the bw executable was not found.
	ErrNotInstalled = errors.New("bw is not installed")
	// ErrNotLoggedIn means bw has no account (needs "bw login").
	ErrNotLoggedIn = errors.New("bw is not logged in")
	// ErrLocked means the vault is locked and no password can be asked.
	ErrLocked = errors.New("vault is locked")
	// ErrInvalidPassword means the master password was rejected.
	ErrInvalidPassword = errors.New("invalid master password")
	// ErrSyncFailed means sync failed after every retry.
	ErrSyncFailed = errors.New("sync failed")
	// ErrNotFound means an item, organization or collection does not exist.
	ErrNotFound = errors.New("not found")
)

// DisplayName returns an item name without the configured prefix.
func DisplayName(name, prefix string) string {
	if prefix != "" {
		if rest, ok := strings.CutPrefix(name, prefix); ok && rest != "" {
			return rest
		}
	}
	return name
}

// Matches reports whether an item belongs to the scope.
func (s Scope) Matches(it Item) bool {
	switch s.Kind {
	case ScopeOrg:
		if it.OrganizationID == "" {
			return false
		}
		return s.OrganizationID == "" || it.OrganizationID == s.OrganizationID
	case ScopeAll:
		return s.OrganizationID == "" || it.OrganizationID == "" || it.OrganizationID == s.OrganizationID
	default:
		return it.OrganizationID == ""
	}
}
