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
    "gachh/utils"
)


/******************
 * Options (Type) *
 ******************/
type TreeOpts struct {
    root     string
    showAll  bool
    dirsOnly bool
    ascii    bool
    group    []string
}


/***************************
 * Option Types from Cobra *
 ***************************/
func NewTreeOpts(cmd *cobra.Command, args []string) TreeOpts {
    var opts TreeOpts
    var root string
    var err error

    // root
    if len(args) == 1 {
	root = args[0]
    } else {
	root, err = os.Getwd()
	if err != nil { panic (err) }
    }
    opts.root = root
    opts.showAll, _ = cmd.Flags().GetBool("all")
    opts.dirsOnly, _ = cmd.Flags().GetBool("dirs-only")
    opts.ascii, _ = cmd.Flags().GetBool("ascii")
    opts.group, _ = cmd.Flags().GetStringArray("group")
    return opts
}


/***************
 * Entry Point *
 ***************/
func tree_main(cmd *cobra.Command, args []string) {
    opts := NewTreeOpts(cmd, args)
    print_tree(opts.root, "", opts)
}


/*********************
 * Update Entry List *
 ********************/
/* Update entry list based on options. */
func process_entries(
    directory string,
    entries   []os.DirEntry,
    opts      TreeOpts,
) []os.DirEntry {
    /* Filters */
    // show all
    if !opts.showAll {
	entries = slices.DeleteFunc(entries, func(entry os.DirEntry) bool {
	    return strings.HasPrefix(entry.Name(), ".")
	})
    }
    // directories only
    if opts.dirsOnly {
	entries = slices.DeleteFunc(entries, func(entry os.DirEntry) bool {
	    return !entry.IsDir()
	})
    }
    /* sort */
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
    entries = process_entries(directory, entries, opts)
    totalCnt := len(entries)

    // enumerate and print entries
    for i, entry := range entries {
	isLast := i == totalCnt-1

	var connector string
	var extension string

	if isLast {
	    connector = utils.Alternate(opts.ascii, "`-- ", "└── ")
	    extension = "    "
	} else {
	    connector = utils.Alternate(opts.ascii, "|-- ", "├── ")
	    extension = utils.Alternate(opts.ascii, "|   ", "│   ")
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
    TreeCmd.Flags().StringArrayP("group", "G", nil, "regex patterns to group")
    TreeCmd.Args = cobra.MaximumNArgs(1)  // root
}
