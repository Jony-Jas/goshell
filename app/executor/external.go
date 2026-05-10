package executor

import (
	"fmt"
	"os"
	"os/exec"
)

func runExternalCommand(command string, args []string, stdout, stderr *os.File) error {
	if _, err := exec.LookPath(command); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: command not found\n", command)
		return nil
	}

	cmd := exec.Command(command, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return nil
		}
		return err
	}

	return nil
}
