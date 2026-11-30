// CAMADA: Controller
// RESPONSABILIDADE: receber as requisições de /canais e devolver status e corpo.
// ROTAS ATENDIDAS: POST, GET, PUT e DELETE de /canais.
// SITUAÇÃO: implementada.

package controller

import (
	"net/http"

	"syncvault/internal/dto"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

type CanalController struct {
	service *service.CanalService
}

func NovoCanalController(service *service.CanalService) *CanalController {
	return &CanalController{service: service}
}

// RegistrarRotas liga cada verbo e caminho de /canais a um método deste controller.
func (c *CanalController) RegistrarRotas(r *gin.Engine, protecao ...gin.HandlerFunc) {
	canais := r.Group("/canais")
	canais.POST("", protegida(protecao, c.Criar)...)
	canais.GET("", c.Listar)
	canais.GET("/:id", c.BuscarPorID)
	canais.PUT("/:id", protegida(protecao, c.Atualizar)...)
	canais.DELETE("/:id", protegida(protecao, c.Remover)...)
}

// Listar atende GET /canais, com paginacao, ordenacao e filtro opcional.
//
// @Summary     Lista os canais
// @Description Lista os canais de venda em paginas, com a taxa e o estoque de segurança de cada um. É daqui que sai o canalId de uma venda. O sort aceita id, nome, taxaPercentual e estoqueSeguranca.
// @Tags        canais
// @Produce     json
// @Param       page    query    int    false "Numero da pagina, comeca em 0" default(0)
// @Param       size    query    int    false "Itens por pagina, de 1 a 100" default(20)
// @Param       sort    query    string false "Campo e direcao, como taxaPercentual,desc"
// @Param       nome    query    string false "Parte do nome, sem diferenciar maiusculas"
// @Success     200 {object} dto.PaginaDTO[dto.CanalResponseDTO]
// @Failure     400 {object} dto.ErroDTO
// @Router      /canais [get]
func (c *CanalController) Listar(ctx *gin.Context) {
	var filtro dto.CanalFiltroDTO
	err := ctx.ShouldBindQuery(&filtro)
	if err != nil {
		ctx.Error(err)
		return
	}

	resposta, err := c.service.Listar(filtro)
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusOK, resposta)
}

// @Summary     Cadastra um canal
// @Description Cadastra um canal de venda com a taxa e o estoque de seguranca. So o lojista.
// @Tags        canais
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       canal body     dto.CanalRequestDTO true "Canal a cadastrar"
// @Success     201   {object} dto.CanalResponseDTO
// @Failure     400   {object} dto.ErroDTO
// @Failure     401   {object} dto.ErroDTO
// @Failure     403   {object} dto.ErroDTO
// @Router      /canais [post]
func (c *CanalController) Criar(ctx *gin.Context) {
	var requisicao dto.CanalRequestDTO
	err := ctx.ShouldBindJSON(&requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}

	resposta, err := c.service.Criar(requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusCreated, resposta)
}

// @Summary     Busca um canal
// @Tags        canais
// @Produce     json
// @Param       id  path     int true "Id do canal"
// @Success     200 {object} dto.CanalResponseDTO
// @Failure     400 {object} dto.ErroDTO
// @Failure     404 {object} dto.ErroDTO
// @Router      /canais/{id} [get]
func (c *CanalController) BuscarPorID(ctx *gin.Context) {
	id, err := lerID(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}

	resposta, err := c.service.BuscarPorID(id)
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusOK, resposta)
}

// @Summary     Altera um canal
// @Description Troca nome, taxa e estoque de seguranca do canal. So o lojista.
// @Tags        canais
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id    path     int                 true "Id do canal"
// @Param       canal body     dto.CanalRequestDTO true "Dados novos do canal"
// @Success     200   {object} dto.CanalResponseDTO
// @Failure     400   {object} dto.ErroDTO
// @Failure     401   {object} dto.ErroDTO
// @Failure     403   {object} dto.ErroDTO
// @Failure     404   {object} dto.ErroDTO
// @Router      /canais/{id} [put]
func (c *CanalController) Atualizar(ctx *gin.Context) {
	id, err := lerID(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	var requisicao dto.CanalRequestDTO
	err = ctx.ShouldBindJSON(&requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}

	resposta, err := c.service.Atualizar(id, requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusOK, resposta)
}

// @Summary     Remove um canal
// @Description Remove um canal sem vendas. Canal com venda registrada devolve 400. So o lojista.
// @Tags        canais
// @Security    BearerAuth
// @Param       id  path int true "Id do canal"
// @Success     204
// @Failure     400 {object} dto.ErroDTO
// @Failure     401 {object} dto.ErroDTO
// @Failure     403 {object} dto.ErroDTO
// @Failure     404 {object} dto.ErroDTO
// @Router      /canais/{id} [delete]
func (c *CanalController) Remover(ctx *gin.Context) {
	id, err := lerID(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}

	err = c.service.Remover(id)
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
