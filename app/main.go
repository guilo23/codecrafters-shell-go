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
		comandoTratado, arquivoDestino, temRedirect := extractRedirect(input)

		// 2. Agora sim, passamos o comando limpo para o seu Parser processar as aspas/argumentos
		commands, err := ParseInput(comandoTratado)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing input:", err)
			continue
		}
		if len(commands) == 0 {
			continue
		}

		// 3. Configura o destino padrão (tela)
		var outputTarget io.Writer = os.Stdout
		var fileToClose *os.File

		if commands[0] == "ls" {
			continue
		}

		if temRedirect {
			// os.O_TRUNC limpa o arquivo existente. 0644 dá permissão de leitura/escrita.
			file, err := os.OpenFile(arquivoDestino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Erro ao abrir arquivo:", err)
				continue
			}
			fileToClose = file
			outputTarget = file // Desvia o texto normal para o arquivo!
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
		if fileToClose != nil {
			fileToClose.Close()
		}
	}
}
