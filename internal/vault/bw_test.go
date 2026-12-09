package vault

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var fakeBWPath string

// TestMain compiles the fake bw once for every test of the package.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakebw-")
	if err != nil {
		panic(err)
	}
	fakeBWPath = filepath.Join(dir, "fakebw")
	if runtime.GOOS == "windows" {
		fakeBWPath += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", fakeBWPath, "./testdata/fakebw").CombinedOutput(); err != nil {
		panic("cannot build fakebw: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type fakeState struct {
	LoggedIn bool             `json:"loggedIn"`
	Password string           `json:"password"`
	Session  string           `json:"session"`
	Items    []map[string]any `json:"items"`
	Remote   []map[string]any `json:"remote"`
	Orgs     []map[string]any `json:"orgs"`
	Colls    []map[string]any `json:"collections"`
	Calls    map[string]int   `json:"calls"`
	Log      []struct {
		Args       []string `json:"args"`
		HasSession bool     `json:"hasSession"`
		Session    string   `json:"session"`
		NodeOpts   string   `json:"nodeOptions"`
		StdinBytes int      `json:"stdinBytes"`
	} `json:"log"`
}

const testPrivateKey = "-----BEGIN OPENSSH PRIVATE KEY-----\nSECRET-KEY-MATERIAL\n-----END OPENSSH PRIVATE KEY-----\n"

func sshItem(id, name, org, fingerprint string) map[string]any {
	var orgID any
	if org != "" {
		orgID = org
	}
	return map[string]any{
		"id": id, "type": 5, "name": name, "notes": "n-" + id, "organizationId": orgID, "collectionIds": []string{},
		"sshKey": map[string]any{"privateKey": testPrivateKey, "publicKey": "ssh-ed25519 AAAA" + id, "keyFingerprint": fingerprint},
	}
}

func defaultState() fakeState {
	return fakeState{
		LoggedIn: true, Password: "correct", Session: "session-abc",
		Items: []map[string]any{
			sshItem("p1", "SSH - personal-a", "", "SHA256:a"),
			sshItem("o1", "SSH - org-b", "org-1", "SHA256:b"),
			{"id": "l1", "type": 1, "name": "a login", "login": map[string]any{"password": "hunter2"}},
		},
		Remote: []map[string]any{sshItem("p2", "SSH - remote-c", "", "SHA256:c")},
		Orgs:   []map[string]any{{"id": "org-1", "name": "Acme"}, {"id": "org-2", "name": "Other"}},
		Colls: []map[string]any{
			{"id": "col-1", "name": "Servers", "organizationId": "org-1"},
			{"id": "col-2", "name": "Servers", "organizationId": "org-2"},
		},
	}
}

type harness struct {
	t     *testing.T
	state string
	bw    *BW
	// slept records the retry waits instead of waiting.
	slept []time.Duration
	// asked counts password prompts.
	asked int
}

func newHarness(t *testing.T, st fakeState, fail string) *harness {
	t.Helper()
	h := &harness{t: t, state: filepath.Join(t.TempDir(), "state.json")}
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.state, data, 0o600); err != nil {
		t.Fatal(err)
	}
	env := []string{"FAKEBW_STATE=" + h.state, "PATH=" + os.Getenv("PATH")}
	if fail != "" {
		env = append(env, "FAKEBW_FAIL="+fail)
	}
	h.bw = &BW{
		Path:    fakeBWPath,
		Environ: env,
		Password: func() ([]byte, error) {
			h.asked++
			return []byte("correct"), nil
		},
		Sleep: func(_ context.Context, d time.Duration) error {
			h.slept = append(h.slept, d)
			return nil
		},
	}
	return h
}

func (h *harness) read() fakeState {
	h.t.Helper()
	data, err := os.ReadFile(h.state)
	if err != nil {
		h.t.Fatal(err)
	}
	var st fakeState
	if err := json.Unmarshal(data, &st); err != nil {
		h.t.Fatal(err)
	}
	return st
}

