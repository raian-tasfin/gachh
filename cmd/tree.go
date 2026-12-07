// This defines the tree command.
package cmd

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"

	"rtp.gachh/config"
	"rtp.gachh/utils"

	"github.com/fatih/color"
	"github.com/jeftadlvw/go-pathlib"
	"github.com/spf13/cobra"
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


// Following section contains operations on paths.
// Gets the root directory from the argument list
func get_root(args []string) (*pathlib.Path, error) {
	var rootstr string
	var err error
	// At most one argument is allowed: the root.
	// Unless specified, the working directory is the root.
	// Error:
	//   Invalid or nonexistent root path is an error.
	//   More than one argument is an error, even if the first
	//   argument is a valid path.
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
	if config.TreeConfig.GroupRegexs, err = get_regexes(config.TreeConfig.Ignore, "ignore"); err != nil { return err }

	// Process configurations if required.
	// fatih/color needs to know if to use colours
	color.NoColor = config.TreeConfig.NoColour

	// Run the algorithm to print the tree.
	// FUTURE_POSSIBILITY:
	//   We may isolate the path generation logic and printing
	//   logic. So a core function can be responsible for generating
	//   the path list/tree and seperate functions may be responsible
	//   for printing it in separate ways.
	print_tree(config.TreeConfig.Root, "")
	return nil
}

// Reich pathlib.Path wrapper for additional metadata
// A TreeEntry may actually refer to multiple actual paths, for
// example through grouping. For convenience, let us refer to each
// TreeEntry as a group and consider "single-entry group" to be
// equivalent to a "path".
type TreeEntry struct {
	// Representatative path
	path  *pathlib.Path

	// Number of actual paths
	count int

	// Index of the representative path in the current path-list being
	// used.
	indx  int
}


// Update entry list based on configuraiton
func process_entries(
	directory *pathlib.Path,
	rawEntries []*pathlib.Path,
) []TreeEntry {
	// Remove ignore patterns
	rawEntries = slices.DeleteFunc(rawEntries, func(entry *pathlib.Path) bool {
		_, match := utils.MatchingRegexPath(entry, config.TreeConfig.Ignore)
		return match
	})

	// Group TreeEntry-s
	// Create a map: [group regex] -> TreeEntry
	bucket := make(map[string]TreeEntry)
	// Collect regexes and create emtpy TreeEntry-s from each group.
	for _, regex := range config.TreeConfig.Group {
		bucket[regex] = TreeEntry{}
	}
	// For each raw entry, if a regex matches it, update the TreeEntry
	// corresponding to that regex. Otherwise create a fresh TreeEntry
	// (a non-empty one with actual values.)
	for i, rawEntry := range rawEntries {
		if regex, match := utils.MatchingRegexPath(rawEntry, config.TreeConfig.Group); match {
			bucket[regex] = TreeEntry{
				path:  rawEntry,
				count: bucket[regex].count + 1,
				indx:  i,
			}
			continue
		}
		bucket[rawEntry.String()] = TreeEntry{
			path:  rawEntry,
			count: 1,
			indx:  i,
		}

	}
	// Geneate a list of TreeEntries from that map. Ignore empty dummy
	// TreeEntry-s, i.e. regexes that did not have any matching entry.
	// Return the sorted list based on index, which in this case is
	// equivalent to order of appearence in the list returned by the
	// OS.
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

	// Apply filters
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
	// sort
	sort.Slice(entries, func(i, j int) bool {
		// directories first
		if entries[i].path.IsDir() != entries[j].path.IsDir() {
			return entries[i].path.IsDir()
		}
		// names
		lowerI := strings.ToLower(entries[i].path.Base())
		lowerJ := strings.ToLower(entries[j].path.Base())
		return lowerI < lowerJ
	})
	return entries
}


// The print function
func print_entry(
	entry TreeEntry,
	prefix string,
	connector string,
	suffix string,
) {
	entryString := entry.path.Base()
	repeatNotification := NotificationColour.Sprintf("[%d similar files]", entry.count)

	// dir, symlink, tar
	if entry.path.IsSymlink() {
		entryString = LnColour.Sprintf("%s", entryString)

		if config.TreeConfig.ShowLink {
			target, err := entry.path.ReadSymlinkTarget()
			if err != nil {
				panic(err)
			}

			targetString := target.String()
			if !target.IsAbsolute() {
				target = entry.path.Parent().Join(target)
			}

			absPath, err := target.Resolve()
			if err != nil { panic(err) }
			if !absPath.Exists() {
				targetString = BrokenLnColour.Sprintf("%s", targetString)
			}
			entryString += " -> " + targetString
		}

	} else if entry.path.IsDir() {
		entryString = DiColour.Sprintf("%s", entryString)
	}
	if entry.path.Extension() == ".tar" {
		entryString = TrColour.Sprintf("%s", entryString)
	}

	// executable
	if !entry.path.IsSymlink() {
		info, err := entry.path.Stat()
		if err != nil {
			panic(err)
		}

		if info.Mode()&0111 != 0 {
			entryString = ExColour.Sprintf("%s", entryString)
		}
	}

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
	if !directory.IsDir() {
		return
	}

	// Fetch raw entries
	rawEntries, err := directory.List(pathlib.DefaultListOptions())
	if err != nil {
		panic(err)
	}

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
		if entry.path.IsDir() {
			suffix = "/"
		}

		printstr := prefix + connector + entry.path.Base() + suffix
		if entry.count > 1 {
			printstr = fmt.Sprintf("%s [%d similar files]", printstr, entry.count)
		}
		print_entry(entry, prefix, connector, suffix)

		if entry.path.IsDir() {
			childPath := directory.JoinStrings(entry.path.Base())
			print_tree(childPath, prefix+extension)
		}
	}
}
