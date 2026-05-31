package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/chzyer/readline"
)

var comandosValidos = []string{"echo", "exit"}
var count int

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
	sugestoesEncontradas := make(map[string]bool)
	if textoDigitado == "" {
		return nil, 0
	}
	if textoDigitado == v.ultimoTextoDigitado {
		v.contadorTab++
	} else {
		v.ultimoTextoDigitado = textoDigitado
		v.contadorTab = 1
	}

	var alvoBusca string

	if completionRegistry[strings.Fields(textoDigitado)[0]] != "" {
		enviroments := os.Environ()
		compLine := fmt.Sprintf("COMP_LINE=%s", textoDigitado)
		compPoint := fmt.Sprintf("COMP_POINT=%s", strconv.Itoa(pos))
		enviroments = append(enviroments, compLine, compPoint)
		tmp := strings.Fields(textoDigitado)

		cmdPrincipal := tmp[0]
		palavraAtual := tmp[len(tmp)-1]

		palavraAnterior := ""
		if len(tmp) >= 2 {
			palavraAnterior = tmp[len(tmp)-2]
		}
		cmd := exec.Command(completionRegistry[tmp[0]], cmdPrincipal, palavraAtual, palavraAnterior)
		cmd.Env = enviroments
		resultadoByte, err := cmd.Output()
		if err != nil {

		}
		sugestaoLimpa := strings.TrimSpace(string(resultadoByte))
		if sugestaoLimpa == "" {
			fmt.Print("\x07")
			v.contadorTab = 0
			v.ultimoTextoDigitado = ""
			return nil, 0
		}
		sugestoes := strings.Split(sugestaoLimpa, "\n")
		for _, sugestao := range sugestoes {
			sugestoesEncontradas[sugestao] = true
			ultimoEspacoIdx := strings.LastIndex(textoDigitado, " ")
			alvoBusca = textoDigitado[ultimoEspacoIdx+1:]
		}
	} else {
		if strings.Contains(textoDigitado, " ") {

			ultimoEspacoIdx := strings.LastIndex(textoDigitado, " ")
			alvoBusca = textoDigitado[ultimoEspacoIdx+1:]

			diretorioDeBusca := "."
			prefixoArquivo := alvoBusca

			if strings.Contains(alvoBusca, "/") {
				ultimoSlashIdx := strings.LastIndex(alvoBusca, "/")

				diretorioDeBusca = alvoBusca[:ultimoSlashIdx+1]

				prefixoArquivo = alvoBusca[ultimoSlashIdx+1:]
			}

			arquivos, err := os.ReadDir(diretorioDeBusca)
			if err == nil {
				for _, arquivo := range arquivos {
					nomeArquivo := arquivo.Name()
					if strings.HasPrefix(nomeArquivo, prefixoArquivo) {
						var caminhoCompleto string
						if diretorioDeBusca == "." && arquivo.IsDir() {
							caminhoCompleto = nomeArquivo + "/"
						} else if diretorioDeBusca == "." {
							caminhoCompleto = nomeArquivo
						} else {
							if arquivo.IsDir() {
								caminhoCompleto = diretorioDeBusca + nomeArquivo + "/"
							} else {
								caminhoCompleto = diretorioDeBusca + nomeArquivo
							}
						}
						sugestoesEncontradas[caminhoCompleto] = true
					}
				}
			}
		} else {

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
	var sugestaoUnica string
	if len(listaSugestoes) == 1 {
		if strings.HasSuffix(listaSugestoes[0], "/") {
			v.contadorTab = 0
			sugestaoUnica = listaSugestoes[0]
		} else {
			v.contadorTab = 0
			sugestaoUnica = listaSugestoes[0] + " "
		}
		resto := strings.TrimPrefix(sugestaoUnica, alvoBusca)
		return [][]rune{[]rune(resto)}, len(textoDigitado)
	}

	lcp := lastComumPrefix(listaSugestoes)
	if len(lcp) > len(alvoBusca) {
		v.contadorTab = 0
		trechoExpansao := strings.TrimPrefix(lcp, alvoBusca)
		return [][]rune{[]rune(trechoExpansao)}, len(textoDigitado)
	}

	if v.contadorTab == 1 {
		fmt.Print("\x07")
		return nil, 0
	}
	if v.contadorTab >= 2 {
		fmt.Print("\r\n")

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
