package main

import (
	"bufio"
	"fmt"
	"io"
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

		var outputTarget io.Writer = os.Stdout

		limpo, arquivoDestino, temRedirect := checkRedirect(commands)
		commands = limpo

		if temRedirect {
			file, err := os.OpenFile(arquivoDestino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Erro ao abrir arquivo", err)
				continue
			}
			defer file.Close()
			outputTarget = file
		}
		if len(commands) == 0 {
			continue
		}
		switch commands[0] {
		case "exit":
			os.Exit(0)
		case "pwd":
			SetPwd(outputTarget, commands[1:])
		case "echo":
			SetEcho(outputTarget, commands[1:])
		case "type":
			SetType(outputTarget, commands[1:])
		case "cd":
			SetCd(commands[1:])
		default:
			ExecuteCommand(commands, outputTarget)
		}
	}
}
