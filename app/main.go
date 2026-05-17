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
		}
		commandParts := strings.Fields(command)
		if commandParts[0] == "echo" {
			fmt.Fprintln(os.Stdout, strings.Join(commandParts[1:], " "))
			continue
		}
		fmt.Println(command + ": command not found")
	}
}
