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

func ParseInput(input string) ([]string, error) {
	input = strings.TrimSuffix(input, "\n")
	var commands []string
	var actualArgs strings.Builder
	var quoteChar rune
	escaped := false
	runes := []rune(input)
	for command := range runes {
		char := runes[command]
		if escaped {
			actualArgs.WriteRune(runes[command])
			escaped = false
			continue
		}
		if char == '\\' && quoteChar != '\'' {
			escaped = true
			continue
		}
		if char == '\'' || char == '"' {
			if quoteChar == 0 {
				// Abre o modo de aspas para esse caractere específico
				quoteChar = char
				continue
			} else if quoteChar == char {
				// Fecha o modo de aspas se encontrar o par correspondente
				quoteChar = 0
				continue
			}
			// Se encontrar uma '"' dentro de '\'' (ou vice-versa), trata como texto normal
		}
		if char == ' ' && quoteChar == 0 {
			if actualArgs.Len() > 0 {
				commands = append(commands, actualArgs.String())
				actualArgs.Reset()
			}
			continue
		}
		actualArgs.WriteRune(runes[command])
	}
	if escaped {
		actualArgs.WriteRune('\\')
	}
	if actualArgs.Len() > 0 {
		commands = append(commands, actualArgs.String())
	}
	if quoteChar != 0 {
		return nil, fmt.Errorf("Syntax error: unmatched %c", quoteChar)
	}
	return commands, nil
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
	if args[0] == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "cd: ", err)
			return
		}
		args[0] = home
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
