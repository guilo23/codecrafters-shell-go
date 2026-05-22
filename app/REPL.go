package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

var builting = map[string]bool{
	"echo": true,
	"type": true,
	"cd":   true,
	"exit": true,
	"pwd":  true,
}

func SetEcho(w io.Writer, args []string) {
	// Mudado de fmt.Println para fmt.Fprintln usando o 'w'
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
	// Corrigido: Removido o 'w' de dentro dos argumentos comuns do fmt.Println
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
func ExecuteCommand(args []string, stdout io.Writer) {
	if len(args) == 0 {
		return
	}

	cmd := exec.Command(args[0], args[1:]...)

	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err := cmd.Run()
	if err != nil {
		// Verificamos se o erro foi especificamente que o executável não foi achado no PATH
		if _, ok := err.(*exec.Error); ok {
			fmt.Fprintln(os.Stderr, args[0]+": command not found")
		}
		// Se for outro tipo de erro (como ExitError), o próprio programa (cat)
		// já printou o erro dele no os.Stderr, então não printamos nada!
	}
}
