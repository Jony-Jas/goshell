package history

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

var historyStack []string

func HandleHistory(stdout, stderr io.Writer, args []string) error {
	if len(args) > 0 && args[0] == "-r" {
		if len(args) != 2 {
			_, err := fmt.Fprintln(stderr, "history: invalid arguments")
			return err
		}
		return LoadFromFile(args[1])
	}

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

func LoadFromFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if line != "" {
			historyStack = append(historyStack, line)
		}
	}

	return scanner.Err()
}