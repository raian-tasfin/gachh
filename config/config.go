package config

/************
 * Packages *
 ************/
import (
	"github.com/leodido/structcli"
	"github.com/spf13/cobra"
)

/***************************
 * Resultant Configuration *
***************************/
var Config struct {
    tree TreeConfig
}


/***********
 * Command *
 ***********/
var CLI = &cobra.Command {
    Use: "gachh",
    Short: "Tree related tools.",
}


/*******
 * Mod *
 *******/
func init() {
    // sub-commands
    CLI.AddCommand(TreeCLI)

    // binding
    structcli.Bind(TreeCLI, &Config.tree)
}
