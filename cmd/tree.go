package cmd

/************
 * Packages *
 ************/
import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"gachh/config"
	"gachh/utils"

	"github.com/fatih/color"
	"github.com/jeftadlvw/go-pathlib"
	"github.com/spf13/cobra"
)

/***********
 * Colours *
***********/
// in sequence of application
var NotificationColour = color.New(color.FgHiBlack)
var DiColour = color.New(color.FgBlue, color.Bold)
var LnColour = color.New(color.FgCyan, color.Bold)
var TrColour = color.New(color.FgRed, color.Bold)
var ExColour = color.New(color.FgGreen, color.Bold)
var DirGroupColour = color.New(color.FgMagenta, color.Bold)
var GroupColour = color.New(color.FgYellow)



/*******************
 * Path Operations *
 *******************/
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


/***************
* Entry Point *
***************/
func TreeMain(cmd *cobra.Command, args []string) error {
    config.TreeConfig.Root = get_root(args)
    if !config.TreeConfig.Root.Exists() {
	fmt.Printf("Root \"%s\" does not exist. Abort.\n", config.TreeConfig.Root.String())
	return os.ErrNotExist
    }
    print_tree(config.TreeConfig.Root, "")
    return nil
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

/* Update entry list based on options. */
func process_entries(
    directory *pathlib.Path,
    rawEntries []*pathlib.Path,
) []TreeEntry {
    /* Ignore patterns */
    rawEntries = slices.DeleteFunc(rawEntries, func(entry *pathlib.Path) bool {
	_, match := utils.MatchingRegexPath(entry, config.TreeConfig.Ignore)
	return match
    })

    /* Group to TreeEntry-s */
    bucket := make(map[string]TreeEntry) // regex: entry
    for _, regex := range config.TreeConfig.Group {
	bucket[regex] = TreeEntry{}
    }
    for i, rawEntry := range rawEntries {
	if regex, match := utils.MatchingRegexPath(rawEntry, config.TreeConfig.Group); match {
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
    if !config.TreeConfig.All {
	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
	    return strings.HasPrefix(entry.path.Base(), ".")
	})
    }
    // directories only
    if config.TreeConfig.DirsOnly {
	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
	    return !entry.path.IsDir()
	})
    }
    /* sort */
    sort.Slice(entries, func(i, j int) bool {
	// directories first
	if entries[i].path.IsDir() != entries[j].path.IsDir() { return entries[i].path.IsDir()}
	// names
	lowerI := strings.ToLower(entries[i].path.Base())
	lowerJ := strings.ToLower(entries[j].path.Base())
	return lowerI < lowerJ
    })
    return entries
}


/**************
 * Print Tree *
**************/
func print_entry(
    entry TreeEntry,
    prefix string,
    connector string,
    suffix string,
) {
    entryString := entry.path.Base()
    repeatNotification := NotificationColour.Sprintf("[%d similar files]", entry.count)

    // dir, symlink, tar
    if entry.path.IsDir() { entryString = DiColour.Sprintf("%s", entryString) }
    if entry.path.IsSymlink() { entryString = LnColour.Sprintf("%s", entryString) }
    if entry.path.Extension() == ".tar" { entryString = TrColour.Sprintf("%s", entryString) }

    // executable
    info, err := entry.path.Stat()
    if err != nil { panic(err) }
    if info.Mode()&0111 != 0 { entryString = ExColour.Sprintf("%s", entryString) }

    // group and dir group
    if entry.count > 1 {
	if entry.path.IsDir() {
	    entryString = DirGroupColour.Sprintf("%s", entryString)
	} else {
	    entryString = GroupColour.Sprintf("%s", entryString)
	}
    }

    printString := prefix + connector + entryString + suffix
    if entry.count > 1 {
	printString += " " + repeatNotification
    }
    fmt.Println(printString)

}


func print_tree(directory *pathlib.Path, prefix string) {
    // check directory
    if !directory.IsDir() { return }

    // Fetch raw entries
    rawEntries, err := directory.List(pathlib.DefaultListOptions())
    if err != nil { panic(err) }

    // Get processed TreeEntries
    entries := process_entries(directory, rawEntries)
    totalCnt := len(entries)

    // enumerate and print entries
    for i, entry := range entries {
	isLast := i == totalCnt-1

	var connector string
	var extension string

	if isLast {
	    connector = utils.Alternate(config.TreeConfig.Ascii, "`-- ", "└── ")
	    extension = "    "
	} else {
	    connector = utils.Alternate(config.TreeConfig.Ascii, "|-- ", "├── ")
	    extension = utils.Alternate(config.TreeConfig.Ascii, "|   ", "│   ")
	}

	suffix := ""
	if entry.path.IsDir() { suffix = "/" }

	printstr := prefix + connector + entry.path.Base() + suffix
	if entry.count > 1 {
	    printstr = fmt.Sprintf("%s [%d similar files]", printstr, entry.count)
	}
	print_entry(entry, prefix, connector, suffix)

	if entry.path.IsDir() {
	    childPath := directory.JoinStrings(entry.path.Base())
	    print_tree(childPath, prefix + extension)
	}
    }
}
