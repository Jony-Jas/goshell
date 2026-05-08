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
	}

}

func read() {
	fmt.Print("$ ")
	cmd, err := bufio.NewReader(os.Stdin).ReadString('\n')

	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	cleanCmd, cmdAgrs, _ := strings.Cut(strings.TrimSpace(cmd), " ")

	if cleanCmd == "exit" {
		os.Exit(0)
	}

	if _, exists := AvailableCommands[cleanCmd]; exists {
		switch cleanCmd {
		case "echo":
			fmt.Println(cmdAgrs)
		case "type":
			args := strings.Fields(cmdAgrs);

			for _, arg := range(args) {

				if _,argExists := AvailableCommands[strings.TrimSpace(arg)]; argExists {
					fmt.Println(arg, " is a shell builtin")
				} else if path, isFound := checkIfCommandExistsInPath(strings.TrimSpace(arg)); isFound {
					fmt.Println(arg, " is ", path)
				} else {
					fmt.Println(strings.TrimSpace(arg), ": not found")
				}
			}

		}
	} else if tryCustomExecutable(cleanCmd, cmdAgrs) {

	} else {
		fmt.Println(cleanCmd, ": command not found")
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
	if _, isFound := checkIfCommandExistsInPath(strings.TrimSpace(cmd)); isFound {
		cmd := exec.Command(cmd, strings.Fields(args)...)

		out, err := cmd.CombinedOutput()

		if err != nil {
			log.Fatal(err)
		}

		fmt.Print(string(out))

		return true
	}

	return false
}