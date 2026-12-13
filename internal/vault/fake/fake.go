// Package fake is an in-memory vault.Vault for tests of the commands.
package fake

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/letkode/bwkeyssh/internal/vault"
)

// Vault keeps its items in memory and records what was called. Items on the
// server (Remote) only reach the local copy (Items) after a Sync, like bw.
type Vault struct {
	// Items is the local copy, what ListSSHKeys sees.
	Items []vault.Item
	// Remote items appear in Items after a successful Sync.
	Remote []vault.Item
	// Organizations maps organization name to ID.
	Organizations map[string]string
	// Collections maps organization ID, then collection name, to ID.
	Collections map[string]map[string]string

	// FailSyncOnCall makes only the Nth Sync (1-based) fail; 0 disables it.
	FailSyncOnCall int

	// Errors to return from the matching call.
	UnlockErr, SyncErr, CreateErr, UpdateErr, LockErr error

	// Calls lists the called methods in order ("Sync", "Create:<name>", ...).
	Calls []string
	// Created holds every NewItem passed to CreateSSHKey.
	Created []vault.NewItem

	nextID    int
	syncCalls int
}

var _ vault.Vault = (*Vault)(nil)

func (v *Vault) record(call string) { v.Calls = append(v.Calls, call) }

// Called reports how many times a call was made, by prefix.
func (v *Vault) Called(prefix string) int {
	n := 0
	for _, c := range v.Calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// Unlock implements vault.Vault.
func (v *Vault) Unlock(context.Context) error {
	v.record("Unlock")
	return v.UnlockErr
}

// Sync implements vault.Vault.
func (v *Vault) Sync(context.Context) error {
	v.record("Sync")
	v.syncCalls++
	if v.SyncErr != nil || (v.FailSyncOnCall > 0 && v.syncCalls == v.FailSyncOnCall) {
		if v.SyncErr == nil {
			return fmt.Errorf("%w: network down", vault.ErrSyncFailed)
		}
		return fmt.Errorf("%w: %w", vault.ErrSyncFailed, v.SyncErr)
	}
	v.Items = append(v.Items, v.Remote...)
	v.Remote = nil
	return nil
}

// ListSSHKeys implements vault.Vault; private keys are not returned.
func (v *Vault) ListSSHKeys(_ context.Context, scope vault.Scope) ([]vault.Item, error) {
	v.record("List")
	var out []vault.Item
	for _, it := range v.Items {
		if scope.Matches(it) {
			it.PrivateKey = nil
			out = append(out, it)
		}
	}
	return out, nil
}

// GetSSHKey implements vault.Vault.
func (v *Vault) GetSSHKey(_ context.Context, id string) (vault.Item, error) {
	v.record("Get:" + id)
	for _, it := range v.Items {
		if it.ID == id {
			it.PrivateKey = append([]byte(nil), it.PrivateKey...)
			return it, nil
		}
	}
	return vault.Item{}, fmt.Errorf("%w: item %s", vault.ErrNotFound, id)
}

// CreateSSHKey implements vault.Vault.
func (v *Vault) CreateSSHKey(_ context.Context, n vault.NewItem) (vault.Item, error) {
	v.record("Create:" + n.Name)
	if v.CreateErr != nil {
		return vault.Item{}, v.CreateErr
	}
	v.nextID++
	it := vault.Item{
		ID: fmt.Sprintf("fake-%d", v.nextID), Name: n.Name, Notes: n.Notes,
		OrganizationID: n.OrganizationID, CollectionIDs: n.CollectionIDs,
		PublicKey: n.PublicKey, Fingerprint: n.Fingerprint,
		PrivateKey: append([]byte(nil), n.PrivateKey...),
	}
	v.Items = append(v.Items, it)
	n.PrivateKey = append([]byte(nil), n.PrivateKey...)
	v.Created = append(v.Created, n)
	it.PrivateKey = nil
	return it, nil
}

// UpdateNotes implements vault.Vault.
func (v *Vault) UpdateNotes(_ context.Context, id, notes string) error {
	v.record("UpdateNotes:" + id)
	if v.UpdateErr != nil {
		return v.UpdateErr
	}
	for i := range v.Items {
		if v.Items[i].ID == id {
			v.Items[i].Notes = notes
			return nil
		}
	}
	return fmt.Errorf("%w: item %s", vault.ErrNotFound, id)
}

// ResolveOrganization implements vault.Vault.
func (v *Vault) ResolveOrganization(_ context.Context, nameOrID string) (string, error) {
	for name, id := range v.Organizations {
		if id == nameOrID || strings.EqualFold(name, nameOrID) {
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: organization %q", vault.ErrNotFound, nameOrID)
}

// ResolveCollection implements vault.Vault.
func (v *Vault) ResolveCollection(_ context.Context, organizationID, nameOrID string) (string, error) {
	for name, id := range v.Collections[organizationID] {
		if id == nameOrID || strings.EqualFold(name, nameOrID) {
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: collection %q", vault.ErrNotFound, nameOrID)
}

// ListOrganizations implements vault.Vault.
func (v *Vault) ListOrganizations(context.Context) ([]vault.Ref, error) {
	return refs(v.Organizations), nil
}

// ListCollections implements vault.Vault.
func (v *Vault) ListCollections(_ context.Context, organizationID string) ([]vault.Ref, error) {
	return refs(v.Collections[organizationID]), nil
}

// refs turns a name-to-ID map into a list sorted by name.
func refs(byName map[string]string) []vault.Ref {
	out := make([]vault.Ref, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, vault.Ref{ID: byName[name], Name: name})
	}
	return out
}

// Lock implements vault.Vault.
func (v *Vault) Lock(context.Context) error {
	v.record("Lock")
	return v.LockErr
}
