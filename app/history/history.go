package history

import (
	"fmt"
	"io"
)

var historyStack []string

func HandleHistory(stdout, stderr io.Writer, args []string) error {
	
	for i, cmd := range historyStack {
		fmt.Fprintln(stdout, i+1, cmd)
	}
	
	return nil
}

func AddToHistory(cmd string) {
	historyStack = append(historyStack, cmd)
}