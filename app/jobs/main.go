package jobs

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

type Job struct {
	id     int
	pid    int
	cmdStr string
	status string
}

// You can delete jobCount and availableIdQueue!
var (
	jobList  = []Job{}
	jobMutex sync.Mutex
)

func RunJob(stdout io.Writer, stderr io.Writer, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("syntax error: unexpected token `&`")
	}

	jobMutex.Lock()
	currentID := 1
	for {
		isTaken := false
		for _, job := range jobList {
			if job.id == currentID {
				isTaken = true
				break
			}
		}
		if !isTaken {
			break
		}
		currentID++
	}
	jobMutex.Unlock()

	execArgs := args[:len(args)-1]
	cmd := exec.Command(execArgs[0], execArgs[1:]...)

	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("error starting command: %v", err)
	}

	newJob := Job{
		id:     currentID,
		pid:    cmd.Process.Pid,
		cmdStr: strings.Join(args, " "),
		status: "Running",
	}

	jobMutex.Lock()
	jobList = append(jobList, newJob)
	jobMutex.Unlock()

	fmt.Fprintf(stdout, "[%d] %d\n", newJob.id, newJob.pid)

	// THE REAPER GOROUTINE
	go func(id int, c *exec.Cmd) {
		c.Wait()

		jobMutex.Lock()
		defer jobMutex.Unlock()

		for i := range jobList {
			if jobList[i].id == id {
				jobList[i].status = "Done"
				cleanCmd := strings.TrimSuffix(jobList[i].cmdStr, "&")
				jobList[i].cmdStr = strings.TrimSpace(cleanCmd)
				break
			}
		}
	}(currentID, cmd)

	return nil
}

func HandleJobs(stdout io.Writer, stderr io.Writer, args []string) error {
	jobMutex.Lock()
	defer jobMutex.Unlock()

	var activeJobs []Job

	for i, job := range jobList {
		marker := ' '
		if i == len(jobList)-1 {
			marker = '+'
		} else if i == len(jobList)-2 {
			marker = '-'
		}

		fmt.Fprintf(stdout, "[%d]%c  %-24s%s\n", job.id, marker, job.status, job.cmdStr)

		if job.status != "Done" {
			activeJobs = append(activeJobs, job)
		}
	}

	jobList = activeJobs

	return nil
}

func CheckRunningJobs(stdout io.Writer) {

	jobMutex.Lock()
	defer jobMutex.Unlock()

	var activeJobs []Job

	for i, job := range jobList {
		marker := ' '
		if i == len(jobList)-1 {
			marker = '+'
		} else if i == len(jobList)-2 {
			marker = '-'
		}

		
		if job.status != "Done" {
			activeJobs = append(activeJobs, job)
		} else {
			fmt.Fprintf(stdout, "[%d]%c  %-24s%s\n", job.id, marker, job.status, job.cmdStr)
		}
	}

	jobList = activeJobs

}