// CAMADA: Controller
// RESPONSABILIDADE: receber o login e devolver o token. A conferência do e-mail
//                   e da senha não mora aqui: mora no AuthService.
// ROTAS ATENDIDAS: POST /auth/login.
// SITUAÇÃO: implementada.

package controller

import (
	"net/http"

	"syncvault/internal/dto"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	service *service.AuthService
}

func NovoAuthController(service *service.AuthService) *AuthController {
	return &AuthController{service: service}
}

// RegistrarRotas liga cada verbo e caminho de /auth a um método deste controller.
func (c *AuthController) RegistrarRotas(r *gin.Engine) {
	r.POST("/auth/login", c.Login)
}

// Login atende POST /auth/login.
//
// @Summary     Entra no sistema
// @Description Confere o e-mail e a senha e devolve um token. Nas rotas protegidas, envie o token no cabeçalho Authorization, no formato "Bearer <token>". E-mail que não existe e senha errada dão a mesma resposta: 401.
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       login body     dto.LoginRequestDTO true "E-mail e senha"
// @Success     200   {object} dto.TokenResponseDTO
// @Failure     400   {object} dto.ErroDTO
// @Failure     401   {object} dto.ErroDTO
// @Router      /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var requisicao dto.LoginRequestDTO
	err := ctx.ShouldBindJSON(&requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}

	resposta, err := c.service.Login(requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusOK, resposta)
}
