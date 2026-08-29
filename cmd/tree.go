package cmd

/************
 * Packages *
 ************/
import (
    "fmt"
    "os"
    "regexp"
    "sort"
    "strings"
    "slices"
    "github.com/spf13/cobra"
    "github.com/chigopher/pathlib"
    "gachh/utils"
)


/******************
 * Options (Type) *
 ******************/
type TreeOpts struct {
    root     *pathlib.Path
    showAll  bool
    dirsOnly bool
    ascii    bool
    group    []string
}


/***************************
 * Option Types from Cobra *
 ***************************/
func NewTreeOpts(cmd *cobra.Command, args []string) TreeOpts {
    var opts    TreeOpts
    var rootstr string
    var err     error

    // root
    if len(args) == 1 {
	rootstr = args[0]
    } else {
	rootstr, err = os.Getwd()
	if err != nil { panic (err) }
    }
    opts.root = pathlib.NewPath(rootstr)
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
/* Reich pathlib.Path wrapper for additional metadata */
type TreeEntry struct {
    path *pathlib.Path
    count int
    indx  int
}


/* Check if string matches any regex */
func matching_regex(str string, regexes []string) (string, bool) {
    for _, regex := range regexes {
	match, err := regexp.MatchString(regex, str)
	if err != nil { panic(err) }
	if match {
	    return regex, true
	}
    }
    return "", false
}


/* Update entry list based on options. */
func process_entries(
    directory *pathlib.Path,
    rawEntries []*pathlib.Path,
    opts      TreeOpts,
) []TreeEntry {
    /* Group to TreeEntry-s */
    bucket := make(map[string]TreeEntry) // regex: entry
    for _, regex := range opts.group {
	bucket[regex] = TreeEntry{}
    }
    for i, rawEntry := range rawEntries {
	if regex, match := matching_regex(rawEntry.Name(), opts.group); match {
	    bucket[regex] = TreeEntry {
		path: rawEntry,
		count: bucket[regex].count + 1,
		indx: i,
	    }
	} else {
	    bucket[rawEntry.String()] = TreeEntry {
		path: rawEntry,
		count: 1,
		indx: i,
	    }
	}
    }
    /* Convert to list */
    entries := make([]TreeEntry, 0, len(bucket))
    for _, bucketEntry := range bucket {
	if bucketEntry.count == 0 {
	    continue
	}
	entries = append(entries, bucketEntry)
    }
    sort.Slice(entries, func(i, j int) bool {
	return entries[i].indx < entries[j].indx
    })


    /* Filters */
    // show all
    if !opts.showAll {
	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
	    return strings.HasPrefix(entry.path.Name(), ".")
	})
    }
    // directories only
    if opts.dirsOnly {
	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
	    isdir, err := entry.path.IsDir()
	    if err != nil { panic(err) }
	    return !isdir
	})
    }
    /* sort */
    sort.Slice(entries, func(i, j int) bool {
	// directories first
	isdirI, err := entries[i].path.IsDir()
	if err != nil { panic(err) }
	isdirJ, err := entries[j].path.IsDir()
	if err != nil { panic(err) }
	if isdirI != isdirJ { return isdirI}
	// names
	lowerI := strings.ToLower(entries[i].path.Name())
	lowerJ := strings.ToLower(entries[j].path.Name())
	return lowerI < lowerJ
    })
    return entries
}


/**************
 * Print Tree *
 **************/
func print_tree(directory *pathlib.Path, prefix string, opts TreeOpts) {
    // check directory
    isdir, err := directory.IsDir()
    if err != nil || !isdir { return }

    // Fetch raw entries
    rawEntries, err := directory.ReadDir()
    if err != nil { panic(err) }

    // Get processed TreeEntries
    entries := process_entries(directory, rawEntries, opts)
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
	isdir, err := entry.path.IsDir()
	if err != nil { panic(err) }
	if isdir { suffix = "/" }

	printstr := prefix + connector + entry.path.Name() + suffix
	if entry.count > 1 {
	    printstr = fmt.Sprintf("%s [%d similar files]", printstr, entry.count)
	}
	fmt.Println(printstr)

	isdir, err = entry.path.IsDir()
	if err != nil { panic(err) }
	if isdir {
	    childPath := directory.Join(entry.path.Name())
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
