package accounts

import (
	"context"
	"time"
)

// Repository guarda códigos, usuários e organizações.
type Repository interface {
	CountCodesSince(ctx context.Context, email string, since time.Time) (int, error)
	CreateCode(ctx context.Context, email, hash string, expiresAt time.Time) error
	// LatestCode devolve o código mais recente, não usado e não vencido; ErrNotFound se não há.
	LatestCode(ctx context.Context, email string, now time.Time) (Code, error)
	AddAttempt(ctx context.Context, codeID int64) error
	// UseCode marca o código como usado; false se outro pedido já usou.
	UseCode(ctx context.Context, codeID int64, at time.Time) (bool, error)
	// Login devolve o usuário e a organização pessoal. No primeiro acesso, cria os dois
	// (e o vínculo de dono) numa transação.
	Login(ctx context.Context, email string) (Identity, error)
	// Me devolve a conta; ErrNotFound se o usuário não é mais membro da organização.
	Me(ctx context.Context, id Identity) (Me, error)
}

// Mailer envia e-mail.
type Mailer interface {
	Send(ctx context.Context, to []string, subject, body string) error
}

// CodeGenerator sorteia o código de 6 dígitos.
type CodeGenerator interface {
	NewCode() string
}

// Clock dá a hora.
type Clock interface {
	Now() time.Time
}
