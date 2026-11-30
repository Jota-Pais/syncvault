// CAMADA: Middleware
// RESPONSABILIDADE: barrar as rotas de escrita antes do Controller. Autenticar
//                   exige um token valido e ExigirPapel confere o papel do usuario.
// SITUACAO: implementada.

package middleware

import (
	"slices"
	"strconv"
	"strings"

	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	ChaveUsuarioID = "usuarioID"
	ChavePapel     = "papel"
)

func Autenticar(tokens *service.TokenService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, ok := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			barrar(ctx, &service.NaoAutenticadoError{Mensagem: "Token ausente, envie o header Authorization: Bearer <token>"})
			return
		}

		claims, err := tokens.Validar(strings.TrimSpace(token))
		if err != nil {
			barrar(ctx, err)
			return
		}
		usuarioID, err := strconv.ParseInt(claims.Sub, 10, 64)
		if err != nil {
			barrar(ctx, &service.NaoAutenticadoError{Mensagem: "Token invalido"})
			return
		}

		ctx.Set(ChaveUsuarioID, usuarioID)
		ctx.Set(ChavePapel, claims.Papel)
		ctx.Next()
	}
}

func ExigirPapel(papeis ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !slices.Contains(papeis, ctx.GetString(ChavePapel)) {
			barrar(ctx, &service.SemPermissaoError{Mensagem: "Seu perfil nao pode fazer esta operacao"})
			return
		}
		ctx.Next()
	}
}

func barrar(ctx *gin.Context, err error) {
	ctx.Error(err)
	ctx.Abort()
}
