package cmd

/************
 * Packages *
 ************/
import (
	// "fmt"
	"os"
	// "regexp"
	// "slices"
	// "sort"
	// "strings"

	"gachh/config"
	// "gachh/utils"

	// "github.com/fatih/color"
	// "github.com/jeftadlvw/go-pathlib"
	"github.com/jeftadlvw/go-pathlib"
	"github.com/kr/pretty"
	"github.com/spf13/cobra"
)

// /***********
//  * Colours *
// ***********/
// // in sequence of application
// var NotificationColour = color.New(color.FgHiBlack)
// var DiColour = color.New(color.FgBlue, color.Bold)
// var LnColour = color.New(color.FgCyan, color.Bold)
// var TrColour = color.New(color.FgRed, color.Bold)
// var ExColour = color.New(color.FgGreen, color.Bold)
// var DirGroupColour = color.New(color.FgMagenta, color.Bold)
// var GroupColour = color.New(color.FgYellow)

// /***************************
// * Option Types from Cobra *
// ***************************/
// type TreeOpts struct {
//     root     *pathlib.Path
//     showAll  bool
//     dirsOnly bool
//     ascii    bool
//     nocolor  bool
//     group    []string
//     ignore   []string
// }

// func NewTreeOpts(cmd *cobra.Command, args []string) TreeOpts {
//     var opts    TreeOpts
//     var rootstr string
//     var err     error

//     // root
//     if len(args) == 1 {
//	rootstr = args[0]
//     } else {
//	rootstr, err = os.Getwd()
//	if err != nil { panic (err) }
//     }
//     opts.root = pathlib.NewPath(rootstr)
//     opts.showAll, _ = cmd.Flags().GetBool("all")
//     opts.dirsOnly, _ = cmd.Flags().GetBool("dirs-only")
//     opts.ascii, _ = cmd.Flags().GetBool("ascii")
//     opts.nocolor, _ = cmd.Flags().GetBool("no-color")
//     opts.group, _ = cmd.Flags().GetStringArray("group")
//     opts.ignore, _ = cmd.Flags().GetStringArray("ignore")
//     return opts
// }

/***************
 * Entry Point *
 ***************/
// func tree_main(cmd *cobra.Command, args []string) {
//     opts := NewTreeOpts(cmd, args)
//     color.NoColor = opts.nocolor
//     print_tree(opts.root, "", opts)
// }
/***************
* Entry Point *
***************/
func get_root(args []string) *pathlib.Path {
    var rootstr string
    var err error

    // ensure root str has correct path string
    if len(args) == 1 {
	rootstr = args[0]
    } else {
	rootstr, err = os.Getwd()
	if err != nil { panic (err) }
    }
    return pathlib.NewPath(rootstr)
}

func TreeMain(cmd *cobra.Command, args []string) error {
    config.TreeConfig.Root = get_root(args)
    pretty.Println(config.TreeConfig)
    return nil
}


// /*********************
//  * Update Entry List *
// ********************/
// /* Reich pathlib.Path wrapper for additional metadata */
// type TreeEntry struct {
//     path *pathlib.Path
//     count int
//     indx  int
// }


// /* Check if string matches any regex */
// func matching_regex(str string, regexes []string) (string, bool) {
//     for _, regex := range regexes {
//	match, err := regexp.MatchString(regex, str)
//	if err != nil { panic(err) }
//	if match { return regex, true }
//     }
//     return "", false
// }

// func matching_regex_path(path *pathlib.Path, regexes []string) (string, bool) {
//     for _, regex := range regexes {
//	match, err := regexp.MatchString(regex, path.Base())
//	if err != nil { panic(err) }
//	if match { return regex, true }
//	match, err = regexp.MatchString(regex, path.String())
//	if err != nil { panic(err) }
//	if match { return regex, true }
//     }
//     return "", false
// }

// /* Update entry list based on options. */
// func process_entries(
//     directory *pathlib.Path,
//     rawEntries []*pathlib.Path,
//     opts      TreeOpts,
// ) []TreeEntry {
//     /* Ignore patterns */
//     rawEntries = slices.DeleteFunc(rawEntries, func(entry *pathlib.Path) bool {
//	_, match := matching_regex_path(entry, opts.ignore)
//	return match
//     })

//     /* Group to TreeEntry-s */
//     bucket := make(map[string]TreeEntry) // regex: entry
//     for _, regex := range opts.group {
//	bucket[regex] = TreeEntry{}
//     }
//     for i, rawEntry := range rawEntries {
//	if regex, match := matching_regex_path(rawEntry, opts.group); match {
//	    bucket[regex] = TreeEntry {
//		path: rawEntry,
//		count: bucket[regex].count + 1,
//		indx: i,
//	    }
//	} else {
//	    bucket[rawEntry.String()] = TreeEntry {
//		path: rawEntry,
//		count: 1,
//		indx: i,
//	    }
//	}
//     }
//     /* Convert to list */
//     entries := make([]TreeEntry, 0, len(bucket))
//     for _, bucketEntry := range bucket {
//	if bucketEntry.count == 0 {
//	    continue
//	}
//	entries = append(entries, bucketEntry)
//     }
//     sort.Slice(entries, func(i, j int) bool {
//	return entries[i].indx < entries[j].indx
//     })


