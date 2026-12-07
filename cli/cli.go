package cli

import (
	"github.com/leodido/structcli"
	structcliconfig "github.com/leodido/structcli/config"
	"github.com/spf13/cobra"
)

// Defines the main CLI command
var CLI = &cobra.Command{
	Use:              "gachh",
	Short:            "Tree related tools.",

	// Parse flags on parent commands before parsing flags on child commands.
	TraverseChildren: true,
}

// This parses the configuration, loads it in the structure and also
// sets up the command hierarchy.
func init() {
	// Add sub-commands to Cobra manually. Check each subcommand to
	// see how they work.
	CLI.AddCommand(TreeCLI)

	// Setup structcli to work with Cobra
	structcli.Setup(
		CLI,
		structcli.WithAppName("gachh"),
	)

	// Setup structcli to use config files.
	structcli.SetupConfig(
		CLI,
		structcliconfig.Options{},
	)

	// This is the hook run by Cobra before the command runs. We are
	// using it to tell structcli to load the configuration files
	// before it runs.
	// We have configured structcli to work with the particular cobra
	// command (CLI) above.
	// Arguments:
	//     c     The cobra command itself
	//     args  The arguments passed by command line
	CLI.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		// Tell structcli to load configuration.
		_, _, err := structcli.UseConfigSimple(c)
		return err
	}
}
