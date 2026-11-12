package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/accounts"
	accountspg "imob/internal/accounts/postgres"
	"imob/internal/platform/clock"
	"imob/internal/platform/config"
	"imob/internal/platform/mail"
	"imob/internal/platform/random"
	"imob/internal/platform/session"
	"imob/internal/saved"
	savedpg "imob/internal/saved/postgres"
)

// newAccounts monta o login. Sem SMTP (só no desenvolvimento; em produção a configuração
// exige SMTP_ADDR), o código vai para o log.
func newAccounts(e env, pool *pgxpool.Pool) *accounts.Service {
	var mailer accounts.Mailer = devMailer{e.log}
	if e.cfg.SMTPAddr != "" {
		mailer = mail.NewSMTP(e.cfg.SMTPAddr, e.cfg.SMTPUser, e.cfg.SMTPPassword, e.cfg.MailFrom)
	}
	return accounts.NewService(accountspg.NewRepository(pool), mailer, random.Codes{}, clock.System{})
}

func newSaved(pool *pgxpool.Pool) *saved.Service {
	return saved.NewService(savedpg.NewRepository(pool))
}

func newSessions(cfg config.Config, pool *pgxpool.Pool) *session.Manager {
	return session.New(pool, cfg.Env != config.EnvDevelopment)
}

// devMailer escreve o e-mail no log. Só existe no desenvolvimento sem SMTP.
type devMailer struct{ log *slog.Logger }

func (m devMailer) Send(_ context.Context, to []string, subject, body string) error {
	m.log.Warn("e-mail não enviado (sem SMTP_ADDR, só no desenvolvimento)", "para", to, "assunto", subject, "texto", body)
	return nil
}

// orgScopes lê a organização ativa da sessão e confere, a cada pedido, que o usuário ainda
// é membro: quem foi removido perde o acesso na hora.
type orgScopes struct {
	sessions *session.Manager
	accounts *accounts.Service
}

func (o orgScopes) Current(ctx context.Context) (saved.Scope, bool, error) {
	userID, orgID, ok := o.sessions.Identity(ctx)
	if !ok {
		return saved.Scope{}, false, nil
	}
	_, err := o.accounts.Me(ctx, accounts.Identity{UserID: userID, OrgID: orgID})
	if errors.Is(err, accounts.ErrNotFound) {
		return saved.Scope{}, false, nil
	}
	if err != nil {
		return saved.Scope{}, false, err
	}
	return saved.Scope{OrgID: orgID, UserID: userID}, true, nil
}
