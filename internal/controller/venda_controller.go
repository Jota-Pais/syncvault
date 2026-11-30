// CAMADA: Controller
// RESPONSABILIDADE: receber as requisições de /vendas e devolver status e corpo.
//                   As regras R1, R2 e R3 não moram aqui: moram no VendaService.
// ROTAS ATENDIDAS: POST, GET, PUT e DELETE de /vendas.
// SITUAÇÃO: implementada.

package controller

import (
	"net/http"

	"syncvault/internal/dto"
	"syncvault/internal/middleware"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

type VendaController struct {
	service *service.VendaService
}

func NovoVendaController(service *service.VendaService) *VendaController {
	return &VendaController{service: service}
}

// RegistrarRotas liga cada verbo e caminho de /vendas a um método deste controller.
func (c *VendaController) RegistrarRotas(r *gin.Engine, quemVende, quemAltera []gin.HandlerFunc) {
	vendas := r.Group("/vendas")
	vendas.POST("", protegida(quemVende, c.Registrar)...)
	vendas.GET("", c.Listar)
	vendas.GET("/:id", c.BuscarPorID)
	vendas.PUT("/:id", protegida(quemAltera, c.Atualizar)...)
	vendas.DELETE("/:id", protegida(quemAltera, c.Remover)...)
}

// Registrar atende POST /vendas.
//
// @Summary     Registra uma venda
// @Description Registra uma venda de qualquer canal e desconta do estoque único. As regras são conferidas nesta ordem: R2 (o preço, descontada a taxa do canal, não fica abaixo do custo), R1 (a quantidade não passa do estoque) e R3 (a venda não deixa o estoque abaixo do estoque de segurança do canal). Regra violada devolve 400, com a regra na mensagem.
// @Tags        vendas
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       venda body     dto.VendaRequestDTO true "Venda a registrar"
// @Success     201   {object} dto.VendaResponseDTO
// @Failure     400   {object} dto.ErroDTO
// @Failure     401   {object} dto.ErroDTO
// @Failure     403   {object} dto.ErroDTO
// @Failure     404   {object} dto.ErroDTO
// @Router      /vendas [post]
func (c *VendaController) Registrar(ctx *gin.Context) {
	var requisicao dto.VendaRequestDTO
	err := ctx.ShouldBindJSON(&requisicao)
	if err != nil {
		ctx.Error(err)
		return
	}

	resposta, err := c.service.Registrar(requisicao, ctx.GetInt64(middleware.ChaveUsuarioID))
	if err != nil {
		ctx.Error(err)
		return
	}
	ctx.JSON(http.StatusCreated, resposta)
}

// @Summary     Lista as vendas
// @Description Lista as vendas de todos os canais em paginas. Os filtros sao opcionais e se somam. O sort aceita id, quantidade, precoUnitarioCentavos e vendidaEm.
// @Tags        vendas
// @Produce     json
// @Param       page       query int    false "Numero da pagina, comeca em 0" default(0)
// @Param       size       query int    false "Itens por pagina, de 1 a 100" default(20)
// @Param       sort       query string false "Campo e direcao, como vendidaEm,desc"
// @Param       produtoId  query int    false "So vendas deste produto"
// @Param       canalId    query int    false "So vendas deste canal"
// @Param       vendedorId query int    false "So vendas registradas por este usuario"
// @Param       de         query string false "Desde esta data, no formato ano, mes e dia"
// @Param       ate        query string false "Ate esta data, inclusive, no mesmo formato"
// @Success     200 {object} dto.PaginaDTO[dto.VendaResponseDTO]
// @Failure     400 {object} dto.ErroDTO
// @Router      /vendas [get]
func (c *VendaController) Listar(ctx *gin.Context) {
	var filtro dto.VendaFiltroDTO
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

// @Summary     Busca uma venda
// @Tags        vendas
// @Produce     json
// @Param       id  path     int true "Id da venda"
// @Success     200 {object} dto.VendaResponseDTO
// @Failure     400 {object} dto.ErroDTO
// @Failure     404 {object} dto.ErroDTO
// @Router      /vendas/{id} [get]
func (c *VendaController) BuscarPorID(ctx *gin.Context) {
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

// @Summary     Altera uma venda
// @Description Troca os dados da venda e acerta o estoque. As regras R2, R1 e R3 valem de novo. So o lojista.
// @Tags        vendas
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id    path     int                 true "Id da venda"
// @Param       venda body     dto.VendaRequestDTO true "Dados novos da venda"
// @Success     200   {object} dto.VendaResponseDTO
// @Failure     400   {object} dto.ErroDTO
// @Failure     401   {object} dto.ErroDTO
// @Failure     403   {object} dto.ErroDTO
// @Failure     404   {object} dto.ErroDTO
// @Router      /vendas/{id} [put]
func (c *VendaController) Atualizar(ctx *gin.Context) {
	id, err := lerID(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	var requisicao dto.VendaRequestDTO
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

// @Summary     Desfaz uma venda
// @Description Apaga a venda e devolve a quantidade ao estoque do produto. So o lojista.
// @Tags        vendas
// @Security    BearerAuth
// @Param       id  path int true "Id da venda"
// @Success     204
// @Failure     400 {object} dto.ErroDTO
// @Failure     401 {object} dto.ErroDTO
// @Failure     403 {object} dto.ErroDTO
// @Failure     404 {object} dto.ErroDTO
// @Router      /vendas/{id} [delete]
func (c *VendaController) Remover(ctx *gin.Context) {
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
