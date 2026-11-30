// CAMADA: Repository
// RESPONSABILIDADE: buscar uma pagina de qualquer listagem, com o total de linhas.
// SITUACAO: implementada.

package repository

import "gorm.io/gorm"

// Pagina e a pagina pedida. Ordem ja chega pronta para o ORDER BY, montada pelo
// Service so com colunas de uma lista fixa.
type Pagina struct {
	Numero  int
	Tamanho int
	Ordem   string
}

func paginar[T any](consulta *gorm.DB, pagina Pagina) ([]T, int64, error) {
	consulta = consulta.Session(&gorm.Session{})

	var total int64
	err := consulta.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	itens := []T{}
	err = consulta.Order(pagina.Ordem).Offset(pagina.Numero * pagina.Tamanho).Limit(pagina.Tamanho).Find(&itens).Error
	return itens, total, err
}
