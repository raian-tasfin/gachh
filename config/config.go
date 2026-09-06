package config

import (
    "github.com/spf13/cobra"
)

var CLI = &cobra.Command {
    Use: "gachh",
    Short: "Tree related tools.",
}

func init() {
    CLI.AddCommand(TreeCLI)
}
