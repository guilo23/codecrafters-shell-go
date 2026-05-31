package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"
)

var _ = fmt.Print
var historicoComandos []string

func main() {
	histFile()
	rl := ReadlineInit()
	defer rl.Close()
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
		commands, err := ParseInput(comandoTratado)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing input:", err)
			continue
		}
		if len(commands) == 0 {
			continue
		}
		estagios := parsePipe(commands)
		if len(estagios) > 1 {
			multiForkFunc(estagios)
			reapAuto()
		} else {
			commands = estagios[0]
			if strings.TrimSpace(line) != "" {
				historicoComandos = append(historicoComandos, strings.TrimSpace(line))
			}
			var outputTarget io.Writer = os.Stdout
			var errorTarget io.Writer = os.Stderr
			var fileToClose *os.File
			var file *os.File

			if temRedirect {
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
			if commands[len(commands)-1] == "&" {
				commands = commands[:len(commands)-1]
				Background(commands)
				continue
			}
			commands, err := ParseInput(comandoTratado)
			if err != nil {
			}
			commands = parseVariable(commands)

			if len(commands) == 0 {
				continue
			}

			switch commands[0] {
			case "exit":
				persistFile()
				os.Exit(0)
			case "pwd":
				SetPwd(outputTarget, commands[1:])
			case "echo":
				SetEcho(outputTarget, commands[1:])
			case "type":
				SetType(outputTarget, commands[1:])
			case "cd":
				SetCd(commands[1:])
			case "complete":
				setComplete(outputTarget, commands[1:])
			case "jobs":
				setJobs()
			case "history":
				setHistory(outputTarget, commands[1:])
			case "declare":
				setDeclare(commands[1:])
			default:
				ExecuteCommand(commands, outputTarget, errorTarget)
			}
			if fileToClose != nil {
				fileToClose.Close()
			}
			reapAuto()
		}
	}
}
