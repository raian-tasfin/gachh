package cmd

/************
 * Packages *
 ************/
import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "slices"
    "github.com/spf13/cobra"
)


/*********
 * Utils *
 *********/
func ternary[T any](cond bool, trueVal, falseVal T) T {
    if cond { return trueVal }
    return falseVal
}


/******************
 * Options (Type) *
 ******************/
type TreeOpts struct {
    showAll  bool
    dirsOnly bool
    ascii    bool
}


/***************************
 * Option Types from Cobra *
 ***************************/
func NewTreeOpts(cmd *cobra.Command) TreeOpts {
    var opts TreeOpts
    opts.showAll, _ = cmd.Flags().GetBool("all")
    opts.dirsOnly, _ = cmd.Flags().GetBool("dirs-only")
    opts.ascii, _ = cmd.Flags().GetBool("ascii")
    return opts
}


/***************
 * Entry Point *
 ***************/
func tree_main(cmd *cobra.Command, args []string) {
    path, err := os.Getwd()
    if err != nil { panic(err) }
    opts := NewTreeOpts(cmd)
    print_tree(path, "", opts)
}


/*********************
 * Update Entry List *
 ********************/
/* Update entry list based on options. */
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


/**************
 * Print Tree *
 **************/
func print_tree(directory string, prefix string, opts TreeOpts) {
    // check directory
    info, err := os.Stat(directory)
    if err != nil || !info.IsDir() { return }

    // Fetch and process entries
    entries, err := os.ReadDir(directory)
    if err != nil { panic(err) }
    entries = process_entries(entries, opts)
    totalCnt := len(entries)

    // enumerate and print entries
    for i, entry := range entries {
	isLast := i == totalCnt-1

	var connector string
	var extension string

	if isLast {
	    connector = ternary(opts.ascii, "`-- ", "└── ")
	    extension = "    "
	} else {
	    connector = ternary(opts.ascii, "|-- ", "├── ")
	    extension = ternary(opts.ascii, "|   ", "│   ")
	}

	suffix := ""
	if entry.IsDir() {
	    suffix = "/"
	}

	fmt.Println(prefix + connector + entry.Name() + suffix)

	if entry.IsDir() {
	    childPath := filepath.Join(directory, entry.Name())
	    print_tree(childPath, prefix + extension, opts)
	}
    }
}


/****************************
 * Exportable Cobra Command *
 ****************************/
var TreeCmd = &cobra.Command{
    Use: "tree",
    Run: tree_main,
}


/********
 * Init *
 ********/
func init() {
    /* Flags */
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
    TreeCmd.Flags().BoolP(
	"ascii",
	"A",
	false,
	"Print ascii characters for connectors.",
    )
}
