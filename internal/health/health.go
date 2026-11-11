// Package health diz se o sistema está pronto para atender.
//
// É o módulo de referência das camadas (AGENTS.md, seção 5): domínio e caso de uso no
// mesmo pacote, portas em ports.go, e dois adaptadores de entrada, http/ e jobs/.
package health

import (
	"context"
	"time"
)

// Status de uma verificação.
type Status string

const (
	StatusOK   Status = "ok"
	StatusDown Status = "down"
)

// pingTimeout limita a espera pelo banco: uma verificação lenta é uma verificação falha.
const pingTimeout = 2 * time.Second

// Report é o resultado de uma verificação.
type Report struct {
	Status    Status
	Database  Status
	CheckedAt time.Time
	// Err é o motivo da falha, para o log. Nunca vai para a resposta pública.
	Err error
}

// Ready informa se o sistema pode receber tráfego.
func (r Report) Ready() bool { return r.Status == StatusOK }

// Service executa a verificação.
type Service struct {
	db    Pinger
	clock Clock
}

// NewService monta o caso de uso com as portas.
func NewService(db Pinger, clock Clock) *Service {
	return &Service{db: db, clock: clock}
}

// Check verifica as dependências. Nunca devolve erro: a falha faz parte do relatório.
func (s *Service) Check(ctx context.Context) Report {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	report := Report{Status: StatusOK, Database: StatusOK}
	if err := s.db.Ping(ctx); err != nil {
		report.Status = StatusDown
		report.Database = StatusDown
		report.Err = err
	}
	report.CheckedAt = s.clock.Now()
	return report
}
