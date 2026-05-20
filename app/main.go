package main

import (
	"bufio"
	"fmt"
	"os"
)

var _ = fmt.Print

func main() {

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("$ ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command:", err)
			os.Exit(1)
		}
		commands, err := ParseInput(input)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing input:", err)
			continue
		}
		if len(commands) == 0 {
			continue
		}
		switch commands[0] {
		case "exit":
			os.Exit(0)
		case "pwd":
			SetPwd(commands[1:])
		case "echo":
			SetEcho(commands[1:])
		case "type":
			SetType(commands[1:])
		case "cd":
			SetCd(commands[1:])
		default:
			ExecuteCommand(commands)
		}
	}
}
