package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
)


var _ = fmt.Print

func main() {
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
		}
		else if strings.HasPrefix(command,"type ") {
			fmt.Println(command[5:] + "is a shell builtin")
		} else {
		fmt.Println(command + ": command not found")
		}
	}
}
