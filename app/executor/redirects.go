package executor

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/parser"
)

func executeRedirect(node *parser.RedirectNode, stdout, stderr, stdin *os.File) error {
	flags, err := redirectFlags(node.Operator)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(node.File, flags, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	switch node.Operator {
	case ">", "1>", ">>", "1>>":
		return execute(node.Command, file, stderr, stdin)
	case "2>", "2>>":
		return execute(node.Command, stdout, file, stdin)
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
