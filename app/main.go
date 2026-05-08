package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

var AvailableCommands = make(map[string]struct{})

func init() {
	AvailableCommands["echo"] = struct{}{}
	AvailableCommands["type"] = struct{}{}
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

			for _, arg := range(args) {

				if _,argExists := AvailableCommands[arg]; argExists {
					fmt.Println(arg, " is a shell builtin")
				} else {
					fmt.Println("invalid_command: not found")
				}

			}

		}

		
	} else {
		fmt.Print(cleanCmd, ": command not found")
	}
}