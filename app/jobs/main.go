package jobs

import (
	"fmt"
	"io"
	"os/exec"
)

type Job struct {
	id int
	pid int
}

var jobCount = 0

var jobList []Job = []Job{}

func RunJob(stdout io.Writer, stderr io.Writer, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("syntax error: unexpected token `&`")
	}

	jobCount++

	cmd := exec.Command(args[0], args[1:len(args)-1]...)

	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("error starting command: %v", err)
	}

	newJob := Job{
		id:  jobCount,
		pid: cmd.Process.Pid,
	}

	jobList = append(jobList, newJob)

	fmt.Fprintf(stdout, "[%d] %d\r\n", newJob.id, newJob.pid)

	return nil
}

func HandleJobs(stdout io.Writer, stderr io.Writer, args []string) error {
	for _, job := range jobList {
		fmt.Fprintf(stdout, "[%d] %d\r\n", job.id, job.pid)
	}

	return nil
}