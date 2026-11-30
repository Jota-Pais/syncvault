// CAMADA: Repository
// RESPONSABILIDADE: ler e gravar usuarios no banco.
// SITUACAO: implementada.

package repository

import (
	"syncvault/internal/model"

	"gorm.io/gorm"
)

type UsuarioRepository struct {
	db *gorm.DB
}

func NovoUsuarioRepository(db *gorm.DB) *UsuarioRepository {
	return &UsuarioRepository{db: db}
}

// Salvar grava um usuário novo e preenche o ID que o banco gerou. Nenhuma rota
// usa nesta etapa: os usuários de teste nascem na migration 6.
func (r *UsuarioRepository) Salvar(usuario *model.Usuario) error {
	return r.db.Create(usuario).Error
}

// BuscarPorEmail devolve o usuário com esse e-mail, ou nil se ele não existir,
// como o BuscarPorID dos outros repositories. Quem decide o que fazer quando não
// existe é o AuthService.
func (r *UsuarioRepository) BuscarPorEmail(email string) (*model.Usuario, error) {
	var usuario model.Usuario
	resultado := r.db.Where("email = ?", email).Limit(1).Find(&usuario)
	if resultado.Error != nil {
		return nil, resultado.Error
	}
	if resultado.RowsAffected == 0 {
		return nil, nil
	}
	return &usuario, nil
}
