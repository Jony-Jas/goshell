package declare

import (
	"fmt"
	"io"
)

func HandleDeclare(stdout, stderr io.Writer, args []string) error {
	if len(args) > 0 {

		switch args[0] {

		case "-p":
			if len(args) != 2 {
				_, err := fmt.Fprintln(stderr, "declare: invalid arguments")
				return err
			}

			fmt.Fprintf(stdout, "declare: %s: not found\n", args[1])
		}
	}
	return nil
}