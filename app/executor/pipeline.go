package executor

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/parser"
)

func executePipeline(node *parser.PipelineNode, stdout, stderr, stdin *os.File) error {
	if node == nil || len(node.Node) == 0 {
		return nil
	}

	waits := make([]func() error, 0, len(node.Node))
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

		var nextRead *os.File
		stageStdout := stdout
		closeStageStdout := false
		if i < len(node.Node)-1 {
			r, w, err := os.Pipe()
			if err != nil {
				return err
			}
			stageStdout = w
			closeStageStdout = true
			nextRead = r
		}

		wait, err := startPipelineStage(cmdNode, stageStdout, stderr, prevRead, closeStageStdout)
		if err != nil {
			if closeStageStdout {
				_ = stageStdout.Close()
			}
			if nextRead != nil {
				_ = nextRead.Close()
			}
			if prevRead != nil && prevRead != stdin {
				_ = prevRead.Close()
			}
			return err
		}

		if wait == nil {
			if closeStageStdout {
				_ = stageStdout.Close()
			}
			if nextRead != nil {
				_ = nextRead.Close()
			}
			if prevRead != nil && prevRead != stdin {
				_ = prevRead.Close()
			}
			break
		}

		waits = append(waits, wait)
		if prevRead != nil && prevRead != stdin {
			_ = prevRead.Close()
		}
		prevRead = nextRead
	}

	for _, wait := range waits {
		if err := wait(); err != nil {
			if _, ok := err.(*exec.ExitError); ok {
				continue
			}
			if isIgnoredPipelineWriteError(err) {
				continue
			}
			return err
		}
	}

	return nil
}

func startPipelineStage(node *parser.CommandNode, stdout, stderr, stdin *os.File, closeStdout bool) (func() error, error) {
	command := node.Args[0]
	args := node.Args[1:]

	if builtin, ok := builtins[command]; ok {
		done := make(chan error, 1)
		go func() {
			if closeStdout {
				defer stdout.Close()
			}
			done <- builtin(stdout, stderr, args)
		}()

		return func() error {
			return <-done
		}, nil
	}

	cmd, err := newExternalCommand(command, args, stdout, stderr, stdin)
	if err != nil || cmd == nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	if closeStdout {
		_ = stdout.Close()
	}

	return cmd.Wait, nil
}

func isIgnoredPipelineWriteError(err error) bool {
	if errors.Is(err, os.ErrClosed) {
		return true
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "broken pipe") || strings.Contains(message, "pipe is being closed")
}
