package cli

/************
* Packages *
************/
import (
	"gachh/cmd"
	"gachh/config"

	"github.com/leodido/structcli"
	"github.com/spf13/cobra"
)


/***********
* Command *
***********/
var TreeCLI = &cobra.Command {
    Use: "tree",
    Short: "Display the tree hierarchy",
    RunE: cmd.TreeMain,
}


/*************
* Init Hook *
*************/
func init() {
    if err := structcli.Bind(TreeCLI, config.TreeConfig); err != nil {
	panic(err)
    }
    TreeCLI.PreRunE = func(cmd *cobra.Command, args []string) error {
	return structcli.Unmarshal(cmd, config.TreeConfig)
    }
}
