// CAMADA: Service
// RESPONSABILIDADE: o login: confere email e senha e emite o token.
// SITUACAO: so a assinatura.

package service

import (
	"syncvault/internal/dto"
	"syncvault/internal/repository"
)

type AuthService struct {
	usuarios *repository.UsuarioRepository
	tokens   *TokenService
}

func NovoAuthService(usuarios *repository.UsuarioRepository, tokens *TokenService) *AuthService {
	return &AuthService{usuarios: usuarios, tokens: tokens}
}

func (s *AuthService) Login(requisicao dto.LoginRequestDTO) (dto.TokenResponseDTO, error) {
	panic("falta implementar")
}
