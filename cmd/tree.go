package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "github.com/spf13/cobra"
)

func tree_main(cmd *cobra.Command, args []string) {
    path, err := os.Getwd()
    if err != nil { panic(err) }
    print_tree(path, "")
}

func print_tree(directory string, prefix string) {
    // check directory
    info, err := os.Stat(directory)
    if err != nil || !info.IsDir() { return }

    // Fetch and sort entries
    entries, err := os.ReadDir(directory)
    if err != nil { panic(err) }

    sort.Slice(entries, func(i, j int) bool {
	// directories first
	if entries[i].IsDir() != entries[j].IsDir() {
	    return entries[i].IsDir()
	}

	// names
	lowerI := strings.ToLower(entries[i].Name())
	lowerJ := strings.ToLower(entries[j].Name())

	return lowerI < lowerJ
    })

    totalCnt := len(entries)

    for i, entry := range entries {
	isLast := i == totalCnt-1

	var connector string
	var extension string

	if isLast {
	    connector = "└── "
	    extension = "    "
	} else {
	    connector = "├── "
	    extension = "│   "
	}

	suffix := ""
	if entry.IsDir() {
	    suffix = "/"
	}

	fmt.Println(prefix + connector + entry.Name() + suffix)

	if entry.IsDir() {
	    childPath := filepath.Join(directory, entry.Name())
	    print_tree(childPath, prefix+extension)
	}
    }
}

var TreeCmd = &cobra.Command{
    Use: "tree",
    Run: tree_main,
}
