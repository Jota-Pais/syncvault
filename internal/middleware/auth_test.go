// CAMADA: Middleware (teste)
// RESPONSABILIDADE: provar que rota protegida sem token responde 401, papel
//                   errado responde 403 e o token certo chega ao Controller.
// SITUACAO: implementada.

package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"syncvault/internal/controller"
	"syncvault/internal/dto"
	"syncvault/internal/middleware"
	"syncvault/internal/model"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

var tokens = service.NovoTokenService([]byte("segredo_de_teste"), time.Hour)

func novaAPI() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(controller.TratarErros())
	r.POST("/protegida", middleware.Autenticar(tokens), middleware.ExigirPapel(model.PapelLojista),
		func(ctx *gin.Context) {
			ctx.JSON(http.StatusCreated, gin.H{"usuarioID": ctx.GetInt64(middleware.ChaveUsuarioID)})
		})
	return r
}

func chamar(t *testing.T, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	requisicao := httptest.NewRequest(http.MethodPost, "/protegida", nil)
	if authorization != "" {
		requisicao.Header.Set("Authorization", authorization)
	}
	resposta := httptest.NewRecorder()
	novaAPI().ServeHTTP(resposta, requisicao)
	return resposta
}

func tokenDe(t *testing.T, usuario model.Usuario) string {
	t.Helper()
	token, _, err := tokens.Gerar(usuario)
	if err != nil {
		t.Fatalf("nao gerou o token: %v", err)
	}
	return token
}

func conferirErro(t *testing.T, resposta *httptest.ResponseRecorder, status int) {
	t.Helper()
	if resposta.Code != status {
		t.Fatalf("esperava %d, veio %d: %s", status, resposta.Code, resposta.Body.String())
	}
	var erro dto.ErroDTO
	err := json.Unmarshal(resposta.Body.Bytes(), &erro)
	if err != nil || erro.Status != status || erro.Mensagem == "" {
		t.Fatalf("o corpo nao esta no formato ErroDTO: %s", resposta.Body.String())
	}
}

func TestSemTokenResponde401(t *testing.T) {
	conferirErro(t, chamar(t, ""), http.StatusUnauthorized)
}

func TestSemPrefixoBearerResponde401(t *testing.T) {
	token := tokenDe(t, model.Usuario{ID: 1, Papel: model.PapelLojista})
	conferirErro(t, chamar(t, token), http.StatusUnauthorized)
}

func TestTokenInvalidoResponde401(t *testing.T) {
	conferirErro(t, chamar(t, "Bearer nao.e.token"), http.StatusUnauthorized)
}

func TestVendedorEmRotaDoLojistaResponde403(t *testing.T) {
	token := tokenDe(t, model.Usuario{ID: 2, Papel: model.PapelVendedor})
	conferirErro(t, chamar(t, "Bearer "+token), http.StatusForbidden)
}

func TestLojistaPassaComOIdDoToken(t *testing.T) {
	token := tokenDe(t, model.Usuario{ID: 1, Papel: model.PapelLojista})
	resposta := chamar(t, "Bearer "+token)

	if resposta.Code != http.StatusCreated {
		t.Fatalf("esperava 201, veio %d: %s", resposta.Code, resposta.Body.String())
	}
	var corpo struct {
		UsuarioID int64 `json:"usuarioID"`
	}
	json.Unmarshal(resposta.Body.Bytes(), &corpo)
	if corpo.UsuarioID != 1 {
		t.Fatalf("o Controller deveria receber o id 1 do token, recebeu %d", corpo.UsuarioID)
	}
}
