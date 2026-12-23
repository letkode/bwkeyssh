package cli

import (
	"regexp"
	"strings"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/ui"
)

// spanishWords are words and signs that only a Spanish text has.
var spanishWords = regexp.MustCompile(`(?i)[áéíóúñ¿¡]|\b(llave|llaves|archivo|archivos|perfil|perfiles|falta|usa|ejecuta|desde|para|sin|con|una|los|las|del|que|hay|puede|debe|solo|más|este|esta|está|tienes|tiene|nombre|ruta|carpeta|versión|servicio|contraseña|muestra|lista|borra|escribe|agrega|quita|crea|abre|indica|revisa|repite|aquí|ahora|nuevo|nueva|antes|después|sesión|cuenta|opción|opciones|comando|comandos|ejemplos|uso|bóveda)\b`)

// A run in English must not show a Spanish text.
func TestNoSpanishLeftInEnglishRun(t *testing.T) {
	commands := [][]string{
		{"--help"},
		{"config", "--help"},
		{"config", "set", "--help"},
		{"config", "show"},
		{"doctor", "--help"},
		{"host", "--help"},
		{"host", "add", "--help"},
		{"host", "authorize", "--help"},
		{"host", "list"},
		{"host", "list", "--help"},
		{"host", "rm", "--help"},
		{"keys", "--help"},
		{"keys", "list", "--help"},
		{"keys", "pub", "--help"},
		{"keys", "import", "--help"},
		{"keys", "export", "--help"},
		{"keys", "default", "--help"},
		{"connect", "--help"},
		{"lock", "--help"},
		{"profile", "--help"},
		{"profile", "add", "--help"},
		{"profile", "login", "--help"},
		{"profile", "rm", "--help"},
		{"profile", "show", "--help"},
		{"profile", "use", "--help"},
		{"setup", "--help"},
		{"uninstall", "--help"},
		{"update", "--help"},
		{"agent", "--help"},
		{"bridge", "--help"},
		{"relay", "--help"},
	}
	for _, args := range commands {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			w := newWorld(t)
			w.env["BWKEYSSH_LANG"] = "en"
			w.run(args...)
			out := w.out.String() + w.errOut.String()
			if loc := spanishWords.FindStringIndex(out); loc != nil {
				from := max(0, loc[0]-40)
				t.Errorf("Spanish in the English output: …%s…", strings.ReplaceAll(out[from:min(len(out), loc[1]+40)], "\n", "⏎"))
			}
		})
	}
}

func TestEnglishMessages(t *testing.T) {
	w := newWorld(t)
	w.env["BWKEYSSH_LANG"] = "en"

	if code := w.run("keys", "pub", "nope"); code == ui.ExitOK {
		t.Fatal("keys pub of an unknown key succeeded")
	}
	if got := w.errOut.String(); !strings.Contains(got, "Error: ") || !strings.Contains(got, "Hint: ") {
		t.Errorf("the error is not in English with its hint:\n%s", got)
	}

	if code := w.run("config", "set", "ui.language", "fr"); code != ui.ExitUsage || !strings.Contains(w.errOut.String(), "invalid language") {
		t.Errorf("exit %d:\n%s", code, w.errOut.String())
	}
	if code := w.run("host", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "There are no managed hosts") {
		t.Errorf("exit %d:\n%s", code, w.out.String())
	}
}
