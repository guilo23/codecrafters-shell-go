package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chzyer/readline"
)

var comandosValidos = []string{"echo", "exit"}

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

type validadorTabCompleter struct {
	ultimoTextoDigitado string
	contadorTab         int
}

func (v *validadorTabCompleter) Do(line []rune, pos int) (newLine [][]rune, lenght int) {
	textoDigitado := string(line[:pos])
	if textoDigitado == "" {
		return nil, 0
	}
	if textoDigitado == v.ultimoTextoDigitado {
		v.contadorTab++
	} else {
		v.ultimoTextoDigitado = textoDigitado
		v.contadorTab = 1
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
		v.contadorTab = 0
		v.ultimoTextoDigitado = ""
		return nil, 0
	}

	var listaSugestoes []string
	for sug := range sugestoesEncontradas {
		listaSugestoes = append(listaSugestoes, sug)
	}
	sort.Strings(listaSugestoes)

	if len(listaSugestoes) == 1 {
		v.contadorTab = 0
		sugestaoUnica := listaSugestoes[0] + " "
		resto := strings.TrimPrefix(sugestaoUnica, textoDigitado)

		return [][]rune{[]rune(resto)}, len(textoDigitado)
	}

	lcp := lastComumPrefix(listaSugestoes)
	if len(lcp) > len(textoDigitado) {
		v.contadorTab = 0

		trechoExpansao := strings.TrimPrefix(lcp, textoDigitado)

		return [][]rune{[]rune(trechoExpansao)}, len(textoDigitado)
	}

	if v.contadorTab == 1 {
		fmt.Print("\x07")
		return nil, 0
	}
	if v.contadorTab >= 2 {
		fmt.Print("\r\n")

		fmt.Print(strings.Join(listaSugestoes, " "))

		fmt.Printf("\r\n$ %s", textoDigitado)

		v.contadorTab = 0
		return nil, 0
	}
	return nil, 0
}
func lastComumPrefix(listaSugestoes []string) string {
	primeiro := listaSugestoes[0]
	ultima := listaSugestoes[len(listaSugestoes)-1]

	menorComprimento := len(primeiro)

	if len(ultima) < menorComprimento {
		menorComprimento = len(ultima)
	}

	var lcp strings.Builder
	for i := 0; i < menorComprimento; i++ {
		if primeiro[i] == ultima[i] {
			lcp.WriteByte(primeiro[i])
		} else {
			break
		}
	}
	return lcp.String()
}
