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

type builtinFunc func(stdout io.Writer, stderr io.Writer, args []string) error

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
	return execute(node, os.Stdout, os.Stderr)
}

func execute(node parser.Node, stdout *os.File, stderr *os.File) error {
	switch n := node.(type) {

	case *parser.CommandNode:
		return executeCommand(n, stdout, stderr)

	case *parser.RedirectNode:
		return executeRedirect(n, stdout, stderr)

	default:
		return fmt.Errorf("unsupported node type %T", node)
	}
}

func executeRedirect(node *parser.RedirectNode, stdout *os.File, stderr *os.File) error {
	flags, err := redirectFlags(node.Operator)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(node.File, flags, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	switch node.Operator {
	case ">", "1>", ">>", "1>>":
		return execute(node.Command, file, stderr)
	case "2>", "2>>":
		return execute(node.Command, stdout, file)
	default:
		return fmt.Errorf("unsupported redirect operator: %s", node.Operator)
	}
}

func redirectFlags(op string) (int, error) {
	switch op {
	case ">", "1>", "2>":
		return os.O_CREATE | os.O_WRONLY | os.O_TRUNC, nil

	case ">>", "1>>", "2>>":
		return os.O_CREATE | os.O_WRONLY | os.O_APPEND, nil

	default:
		return 0, fmt.Errorf("unsupported redirect operator: %s", op)
	}
}

func executeCommand(node *parser.CommandNode, stdout, stderr *os.File) error {
	if node == nil || len(node.Args) == 0 {
		return nil
	}

	command := node.Args[0]
	args := node.Args[1:]

	if builtin, ok := builtins[command]; ok {
		return builtin(stdout, stderr, args)
	}

	return runExternalCommand(command, args, stdout, stderr)
}

func handleExit(out, err io.Writer, args []string) error {
	return ErrExit
}

func handleEcho(stdout, stderr io.Writer, args []string) error {
	_, err := fmt.Fprintln(stdout, strings.Join(args, " "))
	return err
}

func handlePwd(stdout, stderr io.Writer, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(stdout, dir)
	return err
}

func handleCd(stdout, stderr io.Writer, args []string) error {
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

func handleType(stdout, stderr io.Writer, args []string) error {
	for _, name := range args {
		if _, ok := builtins[name]; ok {
			_, err := fmt.Fprintf(stdout, "%s is a shell builtin\n", name)
			if err != nil {
				return err
			}
			continue
		}

		if path, err := exec.LookPath(name); err == nil {
			_, err = fmt.Fprintf(stdout, "%s is %s\n", name, path)
			if err != nil {
				return err
			}
			continue
		}

		_, err := fmt.Fprintf(stdout, "%s: not found\n", name)
		if err != nil {
			return err
		}
	}

	return nil
}

func runExternalCommand(command string, args []string, stdout, stderr *os.File) error {
	_, err := exec.LookPath(command)
	if err != nil {
		fmt.Fprintf(stderr, "%s: command not found\n", command)
		return nil
	}

	cmd := exec.Command(command, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = os.Stdin

	err = cmd.Run()
	if _, ok := err.(*exec.ExitError); ok {
		return nil
	}
	return err
}