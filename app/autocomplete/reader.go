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
	tabCnt := 0

	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}

		switch b {
		case '\n', '\r':
			fmt.Print("\r\n")
			return buf.String(), nil

		case '\t':
			target, matches, lcp := GetCompletions(buf.String())

			// fmt.Println(target, matches, lcp)

			if len(matches) == 0 {
				fmt.Print("\a")
				tabCnt = 0
				continue
			}

			if len(matches) == 1 {
				completed := matches[0]
				suffix := completed[len(target):]

				if !strings.HasSuffix(completed, string(os.PathSeparator)) {
					suffix += " "
				}

				buf.WriteString(suffix)

				fmt.Print(suffix)
				tabCnt = 0
				continue
			}

			if len(lcp) > len(target) {
				suffix := lcp[len(target):]
				buf.WriteString(suffix)
				fmt.Print(suffix)
				tabCnt = 0
				continue
			}

			tabCnt++
			if tabCnt == 1 {
				fmt.Print("\a")
			} else {
				fmt.Printf("\r\n%s", strings.Join(matches, "  "))
				fmt.Printf("\r\n$ %s", buf.String())
				tabCnt = 0
			}

		case 127, 8:
			s := buf.String()
			if len(s) > 0 {
				buf.Reset()
				buf.WriteString(s[:len(s)-1])
				fmt.Print("\b \b")
			}

		default:
			tabCnt = 0
			buf.WriteByte(b)
			fmt.Printf("%c", b)
		}
	}
}
