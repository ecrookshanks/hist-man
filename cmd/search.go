/*
Copyright © 2025 Ed Crookshanks ed.crookshanks@gmail.com
*/
package cmd

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ecrookshanks/hist-man/hist"

	"github.com/spf13/cobra"
)

var showAll bool
var searchUnique bool
var searchDuplicates bool
var caseInsensitive bool
var useRegex bool

// searchCmd represents the search command
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "search the history list for a specific string",
	Long: `Search the history file for a specific string.
	If found, the entire line will be returned.
	By default, ONLY the first instance will be returned. the "--all" 
	or "-a" argument will return all instances.
    A slight performance gain can if the user chooses to search either the
    list of unique entries or the list of duplicate entries.  These options
	are via the "-u" and "-d" flags, respectively.

	for example:

	hist-man search dnf    		// returns the first instance of the command with dnf if it.
	hist-man search -a dnf 		// returns all the instances of the dnf command.
	hist-man search -au dnf		// returns all the instances of dnf from the unique entries.
	hist-man search -i DnF		// returns the first instance of case insensitive DnF
	hist-man search -r "^git (pull|push)"	// returns the first instance matching the regular expression.
	
	`,
	Run: runHandler,
}

func runHandler(cmd *cobra.Command, args []string) {
	toSearch := args[0]

	if toSearch == "" {
		fmt.Println("You must specify a search term")
		return
	}

	matches, err := newMatcher(toSearch, useRegex, caseInsensitive)
	if err != nil {
		fmt.Println("Invalid regular expression:", err)
		return
	}

	var foundLines []string
	var searchSource []string

	descriptive := ""
	if caseInsensitive {
		descriptive = " (case insensitive)"
	}

	fmt.Println("SEARCH: looking for \"" + toSearch + "\" in history file" + descriptive + ".")
	results, err := hist.GetBashFileStats()
	if err != nil {
		fmt.Println("Error getting bash history stats!")
		return
	}

	if searchUnique {
		searchSource = results.UniqueVals
	} else if searchDuplicates {
		searchSource = results.DupVals
	} else {
		searchSource = results.All
	}

	for _, lineVal := range searchSource {
		if matches(lineVal) {
			if !showAll {
				fmt.Println("Found first match!")
				fmt.Println("Full Line: " + lineVal)
				return
			}
			foundLines = append(foundLines, lineVal)
		}
	}
	if showAll && len(foundLines) > 0 {
		fmt.Println("Results: \n" + strings.Join(foundLines, "\n"))
		return
	}
	fmt.Println("No match found for " + toSearch)
}

// newMatcher returns a function reporting whether a history line matches the
// search term, which is either a plain substring or a regular expression.
func newMatcher(toMatch string, isRegex bool, ignoreCase bool) (func(line string) bool, error) {
	if isRegex {
		if ignoreCase {
			toMatch = "(?i)" + toMatch
		}
		re, err := regexp.Compile(toMatch)
		if err != nil {
			return nil, err
		}
		return re.MatchString, nil
	}

	if ignoreCase {
		toMatch = strings.ToLower(toMatch)
		return func(line string) bool {
			return strings.Contains(strings.ToLower(line), toMatch)
		}, nil
	}

	return func(line string) bool {
		return strings.Contains(line, toMatch)
	}, nil
}

func init() {
	rootCmd.AddCommand(searchCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// searchCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// searchCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	searchCmd.Flags().BoolVarP(&showAll, "all", "a", false, "Show all instances of search term.")
	searchCmd.Flags().BoolVarP(&searchUnique, "unique", "u", false, "Search only in unique entries.")
	searchCmd.Flags().BoolVarP(&searchDuplicates, "dupes", "d", false, "Search only in duplicate entries.")
	searchCmd.Flags().BoolVarP(&caseInsensitive, "insensitive", "i", false, "Search case-insensitive.")
	searchCmd.Flags().BoolVarP(&useRegex, "regex", "r", false, "Treat the search term as a regular expression.")
}