//     /* Filters */
//     // show all
//     if !opts.showAll {
//	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
//	    return strings.HasPrefix(entry.path.Base(), ".")
//	})
//     }
//     // directories only
//     if opts.dirsOnly {
//	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
//	    return !entry.path.IsDir()
//	})
//     }
//     /* sort */
//     sort.Slice(entries, func(i, j int) bool {
//	// directories first
//	if entries[i].path.IsDir() != entries[j].path.IsDir() { return entries[i].path.IsDir()}
//	// names
//	lowerI := strings.ToLower(entries[i].path.Base())
//	lowerJ := strings.ToLower(entries[j].path.Base())
//	return lowerI < lowerJ
//     })
//     return entries
// }


// /**************
//  * Print Tree *
// **************/
// func print_entry(
//     entry TreeEntry,
//     prefix string,
//     connector string,
//     suffix string,
//     opts TreeOpts,
// ) {
//     entryString := entry.path.Base()
//     repeatNotification := NotificationColour.Sprintf("[%d similar files]", entry.count)

//     // dir, symlink, tar
//     if entry.path.IsDir() { entryString = DiColour.Sprintf("%s", entryString) }
//     if entry.path.IsSymlink() { entryString = LnColour.Sprintf("%s", entryString) }
//     if entry.path.Extension() == ".tar" { entryString = TrColour.Sprintf("%s", entryString) }

//     // executable
//     info, err := entry.path.Stat()
//     if err != nil { panic(err) }
//     if info.Mode()&0111 != 0 { entryString = ExColour.Sprintf("%s", entryString) }

//     // group and dir group
//     if entry.count > 1 {
//	if entry.path.IsDir() {
//	    entryString = DirGroupColour.Sprintf("%s", entryString)
//	} else {
//	    entryString = GroupColour.Sprintf("%s", entryString)
//	}
//     }

//     printString := prefix + connector + entryString + suffix
//     if entry.count > 1 {
//	printString += " " + repeatNotification
//     }
//     fmt.Println(printString)

// }


// func print_tree(directory *pathlib.Path, prefix string, opts TreeOpts) {
//     // check directory
//     if !directory.IsDir() { return }

//     // Fetch raw entries
//     rawEntries, err := directory.List(pathlib.DefaultListOptions())
//     if err != nil { panic(err) }

//     // Get processed TreeEntries
//     entries := process_entries(directory, rawEntries, opts)
//     totalCnt := len(entries)

//     // enumerate and print entries
//     for i, entry := range entries {
//	isLast := i == totalCnt-1

//	var connector string
//	var extension string

//	if isLast {
//	    connector = utils.Alternate(opts.ascii, "`-- ", "└── ")
//	    extension = "    "
//	} else {
//	    connector = utils.Alternate(opts.ascii, "|-- ", "├── ")
//	    extension = utils.Alternate(opts.ascii, "|   ", "│   ")
//	}

//	suffix := ""
//	if entry.path.IsDir() { suffix = "/" }

//	printstr := prefix + connector + entry.path.Base() + suffix
//	if entry.count > 1 {
//	    printstr = fmt.Sprintf("%s [%d similar files]", printstr, entry.count)
//	}
//	print_entry(entry, prefix, connector, suffix, opts)

//	if entry.path.IsDir() {
//	    childPath := directory.JoinStrings(entry.path.Base())
//	    print_tree(childPath, prefix + extension, opts)
//	}
//     }
// }


// /****************************
//  * Exportable Cobra Command *
//  ****************************/
// var TreeCmd = &cobra.Command{
//     Use: "tree",
//     Run: tree_main,
// }


// /********
//  * Init *
//  ********/
// func init() {
//     /* Flags */
//     TreeCmd.Flags().BoolP(
//	"all",
//	"a",
//	false,
//	"show hidden files",
//     )
//     TreeCmd.Flags().BoolP(
//	"dirs-only",
//	"d",
//	false,
//	"show directories only",
//     )
//     TreeCmd.Flags().BoolP(
//	"ascii",
//	"A",
//	false,
//	"Print ascii characters for connectors.",
//     )
//     TreeCmd.Flags().BoolP(
//	"no-color",
//	"N",
//	false,
//	"Show entries in colour.",
//     )
//     TreeCmd.Flags().StringArrayP("group", "G", nil, "regex patterns to group")
//     TreeCmd.Flags().StringArrayP("ignore", "I", nil, "regex patterns to ignore.")
//     TreeCmd.Args = cobra.MaximumNArgs(1)  // root
// }
