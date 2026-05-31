package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
)

var builting = map[string]bool{
	"echo":     true,
	"type":     true,
	"cd":       true,
	"exit":     true,
	"pwd":      true,
	"complete": true,
	"jobs":     true,
	"history":  true,
	"declare":  true,
}

type EstagioCmd struct {
	Args        []string
	Stdin       io.Reader
	Stdout      io.Writer
	PipeToClose *os.File
}

var completionRegistry = make(map[string]string)
var freeJobs []int
var historicoSincronizadoIndex int
var declareVariable = make(map[string]string)

func SetEcho(w io.Writer, args []string) {
	fmt.Fprintln(w, strings.Join(args, " "))
}

func SetType(w io.Writer, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "type: missing argument")
		return
	}
	if builting[args[0]] {
		fmt.Fprintln(w, args[0]+" is a shell builtin")
	} else if path, _ := exec.LookPath(args[0]); path != "" {
		fmt.Fprintln(w, args[0]+" is "+path)
	} else {
		fmt.Fprintln(w, args[0]+": not found")
	}
}
func SetPwd(w io.Writer, args []string) {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "pwd:", err)
		return
	}
	fmt.Fprintln(w, dir)
}
func SetCd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "cd: missing argument")
		return
	}
	if args[0] == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "cd: ", err)
			return
		}
		args[0] = home
	}

	err := os.Chdir(args[0])

	if err != nil {
		fmt.Fprintf(
			os.Stderr,
			"cd: %s: No such file or directory\n",
			args[0],
		)
	}
}
func setComplete(w io.Writer, arg []string) {
	if len(arg) == 2 && arg[0] == "-p" {
		comando := arg[1]
		scriptPath, existe := completionRegistry[comando]
		if existe {
			fmt.Fprintf(w, "complete -C '%s' %s\n", scriptPath, comando)
		} else {

			fmt.Fprintf(w, "complete: %s: no completion specification\n", comando)
		}
	} else if len(arg) == 3 && arg[0] == "-C" {
		scriptPath := arg[1]
		comando := arg[2]
		completionRegistry[comando] = scriptPath
	} else if len(arg) == 2 && arg[0] == "-r" {
		delete(completionRegistry, arg[1])
	}
}
func setJobs() {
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
		} else {
			fmt.Printf("[%d]%s%-24s %s &\n", job.JobID, marker, job.Status, job.Command)
		}
	}
	for _, id := range jobsParaRemover {
		delete(jobTable, id)
	}
}
func setHistory(w io.Writer, args []string) {
	inicio := 0
	totalEntradas := len(historicoComandos)
	if len(args) >= 2 && args[0] == "-a" {
		caminhoArquivo := args[1]
		file, err := os.OpenFile(caminhoArquivo, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "history: erro ao abrir arquivo:", err)
			return
		}
		defer file.Close()

		for i := historicoSincronizadoIndex; i < len(historicoComandos); i++ {
			fmt.Fprintln(file, historicoComandos[i])
		}
		historicoSincronizadoIndex = len(historicoComandos)
		return
	}
	if len(args) >= 2 && args[0] == "-w" {
		caminhoArquivo := args[1]
		file, err := os.OpenFile(caminhoArquivo, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "history: erro ao abrir arquivo:", err)
			return
		}
		defer file.Close()
		for _, cmd := range historicoComandos {
			fmt.Fprintln(file, cmd)
		}
		historicoSincronizadoIndex = len(historicoComandos)
		return
	}
	if len(args) >= 2 && args[0] == "-r" {
		caminhoArquivo := args[1]
		file, err := os.Open(caminhoArquivo)
		if err != nil {
			fmt.Fprintln(os.Stderr, "history: erro ao abrir arquivo:", err)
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
		return
	}
	if len(args) > 0 {
		limite, err := strconv.Atoi(args[0])
		if err == nil && limite > 0 {

			inicio = totalEntradas - limite

			if inicio < 0 {
				inicio = 0
			}
		}
	}
	for i := inicio; i < totalEntradas; i++ {
		fmt.Fprintf(w, "  %5d  %s\n", i+1, historicoComandos[i])
	}
}
func setDeclare(args []string) {
	if len(args) == 1 {
		env := strings.SplitN(args[0], "=", 2)
		if idValido(env[0]) {
			declareVariable[env[0]] = env[1]
		} else {
			fmt.Printf("declare: `%s=%s': not a valid identifier\n", env[0], env[1])
		}
	}
	if len(args) >= 2 && args[0] == "-p" {
		if declareVariable[args[1]] != "" {
			env := declareVariable[args[1]]
			fmt.Printf("declare -- %s=\"%s\"\n", args[1], env)
		} else {
			fmt.Printf("declare: %s: not found\n", args[1])
		}
	}
}
func ExecuteCommand(args []string, stdout io.Writer, stderr io.Writer) {
	if len(args) == 0 {
		return
	}
	cmd := exec.Command(args[0], args[1:]...)

	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = os.Stdin

	err := cmd.Run()
	if err != nil {
		if _, ok := err.(*exec.Error); ok {
			fmt.Fprintln(stderr, args[0]+": command not found")
		}
	}
}

func multiForkFunc(estagios [][]string) {
	numEstagios := len(estagios)
	comandosAoVivo := make([]EstagioCmd, numEstagios)
	for i, cmd := range estagios {
		comandosAoVivo[i] = EstagioCmd{Args: cmd}
	}

	comandosAoVivo[0].Stdin = os.Stdin
	comandosAoVivo[numEstagios-1].Stdout = os.Stdout

	for i := 0; i < numEstagios-1; i++ {
		pr, pw, _ := os.Pipe()
		comandosAoVivo[i].Stdout = pw
		comandosAoVivo[i].PipeToClose = pw
		comandosAoVivo[i+1].Stdin = pr
	}

	var wg sync.WaitGroup
	for i := range comandosAoVivo {
		cmdAtual := comandosAoVivo[i]
		wg.Add(1)
		go func(c EstagioCmd) {
			defer wg.Done()
			forkBuiltin(c.Args, c.Stdin, c.Stdout)
			if c.PipeToClose != nil {
				c.PipeToClose.Close()
			}
			if c.Stdin != nil && c.Stdin != os.Stdin {
				if f, ok := c.Stdin.(*os.File); ok {
					f.Close()
				}
			}
		}(cmdAtual)
	}

	wg.Wait()
}
func forkBuiltin(args []string, entrada io.Reader, saida io.Writer) {
	switch args[0] {
	case "echo":
		SetEcho(saida, args[1:])
	case "pwd":
		SetPwd(saida, args[1:])
	case "type":
		SetType(saida, args[1:])
	default:
		pathCompleto, err := exec.LookPath(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "Comando não encontrado no PATH:", args[0])
			return
		}
		cmd := exec.Command(pathCompleto, args[1:]...)

		cmd.Env = os.Environ()

		cmd.Stdin = entrada
		cmd.Stdout = saida
		cmd.Stderr = os.Stderr

		err = cmd.Run()
		if err != nil {
			if strings.Contains(err.Error(), "broken pipe") {
				return
			}
			fmt.Fprintln(os.Stderr, "Erro ao executar:", err)
		}
	}
}
