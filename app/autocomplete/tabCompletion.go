package autocomplete

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

func ReadLineWithTabCompletion() (string, error) {

	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)

	if err != nil {
		return "", err
	}
	defer term.Restore(fd, oldState)

	reader := bufio.NewReader(os.Stdin)
	var buf strings.Builder

	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}

		switch b{
		case '\n', '\r':
			fmt.Print("\r\n")
			return buf.String(), nil

		case '\t':
			completed := completeBuiltin(buf.String())

			if completed != buf.String() {
				suffix := completed[len(buf.String()):] + " "

				buf.Reset()
				buf.WriteString(completed)
				buf.WriteByte(' ')

				fmt.Print(suffix)
			} else {
				fmt.Print("\a")
			}

		case 127, 8:
			s := buf.String()
			if len(s) > 0 {
				buf.Reset()
				buf.WriteString(s[:len(s)-1])
				fmt.Print("\b \b") //"Backspace Dance"
			}

		default:
			buf.WriteByte(b)
			fmt.Printf("%c", b)
		}
		
	}
}

func completeBuiltin(prefix string) string {
	if(prefix == "ech") {
		return "echo"
	} else if prefix == "exi" {
		return "exit"
	}
	return prefix
}