package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Job struct {
	JobID   int
	PID     int
	Command string
	Status  string
	Cmd     *exec.Cmd
}

var jobTable = make(map[int]Job)

var jobCount int

func ParseInput(input string) ([]string, error) {
	input = strings.TrimSuffix(input, "\n")
	var commands []string
	var actualArgs strings.Builder
	var quoteChar rune
	escaped := false
	runes := []rune(input)
	for command := range runes {
		char := runes[command]
		if escaped {
			actualArgs.WriteRune(runes[command])
			escaped = false
			continue
		}
		if char == '\\' && quoteChar != '\'' {
			escaped = true
			continue
		}
		if char == '\'' || char == '"' {
			if quoteChar == 0 {
				quoteChar = char
				continue
			} else if quoteChar == char {

				quoteChar = 0
				continue
			}
		}
		if char == ' ' && quoteChar == 0 {
			if actualArgs.Len() > 0 {
				commands = append(commands, actualArgs.String())
				actualArgs.Reset()
			}
			continue
		}

		actualArgs.WriteRune(runes[command])
	}
	if escaped {
		actualArgs.WriteRune('\\')
	}
	if actualArgs.Len() > 0 {
		commands = append(commands, actualArgs.String())
	}
	if quoteChar != 0 {
		return nil, fmt.Errorf("Syntax error: unmatched %c", quoteChar)
	}
	return commands, nil
}
func extractRedirect(input string) (string, string, string, bool) {
	var partes []string
	var tipo string
	if strings.Contains(input, "1>>") {
		partes = strings.SplitN(input, "1>>", 2)
		tipo = "appendStdout"
	} else if strings.Contains(input, "2>>") {
		partes = strings.SplitN(input, "2>>", 2)
		tipo = "appendStderr"
	} else if strings.Contains(input, ">>") {
		partes = strings.SplitN(input, ">>", 2)
		tipo = "appendStdout"
	} else if strings.Contains(input, "1>") {
		partes = strings.SplitN(input, "1>", 2)
		tipo = "stdout"
	} else if strings.Contains(input, "2>") {
		partes = strings.SplitN(input, "2>", 2)
		tipo = "stderr"
	} else if strings.Contains(input, ">") {
		partes = strings.SplitN(input, ">", 2)
		tipo = "stdout"
	} else {
		return input, "", "", false
	}

	comandoLimpo := strings.TrimSpace(partes[0])
	arquivoDestino := strings.TrimSpace(partes[1])
	arquivoDestino = strings.Trim(arquivoDestino, "\"'")

	return comandoLimpo, arquivoDestino, tipo, true
}
func Background(args []string) {
	jobCount++

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Start()
	jobTable[jobCount] = Job{
		JobID:   jobCount,
		PID:     cmd.Process.Pid,
		Command: args[0] + " " + args[1],
		Status:  "Running",
		Cmd:     cmd,
	}
	fmt.Printf("[%d] %d\n", jobCount, jobTable[jobCount].PID)

	go func(id int, c *exec.Cmd) {

		_ = c.Wait()

		if job, existe := jobTable[id]; existe {
			job.Status = "Done"
			jobTable[id] = job
		}
	}(jobCount, cmd)
}
func isJobRunning(job Job) bool {
	if job.Status == "Done" {
		return false
	}
	if job.Cmd.ProcessState != nil && job.Cmd.ProcessState.Exited() {
		return false
	}
	done := make(chan error, 1)
	go func() {
		done <- job.Cmd.Wait()
	}()
	select {
	case <-done:
		return false
	default:
		return true
	}
}
