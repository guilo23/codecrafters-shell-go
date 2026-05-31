package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"unicode"
)

type Job struct {
	JobID   int
	PID     int
	Command string
	Status  string
	Cmd     *exec.Cmd
}

var jobTable = make(map[int]Job)
var jobsParaRemover []int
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
	i := 1
	for {
		_, existe := jobTable[i]
		if !existe {
			jobCount = i
			break
		}
		i++
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Start()
	jobTable[jobCount] = Job{
		JobID:   jobCount,
		PID:     cmd.Process.Pid,
		Command: strings.Join(args, " "),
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
func reapAuto() {
	plusJob := -1
	minusJob := -1

	var ids []int
	for id := range jobTable {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	if len(ids) > 0 {
		plusJob = ids[len(ids)-1]
	}
	if len(ids) > 1 {
		minusJob = ids[len(ids)-2]
	}
	for _, id := range ids {
		job := jobTable[id]
		marker := "   "
		if job.JobID == plusJob {
			marker = "+  "
		} else if job.JobID == minusJob {
			marker = "-  "
		}
		if job.Status == "Done" {
			fmt.Printf("[%d]%s%-24s %s\n", job.JobID, marker, job.Status, job.Command)
			jobsParaRemover = append(jobsParaRemover, job.JobID)
			freeJobs = append(freeJobs, job.JobID)
		}
	}
	for _, id := range jobsParaRemover {
		delete(jobTable, id)
	}
}
func parsePipe(line []string) [][]string {
	var estagios [][]string
	var actualLine []string
	for _, cmd := range line {
		if cmd == "|" {
			if len(actualLine) > 0 {

				estagios = append(estagios, actualLine)
				actualLine = nil
			}
		} else {
			actualLine = append(actualLine, cmd)
		}
	}
	if len(actualLine) > 0 {
		estagios = append(estagios, actualLine)
	}
	return estagios
}
func histFile() {
	enviroments := os.Getenv("HISTFILE")
	file, err := os.Open(enviroments)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		linha := strings.TrimSpace(scanner.Text())

		if linha != "" {
			historicoComandos = append(historicoComandos, linha)
		}
	}
	historicoSincronizadoIndex = len(historicoComandos)
}
func persistFile() {
	enviroments := os.Getenv("HISTFILE")
	file, err := os.OpenFile(enviroments, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer file.Close()
	for i := historicoSincronizadoIndex; i < len(historicoComandos); i++ {
		fmt.Fprintln(file, historicoComandos[i])
	}
	historicoSincronizadoIndex = len(historicoComandos)
	return
}
func idValido(nome string) bool {
	if len(nome) == 0 {
		return false
	}
	primeiro := rune(nome[0])
	if !unicode.IsLetter(primeiro) && primeiro != '_' {
		return false
	}
	for _, char := range nome[1:] {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '_' {
			return false
		}
	}

	return true
}
func parseVariable(line []string) []string {
	var linhaExpandida []string

	for _, word := range line {
		eraVaziaOriginalmente := word == ""
		for {
			idx := strings.Index(word, "$")
			if idx == -1 {
				break
			}
			if idx+1 >= len(word) {
				break
			}
			var inicioNome, fimNome, fimSubstituicao int
			comChaves := word[idx+1] == '{'
			if comChaves {
				inicioNome = idx + 2
				idxChaveFechada := strings.Index(word[inicioNome:], "}")
				if idxChaveFechada == -1 {
					break
				}
				fimNome = inicioNome + idxChaveFechada
				fimSubstituicao = fimNome + 1
			} else {
				inicioNome = idx + 1
				fimNome = inicioNome
				for fimNome < len(word) {
					char := rune(word[fimNome])
					if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' {
						fimNome++
					} else {
						break
					}
				}
				fimSubstituicao = fimNome
			}
			if inicioNome == fimNome {
				break
			}
			nomeVariavel := word[inicioNome:fimNome]
			valor, existe := declareVariable[nomeVariavel]
			if !existe {
				valor = ""
			}
			word = word[:idx] + valor + word[fimSubstituicao:]
		}
		if eraVaziaOriginalmente || word != "" {
			linhaExpandida = append(linhaExpandida, word)
		}
	}
	return linhaExpandida
}
