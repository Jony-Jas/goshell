package autocomplete

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/executor"
)

func GetCompletions(prefix string) ([]string, string) {
	matchSet := make(map[string]struct{})

	for cmd := range executor.BuiltinNames {
		if strings.HasPrefix(cmd, prefix) {
			matchSet[cmd] = struct{}{}
		}
	}

	pathEnv := os.Getenv("PATH")
	paths := filepath.SplitList(pathEnv)

	for _, dir := range paths {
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

	var matches []string
	for cmd := range matchSet {
		matches = append(matches, cmd)
	}
	slices.Sort(matches)

	lcp := longestCommonPrefix(matches)

	return matches, lcp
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