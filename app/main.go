package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var AvailableCommands = make(map[string]struct{})

func init() {
	
}

func main() {
	fmt.Print("$ ")
	cmd, error := bufio.NewReader(os.Stdin).ReadString('\n')

	if error != nil {
		panic(error)
	}

	cleanCmd := strings.TrimSpace(cmd)

	if _, exists := AvailableCommands[cleanCmd]; exists {
		// todo
	} else {
		fmt.Print(cleanCmd, ": command not found");
	}

}
