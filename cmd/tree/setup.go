// This contains the setup code for the tree_cmd package.
package tree_cmd

import (
	"fmt"
	"os"
	"regexp"

	"rtp.gachh/utils"
	"rtp.gachh/config"

	"github.com/jeftadlvw/go-pathlib"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// Gets the root directory from the argument list
// At most one argument is allowed: the root.
// Unless specified, the working directory is the root.
// Error:
//   Invalid or nonexistent root path is an error.
//   More than one argument is an error, even if the first
//   argument is a valid path.
func get_root(args []string) (*pathlib.Path, error) {
	var rootstr string
	var err error
	if len(args) == 1 {
		rootstr = args[0]
	} else if len(args) > 1 {
		return nil, fmt.Errorf("Expected atmost one argument (root path)")
	} else {
		rootstr, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}
	path := pathlib.NewPath(rootstr)
	if !path.Exists() {
		fmt.Printf("Root \"%s\" does not exist. Abort.\n", path.String())
		return nil, os.ErrNotExist
	}
	return path, nil
}


// Compiles the provided regex patterns into regular expressions.
// Arguments:
//   patterns  List of strings containing the regex patterns
//   flagName  The flag supporting the patterns
//             (for example, --include, --group, etc.)
//
// Error:
//   An invalid regex pattern is an error.
func get_regexes(patterns []string, flagName string) ([]*regexp.Regexp, error) {
	var regexes []*regexp.Regexp
	var err error
	if regexes, err = utils.CompileRegexes(patterns); err != nil {
		fmt.Printf("Error compiling regexes for \"%s\". Abort.", flagName)
		return nil, err
	}
	return regexes, nil
}


// The primary entry point for the tree command.
func TreeMain(cmd *cobra.Command, args []string) error {
	var err error

	// First, try to load the configurations successfully.
	if config.TreeConfig.Root, err = get_root(args); err != nil { return err }
	if config.TreeConfig.GroupRegexs, err = get_regexes(config.TreeConfig.Group, "group"); err != nil { return err }
	if config.TreeConfig.IgnoreRegexs, err = get_regexes(config.TreeConfig.Ignore, "ignore"); err != nil { return err }

	// Process configurations if required.
	// fatih/color needs to know if to use colours
	color.NoColor = config.TreeConfig.NoColour

	// Construct the tree
	var root *TreeNode
	if root, err = BuildTree(config.TreeConfig.Root, *config.TreeConfig); err != nil {
		panic(err)
	}
	// print the tree
	if config.TreeConfig.List {
		print_list(root, "")
	} else {
		print_tree(root, "")
	}

	return nil
}
