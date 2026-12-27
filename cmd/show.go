/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/ecrookshanks/hist-man/hist"
	"github.com/spf13/cobra"
)

type ShowOptions struct {
	showBeginning   bool
	showLatest      bool
	showCount       int
	showDup         bool
	showUniqueVals  bool
	showAll         bool
	showMaxDup      bool
	showLineNumbers bool
}

func NewShowOptions() *ShowOptions {
	return &ShowOptions{
		showAll: true,
	}
}

var longDesc string = `Show a subset of entries in the bash (or zsh) history file. For example:

		hist-man show 			// show all the entries in the file.
		hist-man show -b		// show the beginning (oldest) 10 entries.
		hist-man show -n		// show the last (most recent) 10 entries.
		hist-man show -n -c 20	// show the last 20 entries in the file.
		hist-man show -u 		// show the unique entries.
		hist-man show -d		// show only the duplicated entries.
		hist-man show -dm		// show the single most duplicated entry.
		hist-man show -l		// include line numbers (combines with the flags above).
		hist-man show -dl		// duplicated entries with the line number of the latest one.

		** potential additions **
		hist-man show -dn		// show the 10 latest duplicated entries.
		hist-man show -un		// show the 10 latest unique entries.
		
`

// showCmd represents the show command
func CreateShowCmd() *cobra.Command {

	o := NewShowOptions()

	var showCmd = &cobra.Command{

		Use:   "show",
		Short: "Show a selected set of entries in the history file.",
		Long:  longDesc,
		Run:   mainCommandHandler(o),
	}
	showCmd.Flags().BoolVarP(&o.showBeginning, "beginning", "b", false, "Show the beginning entries (default 10).")
	showCmd.Flags().BoolVarP(&o.showLatest, "latest", "n", false, "Show the most recent entries (default 10).")
	showCmd.Flags().IntVarP(&o.showCount, "count", "c", 10, "The number of entries to show")
	showCmd.Flags().BoolVarP(&o.showDup, "dupes", "d", false, "Show the duplicate entries.")
	showCmd.Flags().BoolVarP(&o.showUniqueVals, "unique", "u", false, "Show unique entries.")
	showCmd.Flags().BoolVarP(&o.showMaxDup, "max-dup", "m", false, "(use with -d) Show the maximum duplicated entry")
	showCmd.Flags().BoolVarP(&o.showLineNumbers, "line-numbers", "l", false, "Show the original line number of each entry.")

	return showCmd
}

// formatEntry prefixes the entry with its line number when withNum is set.
func formatEntry(line string, num int, withNum bool) string {
	if !withNum {
		return line
	}
	return fmt.Sprintf("%6d  %s", num, line)
}

// sortByLastLine returns a copy of entries in ascending line number order.
func sortByLastLine(entries []string, lastLine map[string]int) []string {
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b string) int {
		return cmp.Compare(lastLine[a], lastLine[b])
	})
	return sorted
}

func mainCommandHandler(o *ShowOptions) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {

		results, err := hist.GetBashFileStats()
		if err != nil {
			fmt.Println("Error getting history content!")
			return
		}
		fmt.Println("**** HISTORY RESULTS ****")

		if o.showBeginning {
			fmt.Printf("*** Oldest %d enties:\n", o.showCount)
			for i, ln := range results.All[0:o.showCount] {
				fmt.Println(formatEntry(ln, i+1, o.showLineNumbers))
			}
			return
		}

		if o.showLatest {
			fmt.Printf("*** Most recent %d entries:\n", o.showCount)
			elements := len(results.All)
			first := elements - o.showCount
			for i, ln := range results.All[first:elements] {
				fmt.Println(formatEntry(ln, first+i+1, o.showLineNumbers))
			}
			o.showAll = false
			return
		}

		if o.showDup {
			if o.showMaxDup {
				maxKey, max := hist.FindMaxDupValueAndName(results.DupCounts)

				fmt.Printf("\"%s\" is the most duplicated entry, total %d repeats", maxKey, max)
				if o.showLineNumbers {
					fmt.Printf(" (last at line %d)", results.LastLine[maxKey])
				}
				o.showAll = false
				return
			}
			fmt.Println("*** All the duplicated entries: ")
			for _, ln := range sortByLastLine(results.DupVals, results.LastLine) {
				fmt.Println(formatEntry(ln, results.LastLine[ln], o.showLineNumbers))
			}
			o.showAll = false
		}

		if o.showUniqueVals {
			fmt.Println("*** All the unique entries:")
			for _, ln := range results.UniqueVals {
				fmt.Println(formatEntry(ln, results.LastLine[ln], o.showLineNumbers))
			}
			o.showAll = false
		}

		//
		//TODO: Is there a better way to have a "default" action? Managing a bool
		// 		seems like a bad idea.
		//
		if o.showAll {
			fmt.Println("All entries in the history file:")
			for i, ln := range results.All {
				fmt.Println(formatEntry(ln, i+1, o.showLineNumbers))
			}
		}
	}
}

func init() {
	rootCmd.AddCommand(CreateShowCmd())

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// showCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// showCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
