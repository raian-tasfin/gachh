// This defines the presentations for the tree command
package tree_cmd

import (
	"fmt"

	"rtp.gachh/config"
	"rtp.gachh/utils"

	"github.com/fatih/color"
)

// Colors in sequence of application
var NotificationColour = color.New(color.FgHiBlack)
var DiColour = color.New(color.FgBlue, color.Bold)
var LnColour = color.New(color.FgCyan, color.Bold)
var TrColour = color.New(color.FgRed, color.Bold)
var ExColour = color.New(color.FgGreen, color.Bold)
var DirGroupColour = color.New(color.FgMagenta, color.Bold)
var GroupColour = color.New(color.FgYellow)
var BrokenLnColour = color.New(color.FgRed, color.BgBlack, color.Bold)


// Print the tree structure from the constructed tree
func print_tree(root *TreeNode, prefix string) {
	// check directory
	// if root is not directory, no point traversing it. .
	// if root is an internal node in the tree, then it has been
	// printed and this recursive step is just to expand it's children.
	if !root.Path.IsDir() {
		return
	}
	// enumerate and print children
	for i, child := range root.children  {
		isLast := i == len(root.children) - 1
		// connector connects this child to it's root
		// extension is the prefix for subsequent children to use
		var connector string
		var extension string
		if isLast {
			connector = utils.Alternate(config.TreeConfig.Ascii, "`-- ", "└── ")
			extension = "    "
		} else {
			connector = utils.Alternate(config.TreeConfig.Ascii, "|-- ", "├── ")
			extension = utils.Alternate(config.TreeConfig.Ascii, "|   ", "│   ")
		}
		// add suffix if child is directory
		suffix := ""
		if child.Path.IsDir() {
			suffix = "/"
		}
		print_node(child, prefix,connector, suffix)
		if child.Path.IsDir() {
			print_tree(child, prefix + extension)
		}
	}
}

// Compute formatted node
// showLink controls whether " -> target" is appended for symlinks.
func styled_name(node *TreeNode, showLink bool) string {
	entryString := node.Path.Base()
	// dir, symlink, tar
	if node.Path.IsSymlink() {
		entryString = LnColour.Sprintf("%s", entryString)
		if showLink {
			target, err := node.Path.ReadSymlinkTarget()
			if err != nil {
				panic(err)
			}
			targetString := target.String()
			if !target.IsAbsolute() {
				target = node.Path.Parent().Join(target)
			}
			absPath, err := target.Resolve()
			if err != nil {
				panic(err)
			}
			if !absPath.Exists() {
				targetString = BrokenLnColour.Sprintf("%s", targetString)
			}
			entryString += " -> " + targetString
		}
	} else if node.Path.IsDir() {
		entryString = DiColour.Sprintf("%s", entryString)
	}
	if node.Path.Extension() == ".tar" {
		entryString = TrColour.Sprintf("%s", entryString)
	}
	// executable (regular files only, otherwise every directory turns green)
	if !node.Path.IsSymlink() && !node.Path.IsDir() {
		info, err := node.Path.Stat()
		if err != nil {
			panic(err)
		}
		if info.Mode()&0111 != 0 {
			entryString = ExColour.Sprintf("%s", entryString)
		}
	}

	// group and dir group
	if node.Count > 1 {
		if node.Path.IsDir() {
			entryString = DirGroupColour.Sprintf("%s", entryString)
		} else {
			entryString = GroupColour.Sprintf("%s", entryString)
		}
	}
	return entryString
}

// Print individual tree node
func print_node(node *TreeNode, prefix string, connector string, suffix string) {
	printString := prefix + connector + styled_name(node, config.TreeConfig.ShowLink) + suffix
	if node.Count > 1 {
		printString += " " + NotificationColour.Sprintf("[%d similar files]", node.Count)
	}
	fmt.Println(printString)
}

// Print the tree structure as a flat list of paths.
// prefix is already styled: each ancestor segment keeps its own colour.
func print_list(root *TreeNode, prefix string) {
	for _, child := range root.children {
		suffix := ""
		if child.Path.IsDir() {
			suffix = "/"
		}
		print_node(child, prefix, "", suffix)
		if child.Path.IsDir() {
			// ancestors never show link targets or similar-file counts
			print_list(child, prefix+styled_name(child, false)+"/")
		}
	}
}
