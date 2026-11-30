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

// Listar atende GET /produtos, com paginacao, ordenacao e filtros opcionais.
//
// @Summary     Lista os produtos
// @Description Lista os produtos em paginas, com o estoque atual. Os filtros sao opcionais. O sort aceita id, nome, custoCentavos e estoque.
// @Tags        produtos
// @Produce     json
// @Param       page    query    int    false "Numero da pagina, comeca em 0" default(0)
// @Param       size    query    int    false "Itens por pagina, de 1 a 100" default(20)
// @Param       sort    query    string false "Campo e direcao, como nome,asc ou estoque,desc"
// @Param       nome       query string false "Parte do nome, sem diferenciar maiusculas"
// @Param       estoqueMax query int    false "So produtos com estoque ate este valor"
// @Success     200 {object} dto.PaginaDTO[dto.ProdutoResponseDTO]
// @Failure     400 {object} dto.ErroDTO
// @Router      /produtos [get]
func (c *ProdutoController) Listar(ctx *gin.Context) {
	var filtro dto.ProdutoFiltroDTO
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
