package ui

import (
	"os"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/cli-kit/i18n"
)

// The tests of this package assert the Spanish texts.
func TestMain(m *testing.M) {
	msg.Init(i18n.Es)
	os.Exit(m.Run())
}
