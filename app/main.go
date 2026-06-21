package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Jony-Jas/goshell/app/autocomplete"
	"github.com/Jony-Jas/goshell/app/executor"
	"github.com/Jony-Jas/goshell/app/history"
	"github.com/Jony-Jas/goshell/app/jobs"
	"github.com/Jony-Jas/goshell/app/parser"
	"github.com/Jony-Jas/goshell/app/tokenizer"
)

func main() {
	history.LoadHistoryFromEnv()
	for {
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
