package history

import (
	"fmt"
	"io"
	"strconv"
)

var historyStack []string

func HandleHistory(stdout, stderr io.Writer, args []string) error {
	var n = len(historyStack)
	if len(args) > 0 {
		num, err := strconv.Atoi(args[0])

		if err != nil {
			return err;
		}

		n = num
	}

	for i:=len(historyStack)-n; i<len(historyStack)&&i>0;i++{
		fmt.Fprintln(stdout, i+1, historyStack[i])
	}
	
	return nil
}

func AddToHistory(cmd string) {
	historyStack = append(historyStack, cmd)
}