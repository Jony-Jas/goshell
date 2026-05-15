package executor

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/parser"
)

func executePipeline(node *parser.PipelineNode, stdout, stderr, stdin *os.File) error {
	if node == nil || len(node.Node) == 0 {
		return nil
	}

	cmds := make([]*exec.Cmd, 0, len(node.Node))
	var prevRead *os.File
	if stdin != nil {
		prevRead = stdin
	}

	for i, stage := range node.Node {
		cmdNode, ok := stage.(*parser.CommandNode)
		if !ok {
			return fmt.Errorf("unsupported pipeline stage %T", stage)
		}
		if len(cmdNode.Args) == 0 {
			return fmt.Errorf("empty command")
		}

		cmd, err := newExternalCommand(cmdNode.Args[0], cmdNode.Args[1:], stdout, stderr, prevRead)
		if err != nil || cmd == nil {
			return err
		}

		var nextRead *os.File
		if i < len(node.Node)-1 {
			r, w, err := os.Pipe()
			if err != nil {
				return err
			}
			cmd.Stdout = w
			nextRead = r
			cmds = append(cmds, cmd)

			if err := cmd.Start(); err != nil {
				_ = r.Close()
				_ = w.Close()
				return err
			}

			_ = w.Close()
			if prevRead != nil && prevRead != stdin {
				_ = prevRead.Close()
			}
			prevRead = nextRead
			continue
		}

		cmd.Stdout = stdout
		cmds = append(cmds, cmd)

		if err := cmd.Start(); err != nil {
			if prevRead != nil && prevRead != stdin {
				_ = prevRead.Close()
			}
			return err
		}

		if prevRead != nil && prevRead != stdin {
			_ = prevRead.Close()
		}
	}

	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			if _, ok := err.(*exec.ExitError); ok {
				continue
			}
			return err
		}
	}

	return nil
}