// unlockedHarness returns a harness whose vault is already unlocked.
func unlockedHarness(t *testing.T, fail string) *harness {
	t.Helper()
	h := newHarness(t, defaultState(), fail)
	if err := h.bw.Unlock(context.Background()); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestUnlock(t *testing.T) {
	ctx := context.Background()

	t.Run("asks for the password and caches the session", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Store = FileStore{Dir: filepath.Join(t.TempDir(), "cache")}
		if err := h.bw.Unlock(ctx); err != nil {
			t.Fatal(err)
		}
		if h.asked != 1 {
			t.Fatalf("password asked %d times, want 1", h.asked)
		}
		if got, _ := h.bw.Store.Load(); got != "session-abc" {
			t.Fatalf("cached session = %q", got)
		}

		// A second process reuses the cache without asking.
		second := &BW{Path: fakeBWPath, Environ: h.bw.Environ, Store: h.bw.Store}
		if err := second.Unlock(ctx); err != nil {
			t.Fatalf("cached session was not used: %v", err)
		}
	})

	t.Run("an invalid cached session is dropped and the password asked", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Store = FileStore{Dir: filepath.Join(t.TempDir(), "cache")}
		if err := h.bw.Store.Save("stale-session"); err != nil {
			t.Fatal(err)
		}
		if err := h.bw.Unlock(ctx); err != nil {
			t.Fatal(err)
		}
		if h.asked != 1 {
			t.Fatalf("password asked %d times, want 1", h.asked)
		}
		if got, _ := h.bw.Store.Load(); got != "session-abc" {
			t.Fatalf("cache holds %q, want the new session", got)
		}
	})

	t.Run("cache disabled asks every time", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		for range 2 {
			h.bw.session = ""
			if err := h.bw.Unlock(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if h.asked != 2 {
			t.Fatalf("password asked %d times, want 2", h.asked)
		}
	})

	t.Run("BW_SESSION from the environment is used", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Environ = append(h.bw.Environ, "BW_SESSION=session-abc")
		if err := h.bw.Unlock(ctx); err != nil {
			t.Fatal(err)
		}
		if h.asked != 0 {
			t.Fatalf("password asked %d times, want 0", h.asked)
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Password = func() ([]byte, error) { return []byte("nope"), nil }
		if err := h.bw.Unlock(ctx); !errors.Is(err, ErrInvalidPassword) {
			t.Fatalf("err = %v, want ErrInvalidPassword", err)
		}
	})

	t.Run("not logged in", func(t *testing.T) {
		st := defaultState()
		st.LoggedIn = false
		h := newHarness(t, st, "")
		if err := h.bw.Unlock(ctx); !errors.Is(err, ErrNotLoggedIn) {
			t.Fatalf("err = %v, want ErrNotLoggedIn", err)
		}
		if h.asked != 0 {
			t.Fatal("must not ask for a password without an account")
		}
	})

	t.Run("locked and no way to ask", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Password = nil
		if err := h.bw.Unlock(ctx); !errors.Is(err, ErrLocked) {
			t.Fatalf("err = %v, want ErrLocked", err)
		}
	})

	t.Run("bw is not installed", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Path = filepath.Join(t.TempDir(), "no-such-bw")
		if err := h.bw.Unlock(ctx); !errors.Is(err, ErrNotInstalled) {
			t.Fatalf("err = %v, want ErrNotInstalled", err)
		}
	})
}

func TestSecretsNeverInArguments(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, defaultState(), "")
	if err := h.bw.Unlock(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := h.bw.CreateSSHKey(ctx, NewItem{Name: "SSH - new", PrivateKey: []byte(testPrivateKey), PublicKey: "ssh-ed25519 AAAA", Fingerprint: "SHA256:n"}); err != nil {
		t.Fatal(err)
	}
	if err := h.bw.UpdateNotes(ctx, "p1", "changed"); err != nil {
		t.Fatal(err)
	}
	st := h.read()
	for _, entry := range st.Log {
		joined := strings.Join(entry.Args, " ")
		for _, secret := range []string{"correct", "session-abc", "SECRET-KEY-MATERIAL", base64.StdEncoding.EncodeToString([]byte("SECRET"))} {
			if strings.Contains(joined, secret) {
				t.Fatalf("bw %s received a secret in its arguments: %s", entry.Args[0], secret)
			}
		}
		switch entry.Args[0] {
		case "create", "edit", "encode":
			if entry.StdinBytes == 0 {
				t.Fatalf("bw %s got no stdin: the item must travel there", entry.Args[0])
			}
		case "unlock":
			if entry.HasSession {
				t.Fatal("unlock must not receive a session")
			}
		case "sync", "list", "get", "lock":
			if !entry.HasSession || entry.Session != "session-abc" {
				t.Fatalf("bw %s did not get BW_SESSION in its environment", entry.Args[0])
			}
		}
	}
}

