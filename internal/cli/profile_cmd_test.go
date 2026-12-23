package cli

import (
	"context"
	"io"
	"strings"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

// fakeAccount is bw's login state for one profile.
type fakeAccount struct {
	state, server string
	logins        int
}

func (f *fakeAccount) Status(context.Context) (string, error) { return f.state, nil }
func (f *fakeAccount) SetServer(_ context.Context, url string) error {
	f.server = url
	return nil
}

func (f *fakeAccount) Login(context.Context, io.Reader, io.Writer) error {
	f.logins++
	f.state = "unlocked"
	return nil
}

func (w *world) loadProfile(name string) config.Config {
	w.t.Helper()
	l, err := config.Load(config.Options{Path: w.configFile(), Profile: name, Getenv: func(string) string { return "" }})
	if err != nil {
		w.t.Fatal(err)
	}
	return l.Config
}

func TestProfileAddWithFlags(t *testing.T) {
	w := newWorld(t)
	code := w.run("profile", "add", "acme", "--server", "https://vault.acme.example", "--org", "Acme", "--collection", "Servers", "--default-key", "acme_key", "--no-login")
	if code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	cfg := w.loadProfile("acme")
	want := config.Bitwarden{Server: "https://vault.acme.example", ItemPrefix: "SSH - ", Scope: "all", Organization: "Acme", Collection: "Servers"}
	if cfg.Bitwarden != want || cfg.Keys.DefaultKey != "acme_key" {
		t.Fatalf("profile = %+v %q", cfg.Bitwarden, cfg.Keys.DefaultKey)
	}
	if !strings.Contains(w.out.String(), "profile login acme") {
		t.Fatalf("must say how to log in:\n%s", w.out.String())
	}
	if code := w.run("profile", "add", "acme", "--no-login"); code != ui.ExitError {
		t.Fatalf("adding twice: %d %s", code, w.errOut.String())
	}
	for _, bad := range []string{"personal", "Acme Corp", "../x"} {
		if code := w.run("profile", "add", bad, "--no-login"); code != ui.ExitUsage {
			t.Errorf("name %q: exit %d", bad, code)
		}
	}
	if code := w.run("profile", "add"); code != ui.ExitUsage || !strings.Contains(w.errOut.String(), "[nombre]") {
		t.Fatalf("without a name and no terminal: %d %s", code, w.errOut.String())
	}
}

func TestProfileAddAsksAndListsOrganizationAndCollection(t *testing.T) {
	w := newWorld(t)
	acct := &fakeAccount{state: "unauthenticated"}
	w.account = acct
	w.prompt = &scripted{interactive: true,
		texts:   map[string]string{titleProfileName(): "globex", titleServerURL(): "https://vault.globex.example"},
		selects: map[string]string{titleServer(): serverOther, titleOrganization(): "org-1", titleCollection(): "col-1"},
	}
	if code := w.runInteractive("profile", "add"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if acct.logins != 1 || acct.server != "https://vault.globex.example" {
		t.Fatalf("account = %+v", acct)
	}
	cfg := w.loadProfile("globex")
	if cfg.Bitwarden.Organization != "Acme" || cfg.Bitwarden.Collection != "Servers" || cfg.Bitwarden.Scope != "all" {
		t.Fatalf("profile = %+v", cfg.Bitwarden)
	}
}

func TestProfileAddWithoutOrganization(t *testing.T) {
	w := newWorld(t)
	w.account = &fakeAccount{state: "unauthenticated"}
	w.prompt = &scripted{interactive: true, selects: map[string]string{titleServer(): "", titleOrganization(): ""}}
	if code := w.runInteractive("profile", "add", "solo"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if cfg := w.loadProfile("solo"); cfg.Bitwarden.Organization != "" || cfg.Bitwarden.Scope != "personal" || cfg.Bitwarden.Server != "" {
		t.Fatalf("profile = %+v", cfg.Bitwarden)
	}
}

func TestProfileListShowUseAndLogin(t *testing.T) {
	w := newWorld(t)
	acct := &fakeAccount{state: "unauthenticated"}
	w.account = acct
	w.writeConfig("[profiles.acme]\nserver = \"https://vault.acme.example\"\n")

	if code := w.run("profile", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "personal *") || !strings.Contains(w.out.String(), "acme") {
		t.Fatalf("list: %d\n%s%s", code, w.out.String(), w.errOut.String())
	}
	if code := w.run("profile", "use", "acme"); code != ui.ExitOK {
		t.Fatalf("use: %d %s", code, w.errOut.String())
	}
	if w.run("profile", "list"); !strings.Contains(w.out.String(), "acme *") {
		t.Fatalf("list after use:\n%s", w.out.String())
	}
	if code := w.run("profile", "show", "acme"); code != ui.ExitOK || !strings.Contains(w.out.String(), "https://vault.acme.example") || !strings.Contains(w.out.String(), "unauthenticated") {
		t.Fatalf("show: %d\n%s", code, w.out.String())
	}
	if code := w.run("profile", "use", "nope"); code != ui.ExitError {
		t.Fatalf("use unknown: %d", code)
	}
	if code := w.run("profile", "login", "acme"); code != ui.ExitUsage {
		t.Fatalf("login needs a terminal: %d %s", code, w.errOut.String())
	}
	w.prompt = &scripted{interactive: true}
	if code := w.runInteractive("profile", "login", "acme"); code != ui.ExitOK || acct.logins != 1 || acct.server != "https://vault.acme.example" {
		t.Fatalf("login: %d %+v %s", code, acct, w.errOut.String())
	}
	// A default profile that was removed by hand can still be repaired.
	w.writeConfig("[profile]\ndefault = \"gone\"\n")
	if code := w.run("profile", "use", "personal"); code != ui.ExitOK {
		t.Fatalf("repair: %d %s", code, w.errOut.String())
	}
}

func TestOrganizationKeyWithoutCollectionAsks(t *testing.T) {
	w := newWorld(t)
	w.prompt = &scripted{interactive: true, selects: map[string]string{titleCollection(): "col-1"}}
	a := newApp(nil, &w.out, &w.errOut)
	a.prompter = func() ui.Prompter { return w.prompt }
	cfg := config.Defaults()
	cfg.Bitwarden.Organization = "Acme"
	target, err := a.importTarget(context.Background(), vault.Vault(w.vault), cfg)
	if err != nil || target.collectionID != "col-1" {
		t.Fatalf("target = %+v, %v", target, err)
	}
}
