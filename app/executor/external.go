package executor

import (
	"fmt"
	"os"
	"os/exec"
)

func newExternalCommand(command string, args []string, stdout, stderr, stdin *os.File) (*exec.Cmd, error) {
	if _, err := exec.LookPath(command); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: command not found\n", command)
		return nil, nil
	}

	cmd := exec.Command(command, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if stdin != nil {
		cmd.Stdin = stdin
	} else {
		cmd.Stdin = os.Stdin
	}

	return cmd, nil
}

func runExternalCommand(command string, args []string, stdout, stderr, stdin *os.File) error {
	cmd, err := newExternalCommand(command, args, stdout, stderr, stdin)
	if err != nil || cmd == nil {
		return err
	}

	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return nil
		}
		return err
	}

	return nil
}
