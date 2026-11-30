// CAMADA: Config
// RESPONSABILIDADE: ler o arquivo .env da raiz quando a API roda com go run.
//                   No Docker quem passa as variaveis e o docker-compose.yml.
// SITUACAO: implementada.

package config

import (
	"bufio"
	"os"
	"strings"
)

// CarregarEnv le as linhas CHAVE=valor do arquivo. Variavel que ja existe no
// ambiente vale mais que o arquivo. Sem o arquivo, nao faz nada.
func CarregarEnv(caminho string) {
	arquivo, err := os.Open(caminho)
	if err != nil {
		return
	}
	defer arquivo.Close()

	linhas := bufio.NewScanner(arquivo)
	for linhas.Scan() {
		linha := strings.TrimSpace(linhas.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		chave, valor, ok := strings.Cut(linha, "=")
		if !ok {
			continue
		}
		chave = strings.TrimSpace(chave)
		_, existe := os.LookupEnv(chave)
		if !existe {
			os.Setenv(chave, strings.TrimSpace(valor))
		}
	}
}
