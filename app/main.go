package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var builtins = map[string]struct{}{
	"echo": {},
	"type": {},
	"exit": {},
	"pwd": {},
	"cd": {},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("$ ")

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		command, args, _ := strings.Cut(line, " ")

		switch command {
		case "exit":
			os.Exit(0)

		case "echo":
			fmt.Println(args)

		case "type":
			handleType(args)

		case "pwd":
			handlePwd()

		case "cd":
			handleCd(args)

		default:
			runExternalCommand(command, args)
		}
	}
}

func handleType(args string) {
	fields := strings.Fields(args)
	if len(fields) == 0 {
		return
	}

	for _, name := range fields {
		if _, ok := builtins[name]; ok {
			fmt.Printf("%s is a shell builtin\n", name)
			continue
		}

		if path, err := exec.LookPath(name); err == nil {
			fmt.Printf("%s is %s\n", name, path)
			continue
		}

		fmt.Printf("%s: not found\n", name)
	}
}

func handleCd(args string) {
	path := strings.TrimSpace(args)

	if path == "" {
		return
	}

	if len(strings.Fields(path)) > 1 {
		fmt.Println("cd: too many arguments")
		return
	}

	if path == "~" {
		path = os.Getenv("HOME")
	}

	if err := os.Chdir(path); err != nil {
		fmt.Printf("cd: %s: No such file or directory\n", path)
	}
}

func handlePwd() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("pwd:", err)
		return
	}
	fmt.Println(dir)
}

func runExternalCommand(command, args string) {
	_, err := exec.LookPath(command)
	if err != nil {
		fmt.Printf("%s: command not found\n", command)
		return
	}

	cmd := exec.Command(command, strings.Fields(args)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Print(string(out))
		fmt.Println(err)
		return
	}

	fmt.Print(string(out))
}