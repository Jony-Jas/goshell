package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/executor"
	"github.com/codecrafters-io/shell-starter-go/app/parser"
	"github.com/codecrafters-io/shell-starter-go/app/tokenizer"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("$ ")

		if !scanner.Scan() {
			break
		}

		tokens := tokenizer.Tokenize(scanner.Text())
		ast, err := parser.New(tokens).Parse()
		if err != nil {
			fmt.Println(err)
			continue
		}

		if err := executor.Execute(ast); err != nil {
			if errors.Is(err, executor.ErrExit) {
				os.Exit(0)
			}

			fmt.Println(err)
		}
	}
}
