package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/chzyer/readline"
)

var comandosValidos = []string{"echo ", "exit "}

func ReadlineInit() *readline.Instance {

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    &validadorTabCompleter{},
		HistoryFile:     "/tmp/readline_history.tmp",
		InterruptPrompt: "^C",
	})
	if err != nil {
		log.Fatal(err)
	}

	return rl

}

type validadorTabCompleter struct{}

func (v *validadorTabCompleter) Do(line []rune, pos int) (newLine [][]rune, lenght int) {
	textoDigitado := string(line[:pos])
	if textoDigitado == "" {
		return nil, 0
	}

	sugestoesEncontradas := make(map[string]bool)

	for _, cmd := range comandosValidos {
		if strings.HasPrefix(cmd, textoDigitado) {
			sugestoesEncontradas[cmd] = true
		}
	}
	pathenv := os.Getenv("PATH")
	diretorios := filepath.SplitList(pathenv)

	for _, dir := range diretorios {
		arquivos, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, arquivo := range arquivos {
			if arquivo.IsDir() {
				continue
			}
			nomeArquivo := arquivo.Name()

			if strings.HasPrefix(nomeArquivo, textoDigitado) {
				info, err := arquivo.Info()
				if err == nil {
					if info.Mode()&0111 != 0 {
						sugestoesEncontradas[nomeArquivo] = true
					}
				}
			}
		}
	}
	if len(sugestoesEncontradas) == 0 {
		fmt.Print("\x07")
	}

	var correspondencias [][]rune
	for sugestao := range sugestoesEncontradas {
		sugestaoComEspaco := sugestao + " "
		resto := strings.TrimPrefix(sugestaoComEspaco, textoDigitado)
		correspondencias = append(correspondencias, []rune(resto))
	}
	return correspondencias, len(textoDigitado)
}
