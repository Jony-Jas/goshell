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
var syncedIndex int

func LoadHistoryFromEnv() error {
	path := os.Getenv("HISTFILE")
	if path == "" {
		return nil
	}

	return LoadFromFile(path)
}

func PersistToEnv() error {
	path := os.Getenv("HISTFILE")
	if path == "" {
		return nil
	}

	return WriteToFile(path)
}

func HandleHistory(stdout, stderr io.Writer, args []string) error {
	if len(args) > 0 {

		switch args[0] {

		case "-r":
			if len(args) != 2 {
				_, err := fmt.Fprintln(stderr, "history: invalid arguments")
				return err
			}

			return LoadFromFile(args[1])

		case "-w":
			if len(args) != 2 {
				_, err := fmt.Fprintln(stderr, "history: invalid arguments")
				return err
			}

			return WriteToFile(args[1])
		
		case "-a":
			if len(args) != 2 {
				_, err := fmt.Fprintln(stderr, "history: invalid arguments")
				return err
			}
			return AppendToFile(args[1])
		}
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

func AppendToFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	if syncedIndex > len(historyStack) {
		syncedIndex = len(historyStack)
	}

	for _, cmd := range historyStack[syncedIndex:] {
		if _, err := writer.WriteString(cmd + "\n"); err != nil {
			return err
		}
	}

	if err := writer.Flush(); err != nil {
		return err
	}

	syncedIndex = len(historyStack)
	return nil
}

func WriteToFile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	for _, cmd := range historyStack {
		if _, err := writer.WriteString(cmd + "\n"); err != nil {
			return err
		}
	}

	syncedIndex = len(historyStack)
	return writer.Flush()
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

	syncedIndex = len(historyStack)
	return nil
}