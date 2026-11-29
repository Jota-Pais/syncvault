// CAMADA: Repository
// RESPONSABILIDADE: ler e gravar usuarios no banco.
// SITUACAO: so a assinatura.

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

func (r *UsuarioRepository) BuscarPorEmail(email string) (*model.Usuario, error) {
	panic("falta implementar")
}
