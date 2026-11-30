// CAMADA: Service
// RESPONSABILIDADE: cadastrar, listar, buscar, alterar e remover canais de venda.
// REGRAS: nenhuma. Taxa e estoque de segurança são lidos pelo VendaService.
// ROTAS ATENDIDAS: POST, GET, PUT e DELETE de /canais.
// SITUAÇÃO: implementada.

package service

import (
	"fmt"

	"syncvault/internal/dto"
	"syncvault/internal/mapper"
	"syncvault/internal/repository"
)

type CanalService struct {
	// Acesso à tabela canais.
	repository *repository.CanalRepository
	// Converte a entidade em DTO.
	mapper *mapper.CanalMapper
}

func NovoCanalService(repository *repository.CanalRepository, mapper *mapper.CanalMapper) *CanalService {
	return &CanalService{repository: repository, mapper: mapper}
}

var colunasDeCanal = map[string]string{
	"id":               "id",
	"nome":             "nome",
	"taxaPercentual":   "taxa_percentual",
	"estoqueSeguranca": "estoque_seguranca",
}

// Listar devolve uma pagina dos canais, com a taxa e o estoque de segurança de cada um.
func (s *CanalService) Listar(filtro dto.CanalFiltroDTO) (dto.PaginaDTO[dto.CanalResponseDTO], error) {
	pagina, err := montarPagina(filtro.PaginacaoDTO, colunasDeCanal)
	if err != nil {
		return dto.PaginaDTO[dto.CanalResponseDTO]{}, err
	}
	canais, total, err := s.repository.Listar(filtro.Nome, pagina)
	if err != nil {
		return dto.PaginaDTO[dto.CanalResponseDTO]{}, err
	}
	return paginaDeResposta(s.mapper.ParaRespostaLista(canais), total, pagina), nil
}

func (s *CanalService) Criar(requisicao dto.CanalRequestDTO) (dto.CanalResponseDTO, error) {
	canal := s.mapper.ParaEntidade(requisicao)
	err := s.repository.Salvar(&canal)
	if err != nil {
		return dto.CanalResponseDTO{}, err
	}
	return s.mapper.ParaResposta(canal), nil
}

func (s *CanalService) BuscarPorID(id int64) (dto.CanalResponseDTO, error) {
	canal, err := s.repository.BuscarPorID(id)
	if err != nil {
		return dto.CanalResponseDTO{}, err
	}
	if canal == nil {
		return dto.CanalResponseDTO{}, CanalNaoEncontrado(id)
	}
	return s.mapper.ParaResposta(*canal), nil
}

func (s *CanalService) Atualizar(id int64, requisicao dto.CanalRequestDTO) (dto.CanalResponseDTO, error) {
	existente, err := s.repository.BuscarPorID(id)
	if err != nil {
		return dto.CanalResponseDTO{}, err
	}
	if existente == nil {
		return dto.CanalResponseDTO{}, CanalNaoEncontrado(id)
	}

	canal := s.mapper.ParaEntidade(requisicao)
	canal.ID = id
	err = s.repository.Atualizar(&canal)
	if err != nil {
		return dto.CanalResponseDTO{}, err
	}
	return s.mapper.ParaResposta(canal), nil
}

// Remover apaga o canal. Canal com venda registrada nao sai.
func (s *CanalService) Remover(id int64) error {
	existente, err := s.repository.BuscarPorID(id)
	if err != nil {
		return err
	}
	if existente == nil {
		return CanalNaoEncontrado(id)
	}

	temVendas, err := s.repository.TemVendas(id)
	if err != nil {
		return err
	}
	if temVendas {
		return &RegraDeNegocioError{Mensagem: fmt.Sprintf("O canal %d tem vendas registradas e nao pode ser removido", id)}
	}
	return s.repository.Remover(id)
}
