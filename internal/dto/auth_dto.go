// CAMADA: DTO
// RESPONSABILIDADE: o JSON que entra e o que sai na rota de login.
// SITUACAO: so o formato.

package dto

import "time"

type LoginRequestDTO struct {
	Email string `json:"email" binding:"required,email" example:"vendedor@syncvault.local"`
	Senha string `json:"senha" binding:"required" example:"vendedor123"`
}

type UsuarioResponseDTO struct {
	ID    int64  `json:"id" example:"2"`
	Nome  string `json:"nome" example:"Vendedor"`
	Email string `json:"email" example:"vendedor@syncvault.local"`
	Papel string `json:"papel" example:"VENDEDOR"`
}

type TokenResponseDTO struct {
	Token    string             `json:"token"`
	Tipo     string             `json:"tipo" example:"Bearer"`
	ExpiraEm time.Time          `json:"expiraEm"`
	Usuario  UsuarioResponseDTO `json:"usuario"`
}
