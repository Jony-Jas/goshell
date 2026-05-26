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
	if !ok || name == "" {
		return fmt.Errorf("invalid declaration")
	}

	declareStore[name] = value
	return nil
}