// CAMADA: Service
// RESPONSABILIDADE: gerar o hash da senha e conferir uma senha contra o hash guardado.
// SITUACAO: implementada.

package service

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// O hash usa PBKDF2 com SHA-256, da biblioteca padrão do Go (crypto/pbkdf2,
// nativo desde o Go 1.24). Ele repete o SHA-256 600 mil vezes de propósito,
// a recomendação da OWASP para o PBKDF2-SHA256: conferir uma senha leva uma
// fração de segundo, mas tentar milhões de senhas num hash vazado fica caro demais.
const (
	algoritmoDaSenha = "pbkdf2-sha256"
	iteracoes        = 600_000
	tamanhoDoSalt    = 16 // bytes aleatórios, novos a cada hash
	tamanhoDoHash    = 32 // bytes do resultado (o tamanho do SHA-256)
)

// O texto guardado na coluna senha_hash tem 4 partes separadas por "$":
//
//	pbkdf2-sha256$600000$<salt em base64>$<hash em base64>
//
// O salt e o número de iterações vão junto porque o ConferirSenha precisa
// deles para refazer a conta. O salt não é segredo: ele só garante que duas
// pessoas com a mesma senha tenham hashes diferentes. E, como cada hash diz
// com quantas iterações foi feito, dá para aumentar esse número no futuro sem
// invalidar as senhas antigas.
var base64DaSenha = base64.RawStdEncoding

// GerarHash devolve o texto que vai para a coluna senha_hash. A senha nunca é
// guardada: só este hash.
func GerarHash(senha string) (string, error) {
	salt := make([]byte, tamanhoDoSalt)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash, err := pbkdf2.Key(sha256.New, senha, salt, iteracoes, tamanhoDoHash)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s$%d$%s$%s",
		algoritmoDaSenha,
		iteracoes,
		base64DaSenha.EncodeToString(salt),
		base64DaSenha.EncodeToString(hash),
	), nil
}

// ConferirSenha diz se a senha digitada é a mesma que gerou o hash guardado.
// Hash em formato errado devolve false, nunca derruba a API.
func ConferirSenha(senha, hashGuardado string) bool {
	partes := strings.Split(hashGuardado, "$")
	if len(partes) != 4 || partes[0] != algoritmoDaSenha {
		return false
	}

	// As iterações do hash guardado, que podem ser diferentes da constante atual.
	iteracoesGuardadas, err := strconv.Atoi(partes[1])
	if err != nil || iteracoesGuardadas <= 0 {
		return false
	}

	salt, err := base64DaSenha.DecodeString(partes[2])
	if err != nil || len(salt) == 0 {
		return false
	}

	esperado, err := base64DaSenha.DecodeString(partes[3])
	if err != nil || len(esperado) == 0 {
		return false
	}

	// Refaz a conta com o mesmo salt e as mesmas iterações do hash guardado.
	calculado, err := pbkdf2.Key(sha256.New, senha, salt, iteracoesGuardadas, len(esperado))
	if err != nil {
		return false
	}

	// ConstantTimeCompare leva o mesmo tempo acerte ou erre. Um "==" pararia no
	// primeiro byte diferente, e medir esse tempo ajudaria a adivinhar o hash.
	return subtle.ConstantTimeCompare(calculado, esperado) == 1
}
