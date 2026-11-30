// Ferramenta de linha de comando: imprime o hash de uma senha, no formato da
// coluna senha_hash. Foi com ela que saíram os hashes da migration 6.
//
//	go run ./cmd/gerar-hash lojista123
//
// Não faz parte da API: o Dockerfile só compila o main.go da raiz.

package main

import (
	"fmt"
	"os"

	"syncvault/internal/service"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/gerar-hash <senha>")
		os.Exit(1)
	}

	hash, err := service.GerarHash(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "não foi possível gerar o hash:", err)
		os.Exit(1)
	}

	fmt.Println(hash)
}
