// CAMADA: Service
// RESPONSABILIDADE: gerar e validar o token JWT (HS256) do login.
// SITUACAO: so a assinatura.

package service

import (
	"time"

	"syncvault/internal/model"
)

type Claims struct {
	Sub   string `json:"sub"`
	Nome  string `json:"nome"`
	Papel string `json:"papel"`
	Iat   int64  `json:"iat"`
	Exp   int64  `json:"exp"`
}

type TokenService struct {
	segredo  []byte
	validade time.Duration
}

func NovoTokenService(segredo []byte, validade time.Duration) *TokenService {
	return &TokenService{segredo: segredo, validade: validade}
}

func (s *TokenService) Gerar(usuario model.Usuario) (string, time.Time, error) {
	panic("falta implementar")
}

func (s *TokenService) Validar(token string) (Claims, error) {
	panic("falta implementar")
}
