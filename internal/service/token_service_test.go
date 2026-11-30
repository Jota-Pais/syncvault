// CAMADA: Service (teste)
// RESPONSABILIDADE: provar que o TokenService aceita so o token que ele mesmo
//                   gerou, inteiro e dentro da validade.
// SITUACAO: implementada.

package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"syncvault/internal/model"
)

var vendedor = model.Usuario{ID: 2, Nome: "Vendedor", Papel: model.PapelVendedor}

func novoTokenDeTeste(t *testing.T, validade time.Duration) (*TokenService, string) {
	t.Helper()
	return novoTokenComSegredo(t, "segredo_de_teste", validade)
}

func novoTokenComSegredo(t *testing.T, segredo string, validade time.Duration) (*TokenService, string) {
	t.Helper()
	tokens := NovoTokenService([]byte(segredo), validade)
	token, _, err := tokens.Gerar(vendedor)
	if err != nil {
		t.Fatalf("nao gerou o token: %v", err)
	}
	return tokens, token
}

func esperarNaoAutenticado(t *testing.T, err error) {
	t.Helper()
	var naoAutenticado *NaoAutenticadoError
	if !errors.As(err, &naoAutenticado) {
		t.Fatalf("esperava NaoAutenticadoError, veio %v", err)
	}
}

func TestTokenValidoDevolveOUsuario(t *testing.T) {
	tokens, token := novoTokenDeTeste(t, time.Hour)

	claims, err := tokens.Validar(token)
	if err != nil {
		t.Fatalf("token valido foi recusado: %v", err)
	}
	if claims.Sub != "2" || claims.Papel != model.PapelVendedor {
		t.Fatalf("claims erradas: %+v", claims)
	}
}

func TestTokenComPayloadAlteradoFalha(t *testing.T) {
	tokens, token := novoTokenDeTeste(t, time.Hour)
	partes := strings.Split(token, ".")

	original, _ := base64url.DecodeString(partes[1])
	promovido := strings.Replace(string(original), model.PapelVendedor, model.PapelLojista, 1)
	adulterado := partes[0] + "." + base64url.EncodeToString([]byte(promovido)) + "." + partes[2]

	_, err := tokens.Validar(adulterado)
	esperarNaoAutenticado(t, err)
}

func TestTokenDeOutroSegredoFalha(t *testing.T) {
	tokens, _ := novoTokenDeTeste(t, time.Hour)
	_, deFora := novoTokenComSegredo(t, "segredo_de_outra_api", time.Hour)

	_, err := tokens.Validar(deFora)
	esperarNaoAutenticado(t, err)
}

func TestTokenComAlgNoneFalha(t *testing.T) {
	tokens, token := novoTokenDeTeste(t, time.Hour)
	payload := strings.Split(token, ".")[1]
	header := base64url.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))

	_, err := tokens.Validar(header + "." + payload + ".")
	esperarNaoAutenticado(t, err)
}

func TestTokenComOutroAlgMesmoAssinadoFalha(t *testing.T) {
	tokens, token := novoTokenDeTeste(t, time.Hour)
	payload := strings.Split(token, ".")[1]
	header := base64url.EncodeToString([]byte(`{"alg":"HS512","typ":"JWT"}`))

	mac := hmac.New(sha256.New, []byte("segredo_de_teste"))
	mac.Write([]byte(header + "." + payload))
	_, err := tokens.Validar(header + "." + payload + "." + base64url.EncodeToString(mac.Sum(nil)))
	esperarNaoAutenticado(t, err)
}

func TestTokenExpiradoFalha(t *testing.T) {
	tokens, token := novoTokenDeTeste(t, 0)

	_, err := tokens.Validar(token)
	esperarNaoAutenticado(t, err)
	if !strings.Contains(err.Error(), "expirado") {
		t.Fatalf("a mensagem deveria dizer que expirou: %v", err)
	}
}

func TestTextoQueNaoEToken(t *testing.T) {
	tokens, _ := novoTokenDeTeste(t, time.Hour)

	for _, texto := range []string{"", "abc", "a.b", "a.b.c.d", "%%%.%%%.%%%"} {
		_, err := tokens.Validar(texto)
		esperarNaoAutenticado(t, err)
	}
}
