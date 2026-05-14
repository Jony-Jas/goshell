package jobs

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type Job struct {
	id     int
	pid    int
	cmdStr string
	status string
}

var jobCount = 0

var jobList []Job = []Job{}

func RunJob(stdout io.Writer, stderr io.Writer, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("syntax error: unexpected token `&`")
	}

	jobCount++

	execArgs := args[:len(args)-1]
	cmd := exec.Command(execArgs[0], execArgs[1:]...)

	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("error starting command: %v", err)
	}

	cmdStr := strings.Join(args, " ")

	newJob := Job{
		id:     jobCount,
		pid:    cmd.Process.Pid,
		cmdStr: cmdStr,
		status: "Running",
	}

	jobList = append(jobList, newJob)

	fmt.Fprintf(stdout, "[%d] %d\n", newJob.id, newJob.pid)

	return nil
}

func HandleJobs(stdout io.Writer, stderr io.Writer, args []string) error {
	for i, job := range jobList {
		marker := ' '
		if i == len(jobList)-1 {
			marker = '+'
		} else if i == len(jobList)-2 {
			marker = '-'
		}

		fmt.Fprintf(stdout, "[%d]%c  %-24s%s\n", job.id, marker, job.status, job.cmdStr)
	}

	return nil
}