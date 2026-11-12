package accounts

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Service é o login por código e a conta.
type Service struct {
	repo  Repository
	mail  Mailer
	codes CodeGenerator
	clock Clock
}

// NewService monta o caso de uso.
func NewService(repo Repository, mail Mailer, codes CodeGenerator, clock Clock) *Service {
	return &Service{repo: repo, mail: mail, codes: codes, clock: clock}
}

// RequestCode manda um código para o e-mail. Responde igual para e-mail com e sem conta:
// a conta nasce no primeiro login.
func (s *Service) RequestCode(ctx context.Context, rawEmail string) error {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	n, err := s.repo.CountCodesSince(ctx, email, now.Add(-time.Hour))
	if err != nil {
		return err
	}
	if n >= MaxCodesPerHour {
		return ErrTooManyCodes
	}
	code := s.codes.NewCode()
	if err := s.repo.CreateCode(ctx, email, HashCode(email, code), now.Add(CodeTTL)); err != nil {
		return err
	}
	subject, body := CodeEmail(code)
	if err := s.mail.Send(ctx, []string{email}, subject, body); err != nil {
		return fmt.Errorf("enviar o código: %w", err)
	}
	return nil
}

// VerifyCode confere o código e devolve quem entrou. Erro, vencimento, reuso e tentativas
// esgotadas dão o mesmo ErrInvalidCode.
func (s *Service) VerifyCode(ctx context.Context, rawEmail, code string) (Identity, error) {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return Identity{}, ErrInvalidCode
	}
	now := s.clock.Now()
	c, err := s.repo.LatestCode(ctx, email, now)
	if errors.Is(err, ErrNotFound) {
		return Identity{}, ErrInvalidCode
	}
	if err != nil {
		return Identity{}, err
	}
	if c.Attempts >= MaxAttempts {
		return Identity{}, ErrInvalidCode
	}
	if !codeMatches(c.Hash, email, code) {
		if err := s.repo.AddAttempt(ctx, c.ID); err != nil {
			return Identity{}, err
		}
		return Identity{}, ErrInvalidCode
	}
	ok, err := s.repo.UseCode(ctx, c.ID, now)
	if err != nil {
		return Identity{}, err
	}
	if !ok {
		return Identity{}, ErrInvalidCode
	}
	return s.repo.Login(ctx, email)
}

// Me devolve os dados de quem está logado.
func (s *Service) Me(ctx context.Context, id Identity) (Me, error) {
	return s.repo.Me(ctx, id)
}
