// Testes do hash de senha. Rodam com "go test ./...", sem banco.

package service

import (
	"strings"
	"testing"
)

func TestHashNaoGuardaASenha(t *testing.T) {
	hash, err := GerarHash("lojista123")
	if err != nil {
		t.Fatalf("GerarHash falhou: %v", err)
	}

	if !strings.HasPrefix(hash, "pbkdf2-sha256$") {
		t.Errorf("o hash deveria começar com pbkdf2-sha256$, veio %q", hash)
	}
	if strings.Contains(hash, "lojista123") {
		t.Error("o hash não pode conter a senha")
	}
}

func TestSenhaCertaConfere(t *testing.T) {
	hash, err := GerarHash("lojista123")
	if err != nil {
		t.Fatalf("GerarHash falhou: %v", err)
	}

	if !ConferirSenha("lojista123", hash) {
		t.Error("a senha certa deveria conferir com o próprio hash")
	}
}

func TestSenhaErradaNaoConfere(t *testing.T) {
	hash, err := GerarHash("lojista123")
	if err != nil {
		t.Fatalf("GerarHash falhou: %v", err)
	}

	for _, senha := range []string{"lojista124", "Lojista123", "", "lojista123 "} {
		if ConferirSenha(senha, hash) {
			t.Errorf("a senha %q não deveria conferir", senha)
		}
	}
}

func TestSaltDiferenteACadaHash(t *testing.T) {
	primeiro, err := GerarHash("vendedor123")
	if err != nil {
		t.Fatalf("GerarHash falhou: %v", err)
	}
	segundo, err := GerarHash("vendedor123")
	if err != nil {
		t.Fatalf("GerarHash falhou: %v", err)
	}

	if primeiro == segundo {
		t.Error("a mesma senha gerou o mesmo hash duas vezes: o salt não está mudando")
	}
	if !ConferirSenha("vendedor123", primeiro) || !ConferirSenha("vendedor123", segundo) {
		t.Error("os dois hashes deveriam conferir com a senha")
	}
}

func TestHashQuebradoNaoConfere(t *testing.T) {
	hashesQuebrados := map[string]string{
		"vazio":                   "",
		"abc":                     "abc",
		"texto qualquer":          "isso-nao-e-um-hash",
		"senha em texto puro":     "lojista123",
		"faltando partes":         "pbkdf2-sha256$600000$c2FsdA",
		"algoritmo desconhecido":  "md5$600000$c2FsdA$aGFzaA",
		"iterações não numéricas": "pbkdf2-sha256$muitas$c2FsdA$aGFzaA",
		"iterações zeradas":       "pbkdf2-sha256$0$c2FsdA$aGFzaA",
		"salt fora do base64":     "pbkdf2-sha256$600000$!!!$aGFzaA",
		"hash fora do base64":     "pbkdf2-sha256$600000$c2FsdA$!!!",
	}

	for nome, hash := range hashesQuebrados {
		if ConferirSenha("lojista123", hash) {
			t.Errorf("%s: um hash quebrado não deveria conferir", nome)
		}
	}
}
