// CAMADA: Mapper
// RESPONSABILIDADE: converter CanalRequestDTO em Canal, e Canal em
//                   CanalResponseDTO. Nao consulta o banco e nao tem regra.
// SITUACAO: implementada.

package mapper

import (
	"syncvault/internal/dto"
	"syncvault/internal/model"
)

// CanalMapper não guarda estado: só converte.
type CanalMapper struct{}

func NovoCanalMapper() *CanalMapper {
	return &CanalMapper{}
}

func (m *CanalMapper) ParaEntidade(requisicao dto.CanalRequestDTO) model.Canal {
	return model.Canal{
		Nome:             requisicao.Nome,
		TaxaPercentual:   *requisicao.TaxaPercentual,
		EstoqueSeguranca: *requisicao.EstoqueSeguranca,
	}
}

// ParaResposta converte o canal no JSON que a API devolve.
func (m *CanalMapper) ParaResposta(canal model.Canal) dto.CanalResponseDTO {
	return dto.CanalResponseDTO{
		ID:               canal.ID,
		Nome:             canal.Nome,
		TaxaPercentual:   canal.TaxaPercentual,
		EstoqueSeguranca: canal.EstoqueSeguranca,
	}
}

// ParaRespostaLista converte uma lista de canais; sem canal, o JSON sai [].
func (m *CanalMapper) ParaRespostaLista(canais []model.Canal) []dto.CanalResponseDTO {
	respostas := make([]dto.CanalResponseDTO, 0, len(canais))
	for _, canal := range canais {
		respostas = append(respostas, m.ParaResposta(canal))
	}
	return respostas
}
