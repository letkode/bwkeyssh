package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/ui"
)

// hostList is a command whose answer is a text of its own, in both languages.
func hostListSaysEnglish(t *testing.T, w *world) bool {
	t.Helper()
	if code := w.run("host", "list"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s%s", code, w.out.String(), w.errOut.String())
	}
	out := w.out.String()
	switch {
	case strings.Contains(out, "There are no managed hosts"):
		return true
	case strings.Contains(out, "No hay hosts administrados"):
		return false
	}
	t.Fatalf("unexpected output: %q", out)
	return false
}

func TestLanguageOrder(t *testing.T) {
	for name, tt := range map[string]struct {
		env  map[string]string
		file string
		en   bool
	}{
		"the variable wins over the file":  {map[string]string{"BWKEYSSH_LANG": "es"}, "[ui]\nlanguage = \"en\"\n", false},
		"the file wins over the system":    {map[string]string{"LANG": "es_CL.UTF-8"}, "[ui]\nlanguage = \"en\"\n", true},
		"the system when nothing is saved": {map[string]string{"LANG": "es_CL.UTF-8"}, "", false},
		"English when nothing says":        {map[string]string{}, "", true},
		"English variable":                 {map[string]string{"BWKEYSSH_LANG": "en"}, "", true},
		"the ui.language variable":         {map[string]string{"BWKEYSSH_UI_LANGUAGE": "en"}, "[ui]\nlanguage = \"es\"\n", true},
		"BWKEYSSH_LANG beats ui.language":  {map[string]string{"BWKEYSSH_LANG": "es", "BWKEYSSH_UI_LANGUAGE": "en"}, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.env = tt.env
			if tt.file != "" {
				w.writeConfig(tt.file)
			}
			if got := hostListSaysEnglish(t, w); got != tt.en {
				t.Errorf("English = %v, want %v", got, tt.en)
			}
		})
	}
}

func TestConfigSetLanguage(t *testing.T) {
	w := newWorld(t)
	w.writeConfig("# my notes\n[bitwarden]\nscope = \"all\"\n")
	if code := w.run("config", "set", "ui.language", "en"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s%s", code, w.out.String(), w.errOut.String())
	}
	got := w.readFile(w.configFile())
	for _, want := range []string{"# my notes", "[bitwarden]", "scope = \"all\"", "[ui]", "language = \"en\""} {
		if !strings.Contains(got, want) {
			t.Errorf("the file lacks %q:\n%s", want, got)
		}
	}
	if entries, _ := os.ReadDir(w.plat.Config); len(entries) < 2 { // config.toml and its backup
		t.Errorf("no backup was left: %v", entries)
	}
}

func TestConfigSetRefusesWhatItDoesNotKnow(t *testing.T) {
	for name, args := range map[string][]string{
		"an unsupported language": {"config", "set", "ui.language", "fr"},
		"another key":             {"config", "set", "bitwarden.scope", "org"},
		"no value":                {"config", "set", "ui.language"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			if code := w.run(args...); code != ui.ExitUsage {
				t.Errorf("exit %d, want %d:\n%s%s", code, ui.ExitUsage, w.out.String(), w.errOut.String())
			}
			if _, err := os.Stat(w.configFile()); err == nil {
				t.Error("the file was written")
			}
		})
	}
}

func TestConfigShowListsTheLanguage(t *testing.T) {
	w := newWorld(t)
	w.writeConfig("[ui]\nlanguage = \"es\"\n")
	if code := w.run("config", "show"); code != ui.ExitOK || !strings.Contains(w.out.String(), "ui.language") {
		t.Errorf("exit %d:\n%s", code, w.out.String())
	}
}

func TestSetupAsksForTheLanguageOnlyWhenItCan(t *testing.T) {
	const title = "Language / Idioma"
	ask := func(t *testing.T, env map[string]string, file string, interactive bool) (*world, int) {
		w, _ := setupWorld(t)
		w.env["BWKEYSSH_LANG"] = ""
		for k, v := range env {
			w.env[k] = v
		}
		if file != "" {
			w.writeConfig(file)
		}
		w.prompt = &scripted{interactive: interactive, selects: map[string]string{title: "en"}, confirm: false}
		return w, w.run("setup")
	}
	asked := func(w *world) bool {
		for _, q := range w.prompt.asked {
			if q == title {
				return true
			}
		}
		return false
	}
	t.Run("with a terminal and nothing saved", func(t *testing.T) {
		w, _ := ask(t, nil, "", true)
		if !asked(w) || !strings.Contains(w.readFile(w.configFile()), `language = "en"`) {
			t.Errorf("asked %v, file:\n%s", w.prompt.asked, w.readFile(w.configFile()))
		}
	})
	t.Run("without a terminal", func(t *testing.T) {
		w, _ := ask(t, nil, "", false)
		if asked(w) {
			t.Error("it asked without a terminal")
		}
	})
	t.Run("when the language is already saved", func(t *testing.T) {
		w, _ := ask(t, nil, "[ui]\nlanguage = \"es\"\n", true)
		if asked(w) {
			t.Error("it asked although a language is saved")
		}
	})
	t.Run("when the variable says it", func(t *testing.T) {
		w, _ := ask(t, map[string]string{"BWKEYSSH_LANG": "es"}, "", true)
		if asked(w) {
			t.Error("it asked although BWKEYSSH_LANG is set")
		}
	})
}

// Cancelling the language question (Ctrl+C) cancels setup: nothing else runs.
func TestSetupStopsWhenTheLanguageQuestionIsCancelled(t *testing.T) {
	w, f := setupWorld(t)
	w.env["BWKEYSSH_LANG"] = ""
	w.prompt = &scripted{interactive: true} // no answer for the question: the prompter fails like a cancelled one
	code := w.run("setup")
	if code == ui.ExitOK {
		t.Fatalf("setup went on after the language question failed:\n%s%s", w.out.String(), w.errOut.String())
	}
	if len(f.calls) != 0 || strings.Contains(w.out.String(), "OK ") {
		t.Errorf("setup ran steps after the cancellation: calls %v\n%s", f.calls, w.out.String())
	}
	if _, err := os.Stat(w.configFile()); err == nil {
		t.Error("the configuration file was written")
	}
}

// --config picks the file the language is read from, as it picks the one of everything else.
func TestLanguageIsReadFromTheConfigFlagFile(t *testing.T) {
	w := newWorld(t)
	w.env = map[string]string{}
	other := filepath.Join(t.TempDir(), "other.toml")
	if err := os.WriteFile(other, []byte("[ui]\nlanguage = \"es\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--config", other, "host", "list"}, {"--config=" + other, "host", "list"}} {
		if code := w.run(args...); code != ui.ExitOK || !strings.Contains(w.out.String(), "No hay hosts administrados") {
			t.Errorf("%v: exit %d:\n%s%s", args, code, w.out.String(), w.errOut.String())
		}
	}
	// The usual file is still the one without the flag.
	w.writeConfig("[ui]\nlanguage = \"en\"\n")
	if code := w.run("host", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "There are no managed hosts") {
		t.Errorf("exit %d:\n%s", code, w.out.String())
	}
}

func TestConfigSetWithTheConfigFlagIsReadBack(t *testing.T) {
	w := newWorld(t)
	w.env = map[string]string{}
	other := filepath.Join(t.TempDir(), "other.toml")
	if code := w.run("--config", other, "config", "set", "ui.language", "es"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s%s", code, w.out.String(), w.errOut.String())
	}
	if code := w.run("--config", other, "host", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "No hay hosts administrados") {
		t.Errorf("the saved language is not used: exit %d:\n%s", code, w.out.String())
	}
}
