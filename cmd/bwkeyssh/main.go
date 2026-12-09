// Command bwkeyssh manages SSH keys stored in Bitwarden.
package main

import (
	"os"

	"github.com/letkode/bwkeyssh/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
