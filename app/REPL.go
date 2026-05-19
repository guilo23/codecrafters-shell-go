package main

import (
	"fmt"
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

func SetEcho(args []string) {
	fmt.Println(strings.Join(args, " "))
}
func SetType(args []string) {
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
func SetPwd(args []string) {
	dir, err := os.Getwd()

	if err != nil {
		fmt.Fprintln(os.Stderr, "pwd:", err)
		return
	}

	fmt.Println(dir)
}
func SetCd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "cd: missing argument")
		return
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
func ExecuteCommand(args []string) {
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

// 		} else if strings.HasPrefix(command, "echo ") {
// 			fmt.Println(command[5:])
// 		} else if strings.HasPrefix(command, "type ") {
// 			arg := strings.TrimSpace(command[5:])
// 			if builting[arg] {
// 				fmt.Println(arg + " is a shell builtin")
// 			} else if path, _ := exec.LookPath(arg); path != "" {
// 				fmt.Println(arg + " is " + path)
// 			} else {
// 				fmt.Println(arg + ": not found")
// 			}
// 		} else if strings.HasPrefix(command, "pwd") {
// 			dir, err := os.Getwd()
// 			if err != nil {
// 				fmt.Fprintln(os.Stderr, "Error getting working directory:", err)
// 				os.Exit(1)
// 			}
// 			fmt.Println(dir)
// 		} else if len(strings.Fields(command)) > 0 {
// 			args := strings.Fields(command)
// 			cmd := exec.Command(args[0], args[1:]...)

// 			cmd.Stdout = os.Stdout

// 			cmd.Stderr = os.Stderr

// 			err := cmd.Run()

// 			if err != nil {

// 				fmt.Println(command + ": command not found")

// 			}
// 		} else {
// 			fmt.Println(command + ": command not found")
// 		}
// 	}
// }
