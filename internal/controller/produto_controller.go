// CAMADA: Controller
// RESPONSABILIDADE: receber as requisições de /produtos e devolver status e corpo.
// ROTAS ATENDIDAS: POST, GET, PUT e DELETE de /produtos.
// SITUAÇÃO: implementada.

package controller

import (
	"net/http"

	"syncvault/internal/dto"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

type ProdutoController struct {
	service *service.ProdutoService
}

func NovoProdutoController(service *service.ProdutoService) *ProdutoController {
	return &ProdutoController{service: service}
}

// RegistrarRotas liga cada verbo e caminho de /produtos a um método deste
// controller, como o @RequestMapping e o @GetMapping do Java.
func (c *ProdutoController) RegistrarRotas(r *gin.Engine, protecao ...gin.HandlerFunc) {
	produtos := r.Group("/produtos")
	produtos.POST("", protegida(protecao, c.Criar)...)
	produtos.GET("", c.Listar)
	produtos.GET("/:id", c.BuscarPorID)
	produtos.PUT("/:id", protegida(protecao, c.Atualizar)...)
	produtos.DELETE("/:id", protegida(protecao, c.Remover)...)
}

// Criar atende POST /produtos. O ShouldBindJSON lê o JSON e aplica as
// validações das tags binding do DTO, como o @Valid do Java.
//
// @Summary     Cadastra um produto
// @Description Cadastra um produto com o estoque inicial. O estoque é um só para todos os canais.
// @Tags        produtos
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       produto body     dto.ProdutoRequestDTO true "Produto a cadastrar"
// @Success     201     {object} dto.ProdutoResponseDTO
// @Failure     400     {object} dto.ErroDTO
// @Failure     401     {object} dto.ErroDTO
// @Failure     403     {object} dto.ErroDTO
// @Router      /produtos [post]
func (c *ProdutoController) Criar(ctx *gin.Context) {
	var requisicao dto.ProdutoRequestDTO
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

// Listar atende GET /produtos. Sem produto, devolve 200 com lista vazia.
//
// @Summary     Lista os produtos
// @Description Lista todos os produtos, com o estoque atual. Sem produto, devolve lista vazia.
// @Tags        produtos
// @Produce     json
// @Success     200 {array} dto.ProdutoResponseDTO
// @Router      /produtos [get]
func (c *ProdutoController) Listar(ctx *gin.Context) {
	resposta, err := c.service.Listar()
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusOK, resposta)
}

// BuscarPorID atende GET /produtos/{id}.
//
// @Summary     Busca um produto
// @Tags        produtos
// @Produce     json
// @Param       id  path     int true "Id do produto"
// @Success     200 {object} dto.ProdutoResponseDTO
// @Failure     400 {object} dto.ErroDTO
// @Failure     404 {object} dto.ErroDTO
// @Router      /produtos/{id} [get]
func (c *ProdutoController) BuscarPorID(ctx *gin.Context) {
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

// @Summary     Altera um produto
// @Description Troca nome, custo e estoque do produto. So o lojista.
// @Tags        produtos
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id      path     int                   true "Id do produto"
// @Param       produto body     dto.ProdutoRequestDTO true "Dados novos do produto"
// @Success     200     {object} dto.ProdutoResponseDTO
// @Failure     400     {object} dto.ErroDTO
// @Failure     401     {object} dto.ErroDTO
// @Failure     403     {object} dto.ErroDTO
// @Failure     404     {object} dto.ErroDTO
// @Router      /produtos/{id} [put]
func (c *ProdutoController) Atualizar(ctx *gin.Context) {
	id, err := lerID(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	var requisicao dto.ProdutoRequestDTO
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

// @Summary     Remove um produto
// @Description Remove um produto sem vendas. Produto com venda registrada devolve 400. So o lojista.
// @Tags        produtos
// @Security    BearerAuth
// @Param       id  path int true "Id do produto"
// @Success     204
// @Failure     400 {object} dto.ErroDTO
// @Failure     401 {object} dto.ErroDTO
// @Failure     403 {object} dto.ErroDTO
// @Failure     404 {object} dto.ErroDTO
// @Router      /produtos/{id} [delete]
func (c *ProdutoController) Remover(ctx *gin.Context) {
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
