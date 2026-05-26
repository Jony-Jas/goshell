package executor

import (
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/declare"
)

func expandArgs(args []string) []string {
	out := make([]string, 0, len(args))

	for _, arg := range args {
		out = append(out, expandWord(arg))
	}

	return out
}

func expandWord(word string) string {
	if !strings.Contains(word, "$") {
		return word
	}

	var result strings.Builder

	for i := 0; i < len(word); {
		if word[i] != '$' {
			result.WriteByte(word[i])
			i++
			continue
		}

		i++

		start := i

		for i < len(word) {
			ch := word[i]

			if !(ch == '_' ||
				(ch >= 'a' && ch <= 'z') ||
				(ch >= 'A' && ch <= 'Z') ||
				(ch >= '0' && ch <= '9')) {
				break
			}

			i++
		}

		name := word[start:i]

		if value, ok := declare.Get(name); ok {
			result.WriteString(value)
		}
	}

	return result.String()
}