func TestNodeOptions(t *testing.T) {
	ctx := context.Background()
	t.Run("applied by default", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		if err := h.bw.Unlock(ctx); err != nil {
			t.Fatal(err)
		}
		if got := h.read().Log[0].NodeOpts; got != nodeOptions {
			t.Fatalf("NODE_OPTIONS = %q, want %q", got, nodeOptions)
		}
	})
	t.Run("the user's value wins", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		h.bw.Environ = append(h.bw.Environ, "NODE_OPTIONS=--max-old-space-size=512")
		if err := h.bw.Unlock(ctx); err != nil {
			t.Fatal(err)
		}
		if got := h.read().Log[0].NodeOpts; got != "--max-old-space-size=512" {
			t.Fatalf("NODE_OPTIONS = %q, want the user's", got)
		}
	})
}

func TestSync(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		fail       string
		wantErr    error
		wantSleeps []time.Duration
		wantCalls  int
	}{
		{"works first time", "", nil, nil, 1},
		{"recovers after two network failures", "sync:2", nil, []time.Duration{3 * time.Second, 6 * time.Second}, 3},
		{"recovers on the last retry", "sync:4", nil, DefaultDelays[:4], 5},
		{"gives up after four retries", "sync:99", ErrSyncFailed, DefaultDelays[:4], 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := unlockedHarness(t, tt.fail)
			err := h.bw.Sync(ctx)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if len(h.slept) != len(tt.wantSleeps) {
				t.Fatalf("waited %v, want %v", h.slept, tt.wantSleeps)
			}
			for i, d := range tt.wantSleeps {
				if h.slept[i] != d {
					t.Fatalf("waited %v, want %v", h.slept, tt.wantSleeps)
				}
			}
			if got := h.read().Calls["sync"]; got != tt.wantCalls {
				t.Fatalf("sync ran %d times, want %d", got, tt.wantCalls)
			}
		})
	}

	t.Run("a locked vault is not retried", func(t *testing.T) {
		h := newHarness(t, defaultState(), "")
		err := h.bw.Sync(ctx) // never unlocked
		if !errors.Is(err, ErrLocked) || errors.Is(err, ErrSyncFailed) {
			t.Fatalf("err = %v, want ErrLocked", err)
		}
		if len(h.slept) != 0 {
			t.Fatalf("waited %v for a permanent error", h.slept)
		}
	})
}

