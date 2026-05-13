package autocomplete

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/executor"
	"github.com/codecrafters-io/shell-starter-go/app/executor/completion"
)

func GetCompletions(commandLine string) (string, []string, string) {

	if strings.Contains(commandLine, " ") {
	commandName := strings.SplitN(commandLine, " ", 2)[0]

	target := currentWord(commandLine)
	previous := findPreviousWord(commandLine)

	if matches := collectScriptMatches(commandLine, commandName, target, previous); len(matches) > 0 {
		return target, matches, longestCommonPrefix(matches)
	}
}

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

	dir, base := filepath.Split(prefix)

	readDir := dir
	if readDir == "" {
		readDir = "."
	}

	entries, err := os.ReadDir(readDir)
	if err != nil {
		return []string{}
	}

	for _, entry := range entries {
		name := entry.Name()
		
		if strings.HasPrefix(name, base) {
			fullMatch := dir + name
			
			if entry.IsDir() {
				fullMatch += string(os.PathSeparator)
			}
			
			matches = append(matches, fullMatch)
		}
	}

	slices.Sort(matches)

	return matches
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

func currentWord(commandLine string) string {
	i := strings.LastIndex(commandLine, " ")
	if i == -1 {
		return commandLine
	}

	return commandLine[i+1:]
}

func findPreviousWord(commandLine string) string {
	currentPos := strings.LastIndex(commandLine, " ")
	if currentPos <= 0 {
		return ""
	}

	beforeCurrent := strings.TrimRight(commandLine[:currentPos], " ")
	if beforeCurrent == "" {
		return ""
	}

	prevPos := strings.LastIndex(beforeCurrent, " ")
	if prevPos == -1 {
		return beforeCurrent
	}

	return beforeCurrent[prevPos+1:]
}

func collectScriptMatches(commandLine, commandName, current, previous string) []string {
	script, ok := completion.Lookup(commandName)
	if !ok {
		return nil
	}

	cmd := exec.Command(
		script,
		commandName,
		current,
		previous,
	)

	cmd.Env = append(
		os.Environ(),
		"COMP_LINE="+commandLine,
		fmt.Sprintf("COMP_POINT=%d", len(commandLine)),
	)

	out, err := cmd.Output()

	if err != nil {
		return nil
	}

	text := strings.TrimRight(string(out), "\r\n")
	if text == "" {
		return nil
	}

	return strings.Split(text, "\n")
}