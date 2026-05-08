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

	cleanCmd := strings.TrimSpace(cmd)

	if cleanCmd == "exit" {
		os.Exit(0)
	}

	if _, exists := AvailableCommands[cleanCmd]; exists {
		
	} else {
		fmt.Print(cleanCmd, ": command not found")
	}
}
