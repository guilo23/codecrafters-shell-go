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
	fmt.Println(strings.Join(args, " "))
}
func SetType(w io.Writer, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "type: missing argument")
		return
	}
	if builting[args[0]] {
		fmt.Println(args[0] + " is a shell builtin")
	} else if path, _ := exec.LookPath(args[0]); path != "" {
		fmt.Println(args[0] + " is " + path)
	} else {
		fmt.Println(args[0] + ": not found")
	}
}
func SetPwd(w io.Writer, args []string) {
	dir, err := os.Getwd()

	if err != nil {
		fmt.Fprintln(os.Stderr, "pwd:", err)
		return
	}

	fmt.Println(w, dir)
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

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err := cmd.Run()

	if err != nil {
		fmt.Fprintln(os.Stderr, args[0]+": command not found")
	}
}
