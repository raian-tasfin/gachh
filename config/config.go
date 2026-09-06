package config

/************
* Packages *
************/
import (
	"fmt"

	"github.com/leodido/structcli"
	structcliconfig "github.com/leodido/structcli/config"
	"github.com/spf13/cobra"
)

/***************************
* Resultant Configuration *
***************************/
var Config struct {
    Tree TreeConfig
}


/***********
* Command *
***********/
var CLI = &cobra.Command {
    Use: "gachh",
    Short: "Tree related tools.",
    TraverseChildren: true,
}


/*******
* Mod *
*******/
func init() {
    // bind object to command
    structcli.Bind(CLI, &Config)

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
	_, msg, err := structcli.UseConfigSimple(c)
	fmt.Println(msg)
	return err
    }
}
