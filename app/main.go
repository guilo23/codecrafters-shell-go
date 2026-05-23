package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/chzyer/readline"
)

var _ = fmt.Print

func main() {
	completer := readline.NewPrefixCompleter(
		readline.PcItem("echo"),
		readline.PcItem("exit"),
	)

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "&s ",
		AutoComplete:    completer,
		HistoryFile:     "/tmp/readline_history.tmp",
		InterruptPrompt: "^C",
	})
	if err != nil {
		log.Fatal(err)
	}

	for {

		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			continue
		} else if err == io.EOF {
			break
		} else if err != nil {
			fmt.Println("erro de leitura", err)
			break
		}

		comandoTratado, arquivoDestino, tipoRedirect, temRedirect := extractRedirect(line)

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
		var errorTarget io.Writer = os.Stderr
		var fileToClose *os.File
		var file *os.File

		if temRedirect {
			// os.O_TRUNC limpa o arquivo existente. 0644 dá permissão de leitura/escrita.
			if tipoRedirect == "appendStdout" || tipoRedirect == "appendStderr" {
				file, err = os.OpenFile(arquivoDestino, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
			} else {
				file, err = os.OpenFile(arquivoDestino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "Erro ao abrir arquivo:", err)
				continue
			}
			fileToClose = file
			if tipoRedirect == "stderr" || tipoRedirect == "appendStderr" {
				errorTarget = file
			} else {
				outputTarget = file
			}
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
			ExecuteCommand(commands, outputTarget, errorTarget)
		}
		if fileToClose != nil {
			fileToClose.Close()
		}
	}
}
