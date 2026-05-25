package history

import (
	"fmt"
	"io"
	"strconv"
)

var historyStack []string

func HandleHistory(stdout, stderr io.Writer, args []string) error {
	n := len(historyStack)

	if len(args) > 0 {
		num, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}

		n = num
	}

	for i := max(len(historyStack)-n, 0); i < len(historyStack); i++ {
		fmt.Fprintln(stdout, i+1, historyStack[i])
	}

	return nil
}

func AddToHistory(cmd string) {
	historyStack = append(historyStack, cmd)
}

func Get(index int) (string, bool) {
	if index < 0 || index >= len(historyStack) {
		return "", false
	}

	return historyStack[index], true
}

func Len() int {
	return len(historyStack)
}