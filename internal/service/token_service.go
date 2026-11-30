// CAMADA: Service
// RESPONSABILIDADE: gerar e validar o token JWT (HS256) do login.
// SITUACAO: implementada.

package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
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

type cabecalho struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

var base64url = base64.RawURLEncoding

type TokenService struct {
	segredo  []byte
	validade time.Duration
}

func NovoTokenService(segredo []byte, validade time.Duration) *TokenService {
	return &TokenService{segredo: segredo, validade: validade}
}

func (s *TokenService) Gerar(usuario model.Usuario) (string, time.Time, error) {
	agora := time.Now()
	expiraEm := agora.Add(s.validade).Truncate(time.Second)

	header, err := json.Marshal(cabecalho{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", time.Time{}, err
	}
	payload, err := json.Marshal(Claims{
		Sub:   strconv.FormatInt(usuario.ID, 10),
		Nome:  usuario.Nome,
		Papel: usuario.Papel,
		Iat:   agora.Unix(),
		Exp:   expiraEm.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	conteudo := base64url.EncodeToString(header) + "." + base64url.EncodeToString(payload)
	return conteudo + "." + s.assinar(conteudo), expiraEm, nil
}

func (s *TokenService) Validar(token string) (Claims, error) {
	invalido := &NaoAutenticadoError{Mensagem: "Token invalido"}

	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		return Claims{}, invalido
	}

	assinatura, err := base64url.DecodeString(partes[2])
	if err != nil {
		return Claims{}, invalido
	}
	if !hmac.Equal(assinatura, s.hmac(partes[0]+"."+partes[1])) {
		return Claims{}, invalido
	}

	var header cabecalho
	if !decodificar(partes[0], &header) || header.Alg != "HS256" {
		return Claims{}, invalido
	}

	var claims Claims
	if !decodificar(partes[1], &claims) || claims.Sub == "" {
		return Claims{}, invalido
	}
	if time.Now().Unix() >= claims.Exp {
		return Claims{}, &NaoAutenticadoError{Mensagem: "Token expirado, faca o login de novo"}
	}
	return claims, nil
}

func (s *TokenService) hmac(conteudo string) []byte {
	mac := hmac.New(sha256.New, s.segredo)
	mac.Write([]byte(conteudo))
	return mac.Sum(nil)
}

func (s *TokenService) assinar(conteudo string) string {
	return base64url.EncodeToString(s.hmac(conteudo))
}

func decodificar(parte string, destino any) bool {
	bytes, err := base64url.DecodeString(parte)
	if err != nil {
		return false
	}
	return json.Unmarshal(bytes, destino) == nil
}
