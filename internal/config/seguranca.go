// CAMADA: Config
// RESPONSABILIDADE: o segredo que assina o token JWT e a validade do token.
// SITUACAO: implementada.

package config

import (
	"log"
	"os"
	"time"
)

const ValidadeDoToken = 8 * time.Hour

const segredoLocal = "syncvault_segredo_local_so_para_desenvolvimento"

func SegredoDoToken() []byte {
	segredo := os.Getenv("JWT_SECRET")
	if segredo != "" {
		return []byte(segredo)
	}
	log.Println("AVISO: JWT_SECRET nao definido, usando o segredo de desenvolvimento")
	return []byte(segredoLocal)
}
