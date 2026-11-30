// CAMADA: Controller
// RESPONSABILIDADE: montar a lista de handlers de uma rota protegida.
// SITUACAO: implementada.

package controller

import (
	"slices"

	"github.com/gin-gonic/gin"
)

func protegida(protecao []gin.HandlerFunc, rota gin.HandlerFunc) []gin.HandlerFunc {
	return append(slices.Clip(protecao), rota)
}
