// This has the entry point for the CLI application.
package main

import (
	"gachh/cli"

	"github.com/leodido/structcli"
)

// The main entry point
func main() {
	structcli.ExecuteOrExit(cli.CLI)
}
