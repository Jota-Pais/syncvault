// Testes do TratarErros para o 401 e o 403. Rodam com "go test ./...", sem banco.

package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"syncvault/internal/dto"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

// responderComErro sobe um roteador só com o TratarErros e uma rota que entrega
// o erro dado, e devolve a resposta de um GET nela.
func responderComErro(erro error) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(TratarErros())
	r.GET("/teste", func(ctx *gin.Context) {
		ctx.Error(erro)
	})

	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, httptest.NewRequest(http.MethodGet, "/teste", nil))
	return resposta
}

func TestNaoAutenticadoViraUnauthorized(t *testing.T) {
	resposta := responderComErro(&service.NaoAutenticadoError{Mensagem: "E-mail ou senha inválidos"})

	if resposta.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, quero 401", resposta.Code)
	}
	if cabecalho := resposta.Header().Get("WWW-Authenticate"); cabecalho != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, quero %q", cabecalho, "Bearer")
	}

	var erro dto.ErroDTO
	if err := json.Unmarshal(resposta.Body.Bytes(), &erro); err != nil {
		t.Fatalf("o corpo não é um ErroDTO: %v", err)
	}
	if erro.Status != http.StatusUnauthorized || erro.Erro != "Unauthorized" {
		t.Errorf("ErroDTO com status %d e erro %q, quero 401 e Unauthorized", erro.Status, erro.Erro)
	}
	if erro.Mensagem != "E-mail ou senha inválidos" {
		t.Errorf("mensagem = %q", erro.Mensagem)
	}
}

func TestSemPermissaoViraForbidden(t *testing.T) {
	resposta := responderComErro(&service.SemPermissaoError{Mensagem: "Só o lojista pode cadastrar produtos"})

	if resposta.Code != http.StatusForbidden {
		t.Errorf("status = %d, quero 403", resposta.Code)
	}
	if cabecalho := resposta.Header().Get("WWW-Authenticate"); cabecalho != "" {
		t.Errorf("o 403 não deve mandar WWW-Authenticate, veio %q", cabecalho)
	}

	var erro dto.ErroDTO
	if err := json.Unmarshal(resposta.Body.Bytes(), &erro); err != nil {
		t.Fatalf("o corpo não é um ErroDTO: %v", err)
	}
	if erro.Status != http.StatusForbidden || erro.Erro != "Forbidden" {
		t.Errorf("ErroDTO com status %d e erro %q, quero 403 e Forbidden", erro.Status, erro.Erro)
	}
}
