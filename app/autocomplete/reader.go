package autocomplete

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Jony-Jas/goshell/app/history"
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
	historyIndex := history.Len()

	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}

		if b == 27 {
			b2, err1 := reader.ReadByte()
			b3, err2 := reader.ReadByte()

			if err1 == nil && err2 == nil && b2 == '[' {

				switch b3 {

				// Up arrow
				case 'A':
					if historyIndex > 0 {
						historyIndex--

						if cmd, ok := history.Get(historyIndex); ok {
							clearCurrentLine(buf.String())

							buf.Reset()
							buf.WriteString(cmd)

							fmt.Printf("$ %s", cmd)
						}
					}

					continue

				// Down arrow
				case 'B':
					if historyIndex < history.Len()-1 {
						historyIndex++

						if cmd, ok := history.Get(historyIndex); ok {
							clearCurrentLine(buf.String())

							buf.Reset()
							buf.WriteString(cmd)

							fmt.Printf("$ %s", cmd)
						}
					} else {
						historyIndex = history.Len()

						clearCurrentLine(buf.String())
						buf.Reset()

						fmt.Print("$ ")
					}

					continue
				}
			}
		}

		switch b {
		case '\n', '\r':
			fmt.Print("\r\n")
			return buf.String(), nil

		case '\t':
			target, matches, lcp := GetCompletions(buf.String())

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

func clearCurrentLine(current string) {
	fmt.Print("\r")
	fmt.Print(strings.Repeat(" ", len(current)+2))
	fmt.Print("\r")
}