// CAMADA: Controller
// RESPONSABILIDADE: ler o {id} do caminho das rotas. Um id que não é número
//                   inteiro positivo vira 400.
// SITUAÇÃO: implementada.

package controller

import (
	"fmt"
	"strconv"

	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

// lerID converte o {id} do caminho em número.
func lerID(ctx *gin.Context) (int64, error) {
	texto := ctx.Param("id")
	id, err := strconv.ParseInt(texto, 10, 64)
	if err != nil || id <= 0 {
		return 0, &service.ParametroInvalidoError{Mensagem: fmt.Sprintf("id inválido: %s", texto)}
	}
	return id, nil
}
