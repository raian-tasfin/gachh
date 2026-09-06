package config

/************
 * Packages *
 ************/
import (
	"github.com/jeftadlvw/go-pathlib"
	"github.com/kr/pretty"
	"github.com/spf13/cobra"
)

/***************************
 * Resultant Configuration *
 ***************************/
type TreeConfig struct {
    Root     *pathlib.Path `flagignore:"true"`
    All      bool          `flag:"all"       flagshort:"a" flagenv:"true" flagdescr:"Display all files including hidden"`
    DirsOnly bool          `flag:"dirs-only" flagshort:"d" flagenv:"true" flagdescr:"Show only directories"`
    Ascii    bool          `flag:"ascii"     flagshort:"A" flagenv:"true" flagdescr:"Format tree with ASCII characters"`
    NoColour bool          `flag:"no-colour" flagshort:"n" flagenv:"true" flagdescr:"Avoid colours"`
    Group    []string      `flag:"group"     flagshort:"g" flagenv:"true" flagdescr:"Regex to group similar entries"`
    Ignore   []string      `flag:"ignore"    flagshort:"i" flagenv:"true" flagdescr:"Regex to ignore entries"`
}


/***************
 * Entry Point *
 ***************/
func tree_main(cmd *cobra.Command, args []string) error {
    pretty.Println(Config)
    return nil
}


/***********
 * Command *
 ***********/
var TreeCLI = &cobra.Command {
    Use: "tree",
    Short: "Display the tree hierarchy",
    RunE: tree_main,
}
