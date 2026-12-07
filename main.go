// Command abt-ci-sandbox é um CLI mínimo usado como alvo do ensaio do modo autônomo do abt (M20).
package main

import (
	"fmt"
	"io"
	"os"
)

// version é a versão exibida pelo comando "version".
const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executa o CLI com os argumentos dados e devolve o código de saída.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "uso: abt-ci-sandbox <comando>")
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, version)
		return 0
	case "hello":
		return hello(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "comando desconhecido: %s\n", args[0])
		return 2
	}
}
