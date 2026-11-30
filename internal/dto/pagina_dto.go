// CAMADA: DTO
// RESPONSABILIDADE: a paginacao e a ordenacao das listagens, no formato do
//                   Pageable e do Page do Spring.
// SITUACAO: implementada.

package dto

// PaginacaoDTO vem da query das listagens: ?page=0&size=20&sort=nome,desc.
type PaginacaoDTO struct {
	Page int    `form:"page,default=0" json:"page" binding:"gte=0"`
	Size int    `form:"size,default=20" json:"size" binding:"gte=1,lte=100"`
	Sort string `form:"sort" json:"sort"`
}

// PaginaDTO e uma pagina da listagem, com o total para quem quiser montar a navegacao.
type PaginaDTO[T any] struct {
	Content       []T   `json:"content"`
	TotalElements int64 `json:"totalElements" example:"42"`
	TotalPages    int   `json:"totalPages" example:"3"`
	Number        int   `json:"number" example:"0"`
	Size          int   `json:"size" example:"20"`
}
