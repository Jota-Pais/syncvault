// CAMADA: Service
// RESPONSABILIDADE: o login: confere email e senha e emite o token.
// SITUACAO: implementada.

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

// Login confere o e-mail e a senha e devolve o token. E-mail que não existe e
// senha errada dão a mesma mensagem, para quem tenta entrar não descobrir quais
// e-mails têm conta.
func (s *AuthService) Login(requisicao dto.LoginRequestDTO) (dto.TokenResponseDTO, error) {
	usuario, err := s.usuarios.BuscarPorEmail(requisicao.Email)
	if err != nil {
		return dto.TokenResponseDTO{}, err
	}
	if usuario == nil || !ConferirSenha(requisicao.Senha, usuario.SenhaHash) {
		return dto.TokenResponseDTO{}, &NaoAutenticadoError{Mensagem: "E-mail ou senha inválidos"}
	}

	token, expiraEm, err := s.tokens.Gerar(*usuario)
	if err != nil {
		return dto.TokenResponseDTO{}, err
	}

	// A resposta nunca leva a senha nem o hash: só quem é o usuário.
	return dto.TokenResponseDTO{
		Token:    token,
		Tipo:     "Bearer",
		ExpiraEm: expiraEm,
		Usuario: dto.UsuarioResponseDTO{
			ID:    usuario.ID,
			Nome:  usuario.Nome,
			Email: usuario.Email,
			Papel: usuario.Papel,
		},
	}, nil
}
