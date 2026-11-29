// CAMADA: Model
// RESPONSABILIDADE: quem entra no sistema: o lojista ou um vendedor. Bate com a
//                   tabela usuarios da migration 5.
// SITUACAO: implementada.

package model

const (
	PapelLojista  = "LOJISTA"
	PapelVendedor = "VENDEDOR"
)

type Usuario struct {
	ID        int64  `gorm:"column:id"`
	Nome      string `gorm:"column:nome"`
	Email     string `gorm:"column:email"`
	SenhaHash string `gorm:"column:senha_hash"`
	Papel     string `gorm:"column:papel"`
}

func (Usuario) TableName() string {
	return "usuarios"
}
