// Command ccl opens and manages Claude Code sessions.
package main

import (
	"os"

	"github.com/martinmayer-tech/claude-code-launcher/src/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
