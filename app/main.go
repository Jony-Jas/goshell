package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/autocomplete"
	"github.com/codecrafters-io/shell-starter-go/app/executor"
	"github.com/codecrafters-io/shell-starter-go/app/history"
	"github.com/codecrafters-io/shell-starter-go/app/jobs"
	"github.com/codecrafters-io/shell-starter-go/app/parser"
	"github.com/codecrafters-io/shell-starter-go/app/tokenizer"
)

func main() {
	for {
		history.LoadHistoryFromEnv()
		jobs.CheckRunningJobs(os.Stdout)
		fmt.Print("$ ")

		line, err := autocomplete.ReadLineWithTabCompletion()

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			fmt.Println(err)
			continue
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		history.AddToHistory(line)
		tokens := tokenizer.Tokenize(line)
		ast, err := parser.New(tokens).Parse()
		if err != nil {
			fmt.Println(err)
			continue
		}

		if err := executor.Execute(ast); err != nil {
			if errors.Is(err, executor.ErrExit) {
				_ = history.PersistToEnv()
				os.Exit(0)
			}

			fmt.Println(err)
		}
	}
}
