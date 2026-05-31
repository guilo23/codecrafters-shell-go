package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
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
}

var completionRegistry = make(map[string]string)
var freeJobs []int

func SetEcho(w io.Writer, args []string) {
	fmt.Fprintln(w, strings.Join(args, " "))
}

func SetType(w io.Writer, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "type: missing argument")
		return
	}
	// Mudados para fmt.Fprintln usando o 'w'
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

// func forkFunc(args [][]string) {
// 	pr, pw, err := os.Pipe()
// 	if err != nil {
// 		fmt.Fprintln(os.Stderr, "Erro ao criar pipe:", err)
// 		return
// 	}
// 	chEsquerda := make(chan struct{})
// 	chDireita := make(chan struct{})

// 	go func() {
// 		forkBuiltin(args[0][0:], os.Stdin, pw)
// 		defer pw.Close()
// 		close(chEsquerda)
// 	}()
// 	go func() {
// 		forkBuiltin(args[1][0:], pr, os.Stdout)
// 		defer pr.Close()
// 		close(chDireita)
// 	}()

// 	<-chEsquerda
// 	<-chDireita

// }
type prefixWriter struct {
	prefix string
}

// O método Write faz com que o prefixWriter implemente a interface io.Writer.
// Ele joga tudo no os.Stderr para não interferir nos testes do CodeCrafters.
func (pw *prefixWriter) Write(p []byte) (n int, err error) {
	fmt.Fprintf(os.Stderr, "%s%s", pw.prefix, string(p))
	return len(p), nil
}
func multiForkFunc(estagios [][]string) {
	var inputAtual io.Reader = os.Stdin
	var wg sync.WaitGroup
	numEstagios := len(estagios)

	// Listas para fechar os arquivos no processo pai após disparar o loop
	var escritoresParaFechar []*os.File
	var leitoresParaFechar []*os.File

	for i, comando := range estagios {
		var stdinDoEstagio io.Reader = inputAtual
		var stdoutDoEstagio io.Writer

		var pr *os.File
		var pw *os.File
		var err error

		if i < numEstagios-1 {
			pr, pw, err = os.Pipe()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Erro ao criar pipe:", err)
				return
			}
			stdoutDoEstagio = pw
			inputAtual = pr

			escritoresParaFechar = append(escritoresParaFechar, pw)
			leitoresParaFechar = append(leitoresParaFechar, pr)
		} else {
			stdoutDoEstagio = os.Stdout
		}

		// === CORREÇÃO 1: ISOLAMENTO REAL DE MEMÓRIA ===
		// Forçamos a criação de um novo espaço físico na memória para os argumentos.
		// Isso impede que a goroutine do "cat" seja atropelada pelos argumentos do "wc".
		localComando := make([]string, len(comando))
		copy(localComando, comando)

		localStdin := stdinDoEstagio
		localStdout := stdoutDoEstagio
		localPw := pw

		wg.Add(1)
		go func(cmdArgs []string, entrada io.Reader, saida io.Writer, escritorDoPipe *os.File, indice int) {
			defer wg.Done()

			// 1. ANUNCIAR O INÍCIO DO ESTÁGIO (No Stderr, invisível para o teste)
			fmt.Fprintf(os.Stderr, "\n--- [Estágio %d: %v] ---\n", indice, cmdArgs)

			// 2. CLONAR A ENTRADA: Tudo o que o comando ler, vai printar no terminal com o prefixo "[In]"
			leitorInspecionado := io.TeeReader(entrada, &prefixWriter{prefix: fmt.Sprintf("[Estágio %d In]: ", indice)})

			// 3. CLONAR A SAÍDA: Tudo o que o comando escrever, vai para o destino real E para o terminal com o prefixo "[Out]"
			escritorInspecionado := io.MultiWriter(saida, &prefixWriter{prefix: fmt.Sprintf("[Estágio %d Out]: ", indice)})

			// 4. PASSA AS VERSÕES INSPECIONADAS PARA O COMANDO
			forkBuiltin(cmdArgs, leitorInspecionado, escritorInspecionado)

			if escritorDoPipe != nil {
				escritorDoPipe.Close()
			}
		}(localComando, localStdin, localStdout, localPw, i)
	}

	// === CORREÇÃO 2: FECHAMENTO COMPLETO NO PAI ===
	// O processo pai precisa abrir mão de todas as pontas dos canos criados,
	// senão os comandos filhos ficam esperando dados eternamente.
	for _, pw := range escritoresParaFechar {
		pw.Close()
	}
	for _, pr := range leitoresParaFechar {
		pr.Close()
	}

	// Espera todos os estágios do pipeline terminarem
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
		cmd := exec.Command(args[0], args[1:]...)

		// Vinculação direta e sem margem para erros de inversão:
		cmd.Stdin = entrada
		cmd.Stdout = saida
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		if err != nil {
			if strings.Contains(err.Error(), "broken pipe") {
				return
			}
			fmt.Fprintln(os.Stderr, err)
		}
	}
}
