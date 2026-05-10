package executor

import (
	"errors"
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/parser"
)

var ErrExit = errors.New("exit")

func Execute(node parser.Node) error {
	return execute(node, os.Stdout, os.Stderr)
}

func execute(node parser.Node, stdout, stderr *os.File) error {
	switch n := node.(type) {
	case *parser.CommandNode:
		return executeCommand(n, stdout, stderr)
	case *parser.RedirectNode:
		return executeRedirect(n, stdout, stderr)
	default:
		return fmt.Errorf("unsupported node type %T", node)
	}
}
