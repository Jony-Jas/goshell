package declare

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

var declareStore = map[string]string{}

func HandleDeclare(stdout, stderr io.Writer, args []string) error {
	if len(args) == 0 {
		return nil
	}

	if args[0] == "-p" {
		if len(args) != 2 {
			_, err := fmt.Fprintln(stderr, "declare: invalid arguments")
			return err
		}

		name := args[1]
		value, ok := declareStore[name]
		if !ok {
			fmt.Fprintf(stdout, "declare: %s: not found\n", name)
			return nil
		}

		fmt.Fprintf(stdout, "declare -- %s=%s\n", name, strconv.Quote(value))
		return nil
	}

	name, value, ok := strings.Cut(args[0], "=")
	if !ok || !isValidIdentifier(name) {
		fmt.Fprintf(
			stderr,
			"declare: `%s': not a valid identifier\n",
			args[0],
		)
		return nil
	}

	declareStore[name] = value
	return nil
}

func isValidIdentifier(name string) bool {
	if name == "" {
		return false
	}

	first := rune(name[0])

	if !(first == '_' ||
		(first >= 'a' && first <= 'z') ||
		(first >= 'A' && first <= 'Z')) {
		return false
	}

	for _, ch := range name[1:] {
		if !(ch == '_' ||
			(ch >= 'a' && ch <= 'z') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9')) {
			return false
		}
	}

	return true
}

func Get(name string) (string, bool) {
	value, ok := declareStore[name]
	return value, ok
}