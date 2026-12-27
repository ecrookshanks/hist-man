package hist

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/user"
	"regexp"
	"slices"
	"strings"

	"github.com/ecrookshanks/hist-man/shell"
)

type HistResult struct {
	Lines      int
	Size       int64
	Unique     int
	Dups       int
	All        []string
	DupVals    []string
	UniqueVals []string
	DupCounts  map[string]int
	LastLine   map[string]int // 1-based line of each entry's latest occurrence
}

var extHistPrefix = regexp.MustCompile(`^:\s*\d+:\d+;`)

const linux_bash_file = "/.bash_history"
const mac_bash_file = "/.zsh_history"

// stripExtendedPrefix returns the bare command, and whether the line
// was in extended history format.
func stripExtendedPrefix(line string) (string, bool) {
	loc := extHistPrefix.FindStringIndex(line)
	if loc == nil {
		return line, false
	}
	return line[loc[1]:], true
}

func GetBashFileStats() (*HistResult, error) {
	hr := HistResult{}

	file, err := constructCompleteFileName()
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	err = readFileLineByLine(file, &hr)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return &hr, nil
}

func TestHistory(fileName string) (*HistResult, error) {

	hr := HistResult{}
	readFileLineByLine(fileName, &hr)
	return &hr, nil
}

func constructCompleteFileName() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}
	fmt.Printf("\"%s\" is the current detected user.\n", usr.Username)
	dir := usr.HomeDir

	default_shell, err := shell.GetCurrentUserDefaultShell()
	if err != nil {
		return "", err
	}
	fmt.Printf("\"%s\" is the current detected shell.\n", default_shell)

	if strings.Contains(default_shell, "windows") {
		fmt.Println("*** NOTE *** Windows defaults to bash shell - may NOT work")
	}
	if strings.Contains(default_shell, "bash") {
		return dir + linux_bash_file, nil
	} else {
		return dir + mac_bash_file, nil
	}
}

func readFileLineByLine(file string, hr *HistResult) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}

	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	hr.Size = info.Size()

	counts := make(map[string]int)
	lastLine := make(map[string]int)
	lines := []string{}
	dups := []string{}
	uniques := []string{}
	r := bufio.NewReader(f)

	// TODO: neet to account for enhanced line format:
	// : 1797610109:0;brew upgrade gh

	num_lines := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil && err != io.EOF {
			return fmt.Errorf("reading history file: %w", err)
		}
		if err == io.EOF && line == "" {
			break
		}

		line, _ = stripExtendedPrefix(line)
		line = strings.TrimSpace(line)
		// TODO: handle the 'enhanced' format here by stripping of the prefix?
		counts[line]++
		num_lines++
		lastLine[line] = num_lines

		lines = append(lines, line)

		// Manage the dups and unique slices
		if counts[line] == 2 {
			dups = append(dups, line)
			// remove from uniques
			ndex := slices.Index(uniques, line)
			if ndex != -1 {
				uniques = slices.Delete(uniques, ndex, ndex+1)
			}
		}

		if counts[line] == 1 && !slices.Contains(uniques, line) {
			uniques = append(uniques, line)
		}

	}

	hr.Lines = num_lines
	hr.Unique = len(uniques)
	hr.Dups = len(dups)
	hr.All = lines
	hr.DupVals = dups
	hr.UniqueVals = uniques
	hr.DupCounts = counts
	hr.LastLine = lastLine

	return nil

}

func FindMaxDupValueAndName(dups map[string]int) (string, int) {
	numMax := 0
	maxKey := ""
	for k, v := range dups {
		if v > numMax {
			numMax = v
			maxKey = k
		}
	}

	return maxKey, numMax
}
