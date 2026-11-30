// CAMADA: Service
// RESPONSABILIDADE: cadastrar, listar, buscar, alterar e remover produtos.
// REGRAS: nenhuma. O estoque só muda pela venda, no VendaService.
// ROTAS ATENDIDAS: POST, GET, PUT e DELETE de /produtos.
// SITUAÇÃO: implementada.

package service

import (
	"fmt"

	"syncvault/internal/dto"
	"syncvault/internal/mapper"
	"syncvault/internal/repository"
)

type ProdutoService struct {
	// Acesso à tabela produtos.
	repository *repository.ProdutoRepository
	// Converte entre DTO e entidade.
	mapper *mapper.ProdutoMapper
}

func NovoProdutoService(repository *repository.ProdutoRepository, mapper *mapper.ProdutoMapper) *ProdutoService {
	return &ProdutoService{repository: repository, mapper: mapper}
}

// Criar cadastra um produto com o estoque inicial e devolve o produto com o id gerado.
func (s *ProdutoService) Criar(requisicao dto.ProdutoRequestDTO) (dto.ProdutoResponseDTO, error) {
	produto := s.mapper.ParaEntidade(requisicao)
	err := s.repository.Salvar(&produto)
	if err != nil {
		return dto.ProdutoResponseDTO{}, err
	}
	return s.mapper.ParaResposta(produto), nil
}

var colunasDeProduto = map[string]string{
	"id":            "id",
	"nome":          "nome",
	"custoCentavos": "custo_centavos",
	"estoque":       "estoque",
}

// Listar devolve uma pagina dos produtos, com o estoque atual.
func (s *ProdutoService) Listar(filtro dto.ProdutoFiltroDTO) (dto.PaginaDTO[dto.ProdutoResponseDTO], error) {
	pagina, err := montarPagina(filtro.PaginacaoDTO, colunasDeProduto)
	if err != nil {
		return dto.PaginaDTO[dto.ProdutoResponseDTO]{}, err
	}
	produtos, total, err := s.repository.Listar(repository.FiltroProduto{Nome: filtro.Nome, EstoqueMax: filtro.EstoqueMax}, pagina)
	if err != nil {
		return dto.PaginaDTO[dto.ProdutoResponseDTO]{}, err
	}
	return paginaDeResposta(s.mapper.ParaRespostaLista(produtos), total, pagina), nil
}

// BuscarPorID devolve um produto, ou o erro ProdutoNaoEncontrado (404) se o id não existe.
func (s *ProdutoService) BuscarPorID(id int64) (dto.ProdutoResponseDTO, error) {
	produto, err := s.repository.BuscarPorID(id)
	if err != nil {
		return dto.ProdutoResponseDTO{}, err
	}
	if produto == nil {
		return dto.ProdutoResponseDTO{}, ProdutoNaoEncontrado(id)
	}
	return s.mapper.ParaResposta(*produto), nil
}

func (s *ProdutoService) Atualizar(id int64, requisicao dto.ProdutoRequestDTO) (dto.ProdutoResponseDTO, error) {
	existente, err := s.repository.BuscarPorID(id)
	if err != nil {
		return dto.ProdutoResponseDTO{}, err
	}
	if existente == nil {
		return dto.ProdutoResponseDTO{}, ProdutoNaoEncontrado(id)
	}

	produto := s.mapper.ParaEntidade(requisicao)
	produto.ID = id
	err = s.repository.Atualizar(&produto)
	if err != nil {
		return dto.ProdutoResponseDTO{}, err
	}
	return s.mapper.ParaResposta(produto), nil
}

// Remover apaga o produto. Produto com venda registrada nao sai, para o
// historico de vendas continuar inteiro.
func (s *ProdutoService) Remover(id int64) error {
	existente, err := s.repository.BuscarPorID(id)
	if err != nil {
		return err
	}
	if existente == nil {
		return ProdutoNaoEncontrado(id)
	}

	temVendas, err := s.repository.TemVendas(id)
	if err != nil {
		return err
	}
	if temVendas {
		return &RegraDeNegocioError{Mensagem: fmt.Sprintf("O produto %d tem vendas registradas e nao pode ser removido", id)}
	}
	return s.repository.Remover(id)
}
