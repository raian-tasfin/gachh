// This has the entry point for the CLI application.
//
// The application itself may eventually contain separate utilities
// realted to paths.
package main

import (
	"rtp.gachh/cli"

	"github.com/leodido/structcli"
)

// This is the main entry point for the CLI
func main() {
	// Parse CLI and run the command.
	// Cobra (https://github.com/spf13/cobra) is responsible for
	// defining the command hierarchy.
	// The configuration is handled by structcli
	// (https://github.com/leodido/structcli )
	structcli.ExecuteOrExit(cli.CLI)
}
