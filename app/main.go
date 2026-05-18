package main

import (
	"fmt"
	"bufio"
	"os"
	"os/exec"
	"strings"
)
var _ = fmt.Print

func main() {

	builting := map[string]bool{
	"echo": true,
	"type": true,
	"exit": true,
	"pwd": true,
}
	reader := bufio.NewReader(os.Stdin)
	for{
		fmt.Print("$ ")

		command,err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command:", err)
			os.Exit(1)
		}
		command = strings.TrimSpace(command)
		if command == "exit" {
			os.Exit(0)
		}else if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])
		} else if strings.HasPrefix(command,"type ") {
			arg := strings.TrimSpace(command[5:])
				if  builting[arg] {
					fmt.Println(arg + " is a shell builtin")
				}else if path,_ := exec.LookPath(arg); path != "" {
					fmt.Println(arg + " is " + path)
				}else{
					fmt.Println(arg + ": not found")
				}
			} else if strings.HasPrefix(command, "pwd  ") {
			dir,err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error getting working directory:", err)
				os.Exit(1)
			}
			fmt.Println(dir)
			} else if len(strings.Fields(command)) > 0{
			args := strings.Fields(command)
			cmd := exec.Command(args[0], args[1:]...)

			cmd.Stdout = os.Stdout

			cmd.Stderr = os.Stderr

			err := cmd.Run()

			if err != nil {

				fmt.Println(command + ": command not found")

			}
			} else {
				fmt.Println(command + ": command not found")
		}
	}
}
