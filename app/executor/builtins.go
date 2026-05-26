package executor

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/completion"
	"github.com/codecrafters-io/shell-starter-go/app/declare"
	"github.com/codecrafters-io/shell-starter-go/app/history"
	"github.com/codecrafters-io/shell-starter-go/app/jobs"
	"github.com/codecrafters-io/shell-starter-go/app/parser"
)

type builtinFunc func(stdout, stderr io.Writer, args []string) error

var BuiltinNames = map[string]struct{}{
	"echo":     {},
	"type":     {},
	"pwd":      {},
	"cd":       {},
	"exit":     {},
	"complete": {},
	"jobs":     {},
	"history": {},
	"declare": {},
}

var builtins = map[string]builtinFunc{
	"echo":     handleEcho,
	"type":     handleType,
	"pwd":      handlePwd,
	"cd":       handleCd,
	"exit":     handleExit,
	"complete": completion.HandleComplete,
	"jobs":     jobs.HandleJobs,
	"history": history.HandleHistory,
	"declare": declare.HandleDeclare,
}

func executeCommand(node *parser.CommandNode, stdout, stderr, stdin *os.File) error {
	if node == nil || len(node.Args) == 0 {
		return nil
	}

	if node.Args[len(node.Args)-1] == "&" {
		return jobs.RunJob(stdout, stderr, node.Args)
	}

	command := node.Args[0]
	args := expandArgs(node.Args[1:])

	if builtin, ok := builtins[command]; ok {
		return builtin(stdout, stderr, args)
	}

	return runExternalCommand(command, args, stdout, stderr, stdin)
}

func handleExit(_, _ io.Writer, _ []string) error {
	return ErrExit
}

func handleEcho(stdout, _ io.Writer, args []string) error {
	_, err := fmt.Fprintln(stdout, strings.Join(args, " "))
	return err
}

func handlePwd(stdout, _ io.Writer, _ []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(stdout, dir)
	return err
}

func handleType(stdout, _ io.Writer, args []string) error {
	for _, name := range args {
		if _, ok := BuiltinNames[name]; ok {
			if _, err := fmt.Fprintf(stdout, "%s is a shell builtin\n", name); err != nil {
				return err
			}
			continue
		}

		if path, err := exec.LookPath(name); err == nil {
			if _, err := fmt.Fprintf(stdout, "%s is %s\n", name, path); err != nil {
				return err
			}
			continue
		}

		if _, err := fmt.Fprintf(stdout, "%s: not found\n", name); err != nil {
			return err
		}
	}

	return nil
}

func handleCd(_ io.Writer, stderr io.Writer, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if len(args) > 1 {
		_, err := fmt.Fprintln(stderr, "cd: too many arguments")
		return err
	}

	path := args[0]
	if path == "~" {
		path = os.Getenv("HOME")
	}

	if err := os.Chdir(path); err != nil {
		_, writeErr := fmt.Fprintf(stderr, "cd: %s: No such file or directory\n", path)
		return writeErr
	}

	return nil
}
