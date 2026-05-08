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
					fmt.Printf("%s is a shell builtin\n", arg)
				} else if path, isFound := checkIfCommandExistsInPath(strings.TrimSpace(arg)); isFound {
					fmt.Printf("%s is %s\n", arg, path)
				} else {
					fmt.Printf("%s: not found\n", strings.TrimSpace(arg))
				}
			}

		}
	} else if tryCustomExecutable(cleanCmd, cmdAgrs) {

	} else {
		fmt.Printf("%s: command not found\n", cleanCmd)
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