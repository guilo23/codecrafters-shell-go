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

func (v *validadorTabCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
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
	var alvoBusca string

	// ---- PASSO 1: COLETA DE DADOS ----
	if strings.Contains(textoDigitado, " ") {
		// Se houver espaço, isolamos o argumento final do comando
		ultimoEspacoIdx := strings.LastIndex(textoDigitado, " ")
		alvoBusca = textoDigitado[ultimoEspacoIdx+1:]

		// Configuração padrão para o diretório atual
		diretorioDeBusca := "."
		prefixoArquivo := alvoBusca

		// SE O ARGUMENTO CONTIVER BARRA, ELE ESTÁ NAVEGANDO EM SUBPASTAS
		if strings.Contains(alvoBusca, "/") {
			ultimoSlashIdx := strings.LastIndex(alvoBusca, "/")

			// Tudo até a última barra é o diretório (ex: "path/to/")
			diretorioDeBusca = alvoBusca[:ultimoSlashIdx+1]

			// Tudo depois da última barra é o prefixo do arquivo (ex: "f")
			prefixoArquivo = alvoBusca[ultimoSlashIdx+1:]
		}

		// Abre a pasta dinâmica encontrada
		arquivos, err := os.ReadDir(diretorioDeBusca)
		if err == nil {
			for _, arquivo := range arquivos {
				nomeArquivo := arquivo.Name()
				if strings.HasPrefix(nomeArquivo, prefixoArquivo) {
					// REGRA CRUCIAL: Se buscamos dentro de uma subpasta, a sugestão
					// precisa carregar o caminho da pasta junto (ex: "path/to/" + "file.txt")
					var caminhoCompleto string
					if diretorioDeBusca == "." {
						caminhoCompleto = nomeArquivo
					} else {
						caminhoCompleto = diretorioDeBusca + nomeArquivo
					}
					sugestoesEncontradas[caminhoCompleto] = true
				}
			}
		}
	} else {
		// ---- BUSCA DE COMANDOS (SEM ALTERAÇÃO) ----
		alvoBusca = textoDigitado

		for _, cmd := range comandosValidos {
			if strings.HasPrefix(cmd, alvoBusca) {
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

				if strings.HasPrefix(nomeArquivo, alvoBusca) {
					info, err := arquivo.Info()
					if err == nil && info.Mode()&0111 != 0 {
						sugestoesEncontradas[nomeArquivo] = true
					}
				}
			}
		}
	}

	// ---- PASSO 2: PROCESSAMENTO UNIFICADO (LCP E DECISÕES) ----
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

	// CASO A: Única correspondência encontrada (Completa com espaço no final)
	if len(listaSugestoes) == 1 {
		v.contadorTab = 0
		sugestaoUnica := listaSugestoes[0] + " "

		// O desconto do prefixo para o readline continua sendo baseado no alvoBusca completo
		resto := strings.TrimPrefix(sugestaoUnica, alvoBusca)
		return [][]rune{[]rune(resto)}, len(textoDigitado)
	}

	// CASO B: Múltiplas correspondências (Aplica LCP)
	lcp := lastComumPrefix(listaSugestoes)
	if len(lcp) > len(alvoBusca) {
		v.contadorTab = 0
		trechoExpansao := strings.TrimPrefix(lcp, alvoBusca)
		return [][]rune{[]rune(trechoExpansao)}, len(textoDigitado)
	}

	// Ambiguidade real (Bipa ou lista as opções)
	if v.contadorTab == 1 {
		fmt.Print("\x07")
		return nil, 0
	}
	if v.contadorTab >= 2 {
		fmt.Print("\r\n")

		// Dica para exibição limpa: se os caminhos forem longos, você pode optar por exibir
		// apenas o nome base do arquivo na listagem, mas o teste aceita listar o caminho completo também.
		fmt.Print(strings.Join(listaSugestoes, "  "))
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
