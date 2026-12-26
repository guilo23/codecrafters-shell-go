# Shell em Go

[![CI](https://github.com/guilo23/codecrafters-shell-go/actions/workflows/ci.yml/badge.svg)](https://github.com/guilo23/codecrafters-shell-go/actions/workflows/ci.yml)

Um shell interativo escrito em Go, feito no desafio
["Build Your Own Shell"](https://app.codecrafters.io/courses/shell/overview) do CodeCrafters.
O desafio define as etapas e os testes; a implementação é minha.

```console
$ echo ola mundo | tr a-z A-Z
OLA MUNDO
$ declare NOME=shell
$ echo ${NOME} > saida.txt
$ sleep 10 &
[1] 4242
$ jobs
[1]+  Running                  sleep 10 &
```

## O que ele faz

- Comandos internos: `echo`, `cd`, `pwd`, `type`, `history`, `jobs`, `declare`, `complete` e `exit`
- Execução de programas do `PATH`
- Pipes com vários estágios, que rodam ao mesmo tempo
- Redirecionamento com `>`, `>>`, `2>` e `2>>`
- Aspas simples, aspas duplas e `\`
- Variáveis com `$NOME` e `${NOME}`
- Processos em segundo plano com `&`
- Histórico em arquivo, com `HISTFILE` e `history -r`, `-w` e `-a`
- Autocompletar com Tab para comandos, arquivos e scripts registrados com `complete -C`

## Como rodar

Precisa do Go 1.26 ou mais novo.

```sh
git clone https://github.com/guilo23/codecrafters-shell-go
cd codecrafters-shell-go
./your_program.sh
```

## Como funciona

| Arquivo | Papel |
| --- | --- |
| `app/main.go` | Laço principal: lê a linha, separa o redirecionamento e escolhe o que executar |
| `app/Parse.go` | Aspas, pipes, variáveis, histórico e processos em segundo plano |
| `app/REPL.go` | Comandos internos e execução dos pipes |
| `app/readLine.go` | Autocompletar |

Em um pipe, cada estágio roda em uma goroutine, ligado ao próximo por um `os.Pipe`.
Cada um fecha sua ponta de escrita ao terminar, e é assim que o seguinte percebe o
fim da entrada.

## Limitações

- O redirecionamento é ignorado quando a linha tem pipe: `ls | sort > lista.txt` mostra o resultado na tela.
- Um `>` dentro de aspas é lido como redirecionamento.
- Linhas com pipe não entram no histórico.
- Não há `&&`, `||`, `;`, `*` nem scripts.

## Licença

[MIT](LICENSE)
