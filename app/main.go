package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
)
var _ = fmt.Print

func main() {

	builting := map[string]bool{
	"echo": true,
	"type": true,
	"exit": true,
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
		} else if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])
		} else if strings.HasPrefix(command,"type ") {
			arg := strings.TrimSpace(command[5:])
				if  builting[arg] {
					fmt.Println(arg + " is a shell builtin")
				} else{
					fmt.Println(arg + ": command not found")
				}
			} else {
				fmt.Println(command + ": command not found")
		}
	}
}
