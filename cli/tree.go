package cli

import (
	"rtp.gachh/config"
	"rtp.gachh/cmd/tree"

	"github.com/leodido/structcli"
	"github.com/spf13/cobra"
)

// Define the "tree" command.
var TreeCLI = &cobra.Command{
	Use:   "tree",
	Short: "Display the tree hierarchy",

	// cmd.tree.TreeMain is the actual function to run. That function can
	// return errors.
	RunE:  tree_cmd.TreeMain,
}

// We use this to specify the commands configuration structure and
// load the config into it.
func init() {
	// Tell structcli that the configuration for TreeCLI command is
	// defined by the structure config.TreeConfig.
	if err := structcli.Bind(TreeCLI, config.TreeConfig); err != nil {
		panic(err)
	}

	// Populate the configuraiton structure before executing command.
	TreeCLI.PreRunE = func(cmd *cobra.Command, args []string) error {
		return structcli.Unmarshal(cmd, config.TreeConfig)
	}
}
