// This contains the core logic for tree traversal.
package tree_cmd

import (
	"regexp"
	"slices"
	"strings"
	"sort"

	"rtp.gachh/config"
	"rtp.gachh/utils"
	"rtp.gachh/core"

	"github.com/jeftadlvw/go-pathlib"
)

// ---- TRAVERSAL STATE
// The state type required for the traverse library.
// Embeds config.TreeConfig so configurations can be used.
// Stores additional data for traversal
type TreeTraversalState struct {
	config.TreeConfigType

	// index to be assigned to next path in traversal
	indx int
}
func (self *TreeTraversalState) NextIndx() int {
	res := self.indx
	self.indx++
	return res
}


// ---- TREE NODE AND NODE LIST
// Reich pathlib.Path wrapper for additional metadata
// A TreeNode may actually refer to multiple actual paths, for
// example through grouping. For convenience, let us refer to each
// TreeNode as a group and consider "single-entry group" to be
// equivalent to a "path".
type TreeNode struct {
	// Representative path
	Path * pathlib.Path

	// Number of actual paths
	Count int

	// Order of appearence in path list.
	Indx int

	Parent *TreeNode
	children TreeNodeList
}

// Fetch children if exists
// Return:
//   if leaf node, return empty array but no error
//   if directory, return child list
//   if directory, but expanding children returns error, return nil and error
func (self *TreeNode) Children(state *TreeTraversalState) (TreeNodeList, error) {
	if self.children != nil { return self.children, nil }
	if !self.Path.IsDir() {
		self.children = TreeNodeList{}
	} else if childPaths , err := self.Path.List(pathlib.DefaultListOptions()); err == nil {
		self.children = process_path_list(childPaths, state)
	} else {
		return nil, err
	}
	for i := range self.children {
		self.children[i].Parent = self
	}
	return self.children, nil
}


// relevant list types
type TreeNodeList []*TreeNode;
type PathList []*pathlib.Path


// Create a simple tree node from a path with given index
func TreeNodeFromPath(path *pathlib.Path, indx int) *TreeNode {
	return &TreeNode{
		Path:  path,
		Count: 1,
		Indx:  indx,
	}
}

// create node list from pathlist
func TreeNodeListFromPathList(paths PathList, state *TreeTraversalState) TreeNodeList {
	nodes := make(TreeNodeList, len(paths))
	for i, path := range paths {
		nodes[i] = TreeNodeFromPath(path, state.NextIndx())
	}
	return nodes
}


// Group nodes based on matched regex.
// Keeps the earliest entry
func (self TreeNodeList) GroupRegex(regexes []*regexp.Regexp) TreeNodeList {
	bucket := make(map[string]*TreeNode)
	result := make(TreeNodeList, 0, len(self))
	for _, node := range self {
		if regex, match := utils.MatchingRegexPath(node.Path, regexes); match {
			key := regex.String()
			if parent, ok := bucket[key]; ok {
				parent.Count++
			} else {
				node.Count = 1
				bucket[key] = node
				result = append(result, node)
			}
		} else {
			result = append(result, node)
		}
	}
	return result
}

// Sort nodes. Directories first, then by index.
func (self TreeNodeList) Sort() TreeNodeList {
	result := slices.Clone(self)
	sort.Slice(result, func(i, j int) bool {
		if result[i].Path.IsDir() == result[j].Path.IsDir() {
			return result[i].Indx < result[j].Indx
		}
		return result[i].Path.IsDir()
	})
	return result
}


// Process list of raw pathlib.Path's and transform them to a list of
// TreeNode's.
// We seperate the logic with utility functions, but the actual
// process follows a single linear path.
func process_path_list(paths PathList, state *TreeTraversalState) TreeNodeList {
	nodes := TreeNodeListFromPathList(paths, state)
	// remove ignore regexes
	nodes = slices.DeleteFunc(nodes, func(node *TreeNode) bool {
		_, match := utils.MatchingRegexPath(node.Path, state.IgnoreRegexs)
		return match
	})
	// remove hidden files unless required
	if !state.All {
		nodes = slices.DeleteFunc(nodes, func(node *TreeNode) bool {
			return strings.HasPrefix(node.Path.Base(), ".")
		})
	}
	// group regexes
	nodes = nodes.GroupRegex(state.GroupRegexs)
	if state.DirsOnly {
		nodes = slices.DeleteFunc(nodes, func(node *TreeNode) bool {
			return !node.Path.IsDir()
		})
	}
	// sort in default order
	nodes = nodes.Sort()
	return nodes
}


// Wrapper for DFS
func tree_children(node *TreeNode, state *TreeTraversalState) ([]*TreeNode, error) {
	return node.Children(state)
}

// Build Tree and return the root
func BuildTree(
	rootPath *pathlib.Path,
	config config.TreeConfigType,
) (*TreeNode, error) {
	state := &TreeTraversalState{
		TreeConfigType: config,
	}
	root := TreeNodeFromPath(rootPath, state.NextIndx())
	if err := core.DFS(root, state, tree_children, nil, nil); err !=  nil {
		return nil, err
	}
	return root, nil
}
