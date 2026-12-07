package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// helloUsage é a mensagem de uso do comando "hello".
const helloUsage = "uso: abt-ci-sandbox hello [--name <nome>]"

// hello executa o comando "hello" com os argumentos que seguem o nome do
// comando e devolve o código de saída.
func hello(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hello", flag.ContinueOnError)
	// O texto de erro do pacote flag é em inglês; a mensagem de uso em
	// português é escrita abaixo (RULES 6).
	fs.SetOutput(io.Discard)
	name := fs.String("name", "mundo", "nome a saudar")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, helloUsage)
		return 2
	}
	n := strings.TrimSpace(*name)
	if n == "" {
		fmt.Fprintln(stderr, "erro: --name não pode ser vazio")
		return 2
	}
	fmt.Fprintf(stdout, "Olá, %s!\n", n)
	return 0
}
