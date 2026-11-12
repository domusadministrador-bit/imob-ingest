// Package accounts é o login e a conta: código de 6 dígitos por e-mail, organização
// pessoal no primeiro acesso e os dados de quem está logado (docs/06-etapas-mvp.md,
// Etapa 4, tarefa 2).
package accounts

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

const (
	// CodeTTL é a validade do código.
	CodeTTL = 15 * time.Minute
	// MaxAttempts é quantas vezes um código pode ser digitado errado antes de valer nada.
	MaxAttempts = 5
	// MaxCodesPerHour limita os pedidos de código por e-mail.
	MaxCodesPerHour = 5
	// PersonalOrgName é o nome da organização criada no primeiro login.
	PersonalOrgName = "Conta pessoal"
)

var (
	// ErrInvalidEmail: o texto não parece um e-mail.
	ErrInvalidEmail = errors.New("e-mail inválido")
	// ErrInvalidCode: código errado, vencido, já usado ou com tentativas esgotadas. A
	// mensagem é a mesma para todos os casos.
	ErrInvalidCode = errors.New("código inválido ou vencido")
	// ErrTooManyCodes: pedidos demais para o mesmo e-mail na última hora.
	ErrTooManyCodes = errors.New("muitos pedidos de código")
	// ErrNotFound: o que se procurou não existe.
	ErrNotFound = errors.New("não encontrado")
)

// Identity é quem está logado e em qual organização. Vai para a sessão.
type Identity struct {
	UserID string
	OrgID  string
}

// Me são os dados da conta logada.
type Me struct {
	UserID  string
	Email   string
	Name    string
	OrgID   string
	OrgKind string // personal ou agency
	OrgName string
	Role    string // owner, admin ou member
}

// Code é um código guardado.
type Code struct {
	ID       int64
	Hash     string
	Attempts int
}

// NormalizeEmail tira espaços e maiúsculas e recusa o que não parece e-mail.
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || len(email) > 254 || strings.ContainsAny(email, " \t\r\n<>,;") ||
		strings.Contains(domain, "@") || !strings.Contains(domain, ".") ||
		strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// HashCode é o que fica no banco no lugar do código. O e-mail entra no hash para o mesmo
// código de duas pessoas não ter o mesmo valor guardado.
func HashCode(email, code string) string {
	sum := sha256.Sum256([]byte(email + ":" + strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}

// codeMatches compara em tempo constante.
func codeMatches(stored, email, code string) bool {
	return subtle.ConstantTimeCompare([]byte(stored), []byte(HashCode(email, code))) == 1
}

// CodeEmail é o texto do e-mail com o código.
func CodeEmail(code string) (subject, body string) {
	return "Seu código de acesso ao Imob: " + code,
		"Seu código de acesso ao Imob é:\n\n" + code + "\n\n" +
			"Ele vale por 15 minutos e só pode ser usado uma vez.\n" +
			"Se você não pediu este código, ignore esta mensagem: sem o código, ninguém entra na sua conta.\n"
}
