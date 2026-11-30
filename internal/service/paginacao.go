// CAMADA: Service
// RESPONSABILIDADE: transformar o page, size e sort da query na pagina que o
//                   Repository busca. So aceita ordenar pelos campos da lista.
// SITUACAO: implementada.

package service

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"syncvault/internal/dto"
	"syncvault/internal/repository"
)

// montarPagina le o sort no formato do Spring (campo ou campo,asc ou campo,desc).
// colunas liga o nome do campo no JSON a coluna da tabela.
func montarPagina(paginacao dto.PaginacaoDTO, colunas map[string]string) (repository.Pagina, error) {
	campo, direcao, _ := strings.Cut(paginacao.Sort, ",")
	if campo == "" {
		campo = "id"
	}
	coluna, ok := colunas[campo]
	if !ok {
		permitidos := strings.Join(slices.Sorted(maps.Keys(colunas)), ", ")
		return repository.Pagina{}, &ParametroInvalidoError{Mensagem: fmt.Sprintf("sort invalido: %s. Use um destes campos: %s", campo, permitidos)}
	}

	direcao = strings.ToLower(direcao)
	if direcao == "" {
		direcao = "asc"
	}
	if direcao != "asc" && direcao != "desc" {
		return repository.Pagina{}, &ParametroInvalidoError{Mensagem: fmt.Sprintf("sort invalido: %s. A direcao e asc ou desc", paginacao.Sort)}
	}

	ordem := coluna + " " + direcao
	if coluna != "id" {
		ordem += ", id"
	}
	return repository.Pagina{Numero: paginacao.Page, Tamanho: paginacao.Size, Ordem: ordem}, nil
}

func paginaDeResposta[T any](conteudo []T, total int64, pagina repository.Pagina) dto.PaginaDTO[T] {
	totalDePaginas := int((total + int64(pagina.Tamanho) - 1) / int64(pagina.Tamanho))
	return dto.PaginaDTO[T]{
		Content:       conteudo,
		TotalElements: total,
		TotalPages:    totalDePaginas,
		Number:        pagina.Numero,
		Size:          pagina.Tamanho,
	}
}
