package executor

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/parser"
)

var ErrExit = errors.New("exit")

type builtinFunc func(w io.Writer, args []string) error

var builtins map[string]builtinFunc

func init() {
	builtins = map[string]builtinFunc{
		"echo": handleEcho,
		"type": handleType,
		"pwd":  handlePwd,
		"cd":   handleCd,
		"exit": handleExit,
	}
}

func Execute(node parser.Node) error {
	return execute(node, os.Stdout)
}

func execute(node parser.Node, stdout *os.File) error {
	switch n := node.(type) {

	case *parser.CommandNode:
		return executeCommand(n, stdout)

	case *parser.RedirectNode:
		return executeRedirect(n)

	default:
		return fmt.Errorf("unsupported node type %T", node)
	}
}

func executeRedirect(node *parser.RedirectNode) error {
	flags, err := redirectFlags(node.Operator)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(node.File, flags, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	return execute(node.Command, file)
}

func redirectFlags(op string) (int, error) {
	switch op {
	case ">", "1>":
		return os.O_CREATE | os.O_WRONLY | os.O_TRUNC, nil

	case ">>":
		return os.O_CREATE | os.O_WRONLY | os.O_APPEND, nil

	default:
		return 0, fmt.Errorf("unsupported redirect operator: %s", op)
	}
}

func executeCommand(node *parser.CommandNode, stdout *os.File) error {
	if node == nil || len(node.Args) == 0 {
		return nil
	}

	command := node.Args[0]
	args := node.Args[1:]

	if builtin, ok := builtins[command]; ok {
		return builtin(stdout, args)
	}

	return runExternalCommand(command, args, stdout)
}

func handleExit(w io.Writer, args []string) error {
	return ErrExit
}

func handleEcho(w io.Writer, args []string) error {
	_, err := fmt.Fprintln(w, strings.Join(args, " "))
	return err
}

func handlePwd(w io.Writer, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(w, dir)
	return err
}

func handleCd(w io.Writer, args []string) error {
	if len(args) == 0 {
		return nil
	}

	if len(args) > 1 {
		_, err := fmt.Fprintln(w, "cd: too many arguments")
		return err
	}

	path := args[0]
	if path == "~" {
		path = os.Getenv("HOME")
	}

	if err := os.Chdir(path); err != nil {
		_, writeErr := fmt.Fprintf(w, "cd: %s: No such file or directory\n", path)
		return writeErr
	}

	return nil
}

func handleType(w io.Writer, args []string) error {
	for _, name := range args {

		if _, ok := builtins[name]; ok {
			_, _ = fmt.Fprintf(w, "%s is a shell builtin\n", name)
			continue
		}

		if path, err := exec.LookPath(name); err == nil {
			_, _ = fmt.Fprintf(w, "%s is %s\n", name, path)
			continue
		}

		_, _ = fmt.Fprintf(w, "%s: not found\n", name)
	}

	return nil
}

func runExternalCommand(
	command string,
	args []string,
	stdout *os.File,
) error {

	_, err := exec.LookPath(command)
	if err != nil {
		_, _ = fmt.Fprintf(
			os.Stderr,
			"%s: command not found\n",
			command,
		)
		return nil
	}

	cmd := exec.Command(command, args...)
	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err = cmd.Run()

	// Suppress "exit status X"
	if _, ok := err.(*exec.ExitError); ok {
		return nil
	}

	return err
}