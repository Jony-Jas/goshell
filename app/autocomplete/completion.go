package autocomplete

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/executor"
)

func GetCompletions(commandLine string) (string, []string, string) {
	args := strings.Split(commandLine, " ");
	matches := []string{}
	target := ""
	
	if len(args) == 1 {
		target = args[0]
		matches = collectMatches(args[0])
	} else {
		target = args[len(args)-1]
		matches = collectDirMatches(args[len(args)-1])
	}
	
	return target, matches, longestCommonPrefix(matches)
}

func collectMatches(prefix string) []string {
	matchSet := make(map[string]struct{})

	for cmd := range executor.BuiltinNames {
		if strings.HasPrefix(cmd, prefix) {
			matchSet[cmd] = struct{}{}
		}
	}

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			name := entry.Name()
			if strings.HasPrefix(name, prefix) {
				matchSet[name] = struct{}{}
			}
		}
	}

	matches := make([]string, 0, len(matchSet))
	for cmd := range matchSet {
		matches = append(matches, cmd)
	}

	slices.Sort(matches)
	return matches
}

func collectDirMatches(prefix string) []string {
	matches := []string{}
	entries, err := os.ReadDir(".")

	if err != nil {
		return []string{}
	}

	for _, entry := range entries {
		if(strings.HasPrefix(entry.Name(), prefix)) {
			matches = append(matches, entry.Name())
		}
	}

	return matches;
}

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	first, last := strs[0], strs[len(strs)-1]
	i := 0
	for i < len(first) && i < len(last) && first[i] == last[i] {
		i++
	}

	return first[:i]
}
