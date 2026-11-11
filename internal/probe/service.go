package probe

import (
	"context"
	"fmt"
	"time"
)

// Service executa uma passada do teste e monta o relatório.
type Service struct {
	fetcher  ListFetcher
	repo     Repository
	clock    Clock
	ufs      []string
	loc      *time.Location
	sourceIP string
}

// NewService monta o caso de uso. ufs é a lista completa, na ordem de coleta; loc é o
// fuso que define o "dia" do teste (Brasília); sourceIP vai em cada tentativa.
func NewService(fetcher ListFetcher, repo Repository, clock Clock, ufs []string, loc *time.Location, sourceIP string) *Service {
	return &Service{fetcher: fetcher, repo: repo, clock: clock, ufs: ufs, loc: loc, sourceIP: sourceIP}
}

// RunResult resume uma passada.
type RunResult struct {
	Valid, Failed, Blocked int
	// Skipped são as UFs que já tinham tentativa no dia.
	Skipped int
}

// Run faz uma passada pelas UFs ainda não sondadas no dia: uma requisição por UF, sem
// nova tentativa, com RequestInterval entre elas. Para no primeiro bloqueio (ErrBlocked)
// e não faz requisição nenhuma durante a suspensão de 24 horas (ErrSuspended).
func (s *Service) Run(ctx context.Context) (RunResult, error) {
	now := s.clock.Now()
	last, found, err := s.repo.LastBlockAt(ctx)
	if err != nil {
		return RunResult{}, err
	}
	if until, suspended := Suspension(last, found, now); suspended {
		return RunResult{}, fmt.Errorf("%w até %s", ErrSuspended, until.In(s.loc).Format("02/01/2006 15:04"))
	}

	start, end := DayBounds(now, s.loc)
	probed, err := s.repo.ProbedUFs(ctx, start, end)
	if err != nil {
		return RunResult{}, err
	}
	pending := Pending(s.ufs, probed)
	result := RunResult{Skipped: len(s.ufs) - len(pending)}

	for i, uf := range pending {
		if i > 0 {
			if err := s.clock.Sleep(ctx, RequestInterval); err != nil {
				return result, err
			}
		}
		started := s.clock.Now()
		fetched := s.fetcher.Fetch(ctx, uf)
		if err := ctx.Err(); err != nil {
			return result, err // interrompido por nós, não pela Caixa: não registra
		}
		attempt := NewAttempt(uf, s.sourceIP, started, s.clock.Now().Sub(started), fetched)
		if err := s.repo.Save(ctx, attempt); err != nil {
			return result, err
		}
		switch fetched.Outcome {
		case OutcomeValid:
			result.Valid++
		case OutcomeBlocked:
			result.Blocked++
			return result, fmt.Errorf("%w em %s", ErrBlocked, uf)
		default:
			result.Failed++
		}
	}
	return result, nil
}

// Report calcula o resultado do teste com todas as tentativas registradas.
func (s *Service) Report(ctx context.Context) (Summary, error) {
	attempts, err := s.repo.Attempts(ctx)
	if err != nil {
		return Summary{}, err
	}
	return Summarize(attempts, s.ufs, s.loc), nil
}
