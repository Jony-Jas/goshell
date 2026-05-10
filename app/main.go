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

// var builtins = map[string]struct{}{
// 	"echo": {},
// 	"type": {},
// 	"exit": {},
// 	"pwd": {},
// 	"cd": {},
// }

// func main() {
// 	scanner := bufio.NewScanner(os.Stdin)

// 	for {
// 		fmt.Print("$ ")

// 		if !scanner.Scan() {
// 			break
// 		}

// 		line := strings.TrimSpace(scanner.Text())
// 		if line == "" {
// 			continue
// 		}

// 		parsedLine := tokenizer.Tokenize(line)
// 		command := parsedLine[0]
// 		parsedArgs := parsedLine[1:]

// 		switch command {
// 		case "exit":
// 			os.Exit(0)

// 		case "echo":
// 			handleEcho(parsedArgs)

// 		case "type":
// 			handleType(parsedArgs)

// 		case "pwd":
// 			handlePwd()

// 		case "cd":
// 			handleCd(parsedArgs)

// 		default:
// 			runExternalCommand(command, parsedArgs)
// 		}
// 	}
// }

// func handleEcho(args []string)  {
// 	fmt.Println(strings.Join(args, " "))
// }

// func handleType(args []string) {
// 	if len(args) == 0 {
// 		return
// 	}

// 	for _, name := range args {
// 		if _, ok := builtins[name]; ok {
// 			fmt.Printf("%s is a shell builtin\n", name)
// 			continue
// 		}

// 		if path, err := exec.LookPath(name); err == nil {
// 			fmt.Printf("%s is %s\n", name, path)
// 			continue
// 		}

// 		fmt.Printf("%s: not found\n", name)
// 	}
// }

// func handleCd(args []string) {

// 	if len(args) == 0 {
// 		return;
// 	}

// 	if len(args) > 1 {
// 		fmt.Println("cd: too many arguments")
// 		return
// 	}

// 	path := args[0]

// 	if args[0] == "~" {
// 		path = os.Getenv("HOME")
// 	}

// 	err := os.Chdir(path)

// 	if err != nil {
// 		fmt.Printf("cd: %s: No such file or directory\n", path)
// 	}
// }

// func handlePwd() {
// 	dir, err := os.Getwd()
// 	if err != nil {
// 		fmt.Println("pwd:", err)
// 		return
// 	}
// 	fmt.Println(dir)
// }

// func runExternalCommand(command string, args []string) {
// 	_, err := exec.LookPath(command)
// 	if err != nil {
// 		fmt.Printf("%s: command not found\n", command)
// 		return
// 	}

// 	cmd := exec.Command(command, args...)
// 	out, err := cmd.CombinedOutput()
// 	if err != nil {
// 		fmt.Print(string(out))
// 		fmt.Println(err)
// 		return
// 	}

// 	fmt.Print(string(out))
// }