func TestListSSHKeys(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		scope Scope
		want  []string
	}{
		{"personal", Scope{Kind: ScopePersonal}, []string{"p1"}},
		{"org", Scope{Kind: ScopeOrg}, []string{"o1"}},
		{"org of another organization", Scope{Kind: ScopeOrg, OrganizationID: "org-2"}, nil},
		{"all", Scope{Kind: ScopeAll}, []string{"p1", "o1"}},
		{"all narrowed to one organization", Scope{Kind: ScopeAll, OrganizationID: "org-1"}, []string{"p1", "o1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := unlockedHarness(t, "")
			items, err := h.bw.ListSSHKeys(ctx, tt.scope)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, it := range items {
				got = append(got, it.ID)
				if len(it.PrivateKey) != 0 {
					t.Fatal("the list must not return private keys")
				}
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("items = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("an item on the server appears only after sync", func(t *testing.T) {
		h := unlockedHarness(t, "")
		before, _ := h.bw.ListSSHKeys(ctx, Scope{Kind: ScopePersonal})
		if err := h.bw.Sync(ctx); err != nil {
			t.Fatal(err)
		}
		after, _ := h.bw.ListSSHKeys(ctx, Scope{Kind: ScopePersonal})
		if len(before) != 1 || len(after) != 2 {
			t.Fatalf("items before/after sync = %d/%d, want 1/2", len(before), len(after))
		}
	})

	t.Run("fields", func(t *testing.T) {
		h := unlockedHarness(t, "")
		items, _ := h.bw.ListSSHKeys(ctx, Scope{Kind: ScopeOrg})
		it := items[0]
		if it.Name != "SSH - org-b" || it.Fingerprint != "SHA256:b" || it.PublicKey != "ssh-ed25519 AAAAo1" || it.OrganizationID != "org-1" || it.Notes != "n-o1" {
			t.Fatalf("unexpected item %+v", it)
		}
	})
}

func TestGetSSHKey(t *testing.T) {
	ctx := context.Background()
	h := unlockedHarness(t, "")
	it, err := h.bw.GetSSHKey(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if string(it.PrivateKey) != testPrivateKey || it.Fingerprint != "SHA256:a" {
		t.Fatalf("unexpected item %+v", it)
	}
	if _, err := h.bw.GetSSHKey(ctx, "l1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a login is not an SSH key: err = %v", err)
	}
	if _, err := h.bw.GetSSHKey(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestCreateSSHKey(t *testing.T) {
	ctx := context.Background()
	newItem := NewItem{
		Name: "SSH - created", Notes: "Importada", PrivateKey: []byte(testPrivateKey),
		PublicKey: "ssh-ed25519 AAAAnew", Fingerprint: "SHA256:new",
	}

	t.Run("personal", func(t *testing.T) {
		h := unlockedHarness(t, "")
		created, err := h.bw.CreateSSHKey(ctx, newItem)
		if err != nil {
			t.Fatal(err)
		}
		if created.ID == "" || created.Name != newItem.Name || created.Fingerprint != "SHA256:new" {
			t.Fatalf("unexpected result %+v", created)
		}
		stored := h.read().Items[len(h.read().Items)-1]
		if stored["type"] != float64(5) || stored["organizationId"] != nil || stored["login"] != nil {
			t.Fatalf("stored item is not a clean SSH key item: %v", stored)
		}
		key := stored["sshKey"].(map[string]any)
		if key["privateKey"] != testPrivateKey || key["keyFingerprint"] != "SHA256:new" {
			t.Fatalf("sshKey = %v", key)
		}
		if bytes.Contains([]byte(created.Notes), []byte("SECRET")) {
			t.Fatal("private key leaked into the result")
		}
	})

	t.Run("organization and collection", func(t *testing.T) {
		h := unlockedHarness(t, "")
		n := newItem
		n.OrganizationID, n.CollectionIDs = "org-1", []string{"col-1"}
		if _, err := h.bw.CreateSSHKey(ctx, n); err != nil {
			t.Fatal(err)
		}
		stored := h.read().Items[len(h.read().Items)-1]
		if stored["organizationId"] != "org-1" || len(stored["collectionIds"].([]any)) != 1 {
			t.Fatalf("stored = %v", stored)
		}
	})

	t.Run("retries a network failure", func(t *testing.T) {
		h := unlockedHarness(t, "create:2")
		if _, err := h.bw.CreateSSHKey(ctx, newItem); err != nil {
			t.Fatal(err)
		}
		if len(h.slept) != 2 || h.read().Calls["create"] != 3 {
			t.Fatalf("waits %v, create calls %d", h.slept, h.read().Calls["create"])
		}
	})

	t.Run("fails after the retries", func(t *testing.T) {
		h := unlockedHarness(t, "create:99")
		if _, err := h.bw.CreateSSHKey(ctx, newItem); err == nil {
			t.Fatal("expected an error")
		}
		if len(h.slept) != 4 {
			t.Fatalf("waited %v, want 4 waits", h.slept)
		}
	})
}

func TestUpdateNotes(t *testing.T) {
	ctx := context.Background()
	h := unlockedHarness(t, "edit:1")
	if err := h.bw.UpdateNotes(ctx, "p1", "new notes"); err != nil {
		t.Fatal(err)
	}
	var p1 map[string]any
	for _, it := range h.read().Items {
		if it["id"] == "p1" {
			p1 = it
		}
	}
	if p1["notes"] != "new notes" || p1["sshKey"].(map[string]any)["keyFingerprint"] != "SHA256:a" {
		t.Fatalf("p1 = %v: notes must change and the rest stay", p1)
	}
	if err := h.bw.UpdateNotes(ctx, "missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestResolve(t *testing.T) {
	ctx := context.Background()
	h := unlockedHarness(t, "")
	tests := []struct {
		name    string
		call    func() (string, error)
		want    string
		wantErr error
	}{
		{"organization by name, ignoring case", func() (string, error) { return h.bw.ResolveOrganization(ctx, "acme") }, "org-1", nil},
		{"organization by ID", func() (string, error) { return h.bw.ResolveOrganization(ctx, "org-2") }, "org-2", nil},
		{"unknown organization", func() (string, error) { return h.bw.ResolveOrganization(ctx, "nope") }, "", ErrNotFound},
		{"collection within its organization", func() (string, error) { return h.bw.ResolveCollection(ctx, "org-2", "Servers") }, "col-2", nil},
		{"unknown collection", func() (string, error) { return h.bw.ResolveCollection(ctx, "org-1", "nope") }, "", ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.call()
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Fatalf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestLock(t *testing.T) {
	ctx := context.Background()
	h := unlockedHarness(t, "")
	h.bw.Store = FileStore{Dir: filepath.Join(t.TempDir(), "cache")}
	if err := h.bw.Store.Save("session-abc"); err != nil {
		t.Fatal(err)
	}
	if err := h.bw.Lock(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := h.bw.Store.Load(); got != "" {
		t.Fatalf("cache still holds %q after lock", got)
	}
	log := h.read().Log
	if log[len(log)-1].Args[0] != "lock" {
		t.Fatalf("last bw call = %v, want lock", log[len(log)-1].Args)
	}
}

func TestBaseEnvForbidsPrompts(t *testing.T) {
	b := &BW{Environ: []string{"BW_NOINTERACTION=false", "BW_SESSION=old", "PATH=/bin"}}
	var interaction []string
	for _, kv := range b.baseEnv() {
		if strings.HasPrefix(kv, "BW_NOINTERACTION=") {
			interaction = append(interaction, kv)
		}
		if strings.HasPrefix(kv, "BW_SESSION=") {
			t.Fatalf("baseEnv kept %q", kv)
		}
	}
	if len(interaction) != 1 || interaction[0] != "BW_NOINTERACTION=true" {
		t.Fatalf("BW_NOINTERACTION entries = %v, want exactly BW_NOINTERACTION=true", interaction)
	}
}

func TestClassifyRealBWMessages(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want error
	}{
		{"wrong password, bw 2026.11.1", "ERROR bitwarden_crypto::keys::master_key: error=The decryption operation failed\n\nCryptography error, The decryption operation failed", ErrInvalidPassword},
		{"wrong password, older bw", "Invalid master password.", ErrInvalidPassword},
		{"locked", "Vault is locked.", ErrLocked},
		{"not logged in", "You are not logged in.", ErrNotLoggedIn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := classify(&CommandError{Command: "unlock", Output: trimOutput(tt.out), Err: errors.New("exit status 1")})
			if !errors.Is(err, tt.want) {
				t.Fatalf("classify = %v, want %v", err, tt.want)
			}
			if retryable(err) {
				t.Fatalf("%v must not be retried", err)
			}
		})
	}
}

func TestTrimOutputDropsNodeNoise(t *testing.T) {
	in := "(node:12010) [DEP0040] DeprecationWarning: The `punycode` module is deprecated.\n(Use `node --trace-deprecation ...` to show where the warning was created)\nVault is locked.\n"
	if got := trimOutput(in); got != "Vault is locked." {
		t.Fatalf("trimOutput = %q", got)
	}
}

func TestUnlockEmptyPassword(t *testing.T) {
	h := newHarness(t, defaultState(), "")
	h.bw.Password = func() ([]byte, error) { return []byte{}, nil }
	err := h.bw.Unlock(context.Background())
	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("Unlock with an empty password = %v, want ErrInvalidPassword", err)
	}
	for _, c := range h.read().Log {
		if len(c.Args) > 0 && c.Args[0] == "unlock" {
			t.Fatal("bw unlock must not run with an empty password")
		}
	}
}
