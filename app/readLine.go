package main

import (
	"fmt"
	"log"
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
	var correspondencias [][]rune
	var encontrouComando = false

	for _, cmd := range comandosValidos {
		if strings.HasPrefix(cmd, textoDigitado) {
			encontrouComando = true
			resto := strings.TrimPrefix(cmd, textoDigitado)
			correspondencias = append(correspondencias, []rune(resto))
		}
	}
	if !encontrouComando {
		fmt.Print("\x07")
		return nil, 0
	}
	return correspondencias, len(textoDigitado)
}
