package config

import (
	"regexp"

	"github.com/jeftadlvw/go-pathlib"
	"github.com/leodido/structcli"
	"github.com/spf13/cobra"
)

/***************
 * Config Type *
***************/
type TreeConfigType struct {
	All      bool          `flag:"all"        flagshort:"a" flagenv:"true" flagdescr:"Display all files including hidden"`
	DirsOnly bool          `flag:"dirs-only"  flagshort:"d" flagenv:"true" flagdescr:"Show only directories"`
	Ascii    bool          `flag:"ascii"      flagshort:"A" flagenv:"true" flagdescr:"Format tree with ASCII characters"`
	NoColour bool          `flag:"no-colour"  flagshort:"n" flagenv:"true" flagdescr:"Avoid colours"`
	ShowLink bool          `flag:"show-link"  flagshort:"l" flagenv:"true" flagdescr:"Show link paths"`
	List     bool          `flag:"print-list" flagshort:"L" flagenv:"true" flagdescr:"Print list format instead of tree."`
	Group    []string      `flag:"group"      flagshort:"g" flagenv:"true" flagdescr:"Regex to group similar entries"`
	Ignore   []string      `flag:"ignore"     flagshort:"i" flagenv:"true" flagdescr:"Regex to ignore entries"`

	// we calculate these after the config is done
	Root         *pathlib.Path    `flagignore:"true"`
	GroupRegexs  []*regexp.Regexp `flagignore:"true"`
	IgnoreRegexs []*regexp.Regexp `flagignore:"true"`
}

// Attach satisfies structcli.Options.
// Thus Unmarshal can be called on this type directly.
func (obj *TreeConfigType) Attach(cmd *cobra.Command) error {
	return structcli.Define(cmd, obj)
}

// The global TreeConfig object everyone modifies
var TreeConfig = &TreeConfigType{}
