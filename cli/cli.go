package cli

/************
* Packages *
************/
import (
	"github.com/leodido/structcli"
	structcliconfig "github.com/leodido/structcli/config"
	"github.com/spf13/cobra"
)

/***********
* Command *
***********/
// Defines the main CLI command
var CLI = &cobra.Command{
	Use:              "gachh",
	Short:            "Tree related tools.",
	TraverseChildren: true,
}

/*******
* Mod *
*******/
func init() {
	// sub-commands
	CLI.AddCommand(TreeCLI)

	// cli options
	structcli.Setup(
		CLI,
		structcli.WithAppName("gachh"),
	)

	// config file options
	structcli.SetupConfig(
		CLI,
		structcliconfig.Options{},
	)

	// load file configs
	CLI.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		_, _, err := structcli.UseConfigSimple(c)
		return err
	}
}
