package completion

import (
	"fmt"
	"io"
	"strings"
)

var registry = make(map[string]string)

func Lookup(command string) (string, bool) {
	v, ok := registry[command]
	return v, ok
}

func HandleComplete(stdout io.Writer, stderr io.Writer, args []string) error {
	flags := map[string][]string{}

	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") && len(args[i]) > 1 {
			switch args[i][1] {
			case 'p':
				if i+1 >= len(args) {
					return fmt.Errorf("complete: -p requires an argument")
				}
				flags["p"] = []string{args[i+1]}
				i++

			case 'C':
				if i+2 >= len(args) {
					return fmt.Errorf("complete: -C requires two arguments")
				}
				flags["C"] = []string{args[i+1], args[i+2]}
				i += 2

			case 'r':
				if i+1 >= len(args) {
					return fmt.Errorf("complete: -r requires an argument")
				}
				flags["r"] = []string{args[i+1]}
				i++

			default:
				return fmt.Errorf("complete: -%c: invalid option", args[i][1])
			}
		}
	}

	if val, ok := flags["p"]; ok {
		targetName := val[0]
		if value, ok := registry[targetName]; ok {
			fmt.Fprintf(stdout, "complete -C '%s' %s\n", value, targetName)
		} else {
			fmt.Fprintf(stdout, "complete: %s: no completion specification\n", targetName)
		}

		return nil
	}

	if val, ok := flags["C"]; ok {
		completionCommand := val[0]
		targetName := val[1]
		registry[targetName] = completionCommand

		return nil
	}

	if val, ok := flags["r"]; ok {
		delete(registry, val[0])

		return nil
	}

	return nil
}
