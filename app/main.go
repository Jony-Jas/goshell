package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

var AvailableCommands = make(map[string]struct{})

func init() {
	AvailableCommands["echo"] = struct{}{}
	AvailableCommands["type"] = struct{}{}
	AvailableCommands["exit"] = struct{}{}
}

func main() {

	for {
		read()

		fmt.Println()
	}

}

func read() {
	fmt.Print("$ ")
	cmd, err := bufio.NewReader(os.Stdin).ReadString('\n')

	if err != nil {
		log.Fatal("Error reading input:", err)
	}

	cleanCmd, cmdAgrs, _ := strings.Cut(strings.TrimSpace(cmd), " ")

	if cleanCmd == "exit" {
		os.Exit(0)
	}

	if _, exists := AvailableCommands[cleanCmd]; exists {
		switch cleanCmd {
		case "echo":
			fmt.Print(cmdAgrs)
		case "type":
			args := strings.Fields(cmdAgrs);

			for i, arg := range(args) {

				if _,argExists := AvailableCommands[strings.TrimSpace(arg)]; argExists {
					fmt.Print(arg, " is a shell builtin")
				} else if path, isFound := checkIfCommandExistsInPath(strings.TrimSpace(arg)); isFound {
					fmt.Print(arg, " is ", path)
				} else {
					fmt.Print(strings.TrimSpace(arg), ": not found")
				}

				if i != len(args)-1 {
					fmt.Println()
				}
			}

		}
	} else if tryCustomExecutable(cleanCmd, cmdAgrs) {

	} else {
		fmt.Print(cleanCmd, ": command not found")
	}
}

func checkIfCommandExistsInPath(cmd string) (string, bool) {
	path, err := exec.LookPath(cmd)
	if err != nil {
		return  "", false
	}
	return path, true
}

func tryCustomExecutable(cmd string, args string) bool {
	if path, isFound := checkIfCommandExistsInPath(strings.TrimSpace(cmd)); isFound {
		cmd := exec.Command(path, strings.Fields(args)...)

		out, err := cmd.Output()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(string(out))
		return true
	}

	return false
}