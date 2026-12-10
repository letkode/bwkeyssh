package agent

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/Microsoft/go-winio"
)

func TestProbeANamedPipe(t *testing.T) {
	path := fmt.Sprintf(`\\.\pipe\agent-test-%d`, os.Getpid())
	l, err := winio.ListenPipe(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	serveOn(t, l, "SSH - uno")
	if r := Probe(context.Background(), []string{path}); r.Status != HasKeys || len(r.Keys) != 1 {
		t.Fatalf("result = %+v", r)
	}
}
