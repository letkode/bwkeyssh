package cli

import (
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func TestBridgeAndRelayAreForTheirPlatform(t *testing.T) {
	w := newWorld(t) // Linux
	for _, cmd := range []string{"bridge", "relay"} {
		if code := w.run(cmd); code != ui.ExitUsage {
			t.Fatalf("%s on Linux: exit %d, want %d\n%s", cmd, code, ui.ExitUsage, w.errOut.String())
		}
	}
}

func TestBridgeWithoutTheWindowsBinary(t *testing.T) {
	w := newWorld(t)
	w.plat.KindValue = platform.WSL
	w.plat.WinHome = t.TempDir()
	if code := w.run("bridge"); code != ui.ExitError {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if !strings.Contains(w.errOut.String(), windowsBinary(w.plat.WinHome)) || !strings.Contains(w.errOut.String(), "setup") {
		t.Fatalf("stderr:\n%s", w.errOut.String())
	}
}

func TestRelayIsHidden(t *testing.T) {
	w := newWorld(t)
	if code := w.run("--help"); code != ui.ExitOK {
		t.Fatalf("exit %d", code)
	}
	if strings.Contains(w.out.String(), "relay") || !strings.Contains(w.out.String(), "bridge") {
		t.Fatalf("help:\n%s", w.out.String())
	}
}
