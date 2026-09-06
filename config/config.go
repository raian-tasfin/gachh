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
    // sub-commands
    CLI.AddCommand(TreeCLI)

    // binding
    structcli.Bind(CLI, &Config)
}
