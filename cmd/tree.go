package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "slices"
    "github.com/spf13/cobra"
)


type TreeOpts struct {
    showAll bool
    dirsOnly bool
}

func NewTreeOpts(cmd *cobra.Command) TreeOpts {
    var opts TreeOpts
    opts.showAll, _ = cmd.Flags().GetBool("all")
    opts.dirsOnly, _ = cmd.Flags().GetBool("dirs-only")
    return opts
}

func tree_main(cmd *cobra.Command, args []string) {
    path, err := os.Getwd()
    if err != nil { panic(err) }
    opts := NewTreeOpts(cmd)
    print_tree(path, "", opts)
}

func process_entries(entries []os.DirEntry, opts TreeOpts) []os.DirEntry {
    // filter
    if !opts.showAll {
	entries = slices.DeleteFunc(entries, func(entry os.DirEntry) bool {
	    return strings.HasPrefix(entry.Name(), ".")
	})
    }
    if opts.dirsOnly {
	entries = slices.DeleteFunc(entries, func(entry os.DirEntry) bool {
	    return !entry.IsDir()
	})
    }
    // sort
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
    return entries
}

func print_tree(directory string, prefix string, opts TreeOpts) {
    // check directory
    info, err := os.Stat(directory)
    if err != nil || !info.IsDir() { return }

    // Fetch and process entries
    entries, err := os.ReadDir(directory)
    if err != nil { panic(err) }
    entries = process_entries(entries, opts)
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
	    print_tree(childPath, prefix+extension, opts)
	}
    }
}

var TreeCmd = &cobra.Command{
    Use: "tree",
    Run: tree_main,
}

func init() {
    TreeCmd.Flags().BoolP(
	"all",
	"a",
	false,
	"show hidden files",
    )

    TreeCmd.Flags().BoolP(
	"dirs-only",
	"d",
	false,
	"show directories only",
    )
}
