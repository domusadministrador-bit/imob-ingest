package probe

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

var allUFs = []string{
	"AC", "AL", "AM", "AP", "BA", "CE", "DF", "ES", "GO", "MA", "MG", "MS", "MT", "PA",
	"PB", "PE", "PI", "PR", "RJ", "RN", "RO", "RR", "RS", "SC", "SE", "SP", "TO",
}

// 03:00 de 12/11/2026 em Brasília.
var runAt = time.Date(2026, 11, 12, 6, 0, 0, 0, time.UTC)

type mocks struct {
	fetcher *MockListFetcher
	repo    *MockRepository
	clock   *MockClock
	svc     *Service
}

// newMocks monta o serviço; o relógio avança 1 s a cada leitura.
func newMocks(t *testing.T, ufs []string) mocks {
	m := mocks{
		fetcher: NewMockListFetcher(t),
		repo:    NewMockRepository(t),
		clock:   NewMockClock(t),
	}
	now := runAt
	m.clock.EXPECT().Now().RunAndReturn(func() time.Time {
		current := now
		now = now.Add(time.Second)
		return current
	}).Maybe()
	m.svc = NewService(m.fetcher, m.repo, m.clock, ufs, brasilia(t), "203.0.113.7")
	return m
}

func (m mocks) noBlockAndNothingProbed() {
	m.repo.EXPECT().LastBlockAt(mock.Anything).Return(time.Time{}, false, nil).Once()
	m.repo.EXPECT().ProbedUFs(mock.Anything, mock.Anything, mock.Anything).Return(nil, nil).Once()
}

func TestRunFullPass(t *testing.T) {
	m := newMocks(t, allUFs)
	m.noBlockAndNothingProbed()
	var fetched []string
	m.fetcher.EXPECT().Fetch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, uf string) FetchResult {
		fetched = append(fetched, uf)
		return FetchResult{URL: "u/" + uf, HTTPStatus: 200, Outcome: OutcomeValid}
	}).Times(27)
	m.repo.EXPECT().Save(mock.Anything, mock.MatchedBy(func(a Attempt) bool {
		return a.Valid && a.SourceIP == "203.0.113.7" && a.Latency == time.Second
	})).Return(nil).Times(27)
	m.clock.EXPECT().Sleep(mock.Anything, RequestInterval).Return(nil).Times(26)

	result, err := m.svc.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result != (RunResult{Valid: 27}) {
		t.Errorf("resultado = %+v", result)
	}
	if fmt.Sprint(fetched) != fmt.Sprint(allUFs) {
		t.Errorf("ordem das UFs = %v", fetched)
	}
}

func TestRunStopsAtFirstBlock(t *testing.T) {
	m := newMocks(t, allUFs)
	m.noBlockAndNothingProbed()
	m.fetcher.EXPECT().Fetch(mock.Anything, "AC").Return(FetchResult{Outcome: OutcomeValid}).Once()
	m.fetcher.EXPECT().Fetch(mock.Anything, "AL").Return(FetchResult{Outcome: OutcomeFailed, Err: errors.New("HTTP 502")}).Once()
	m.fetcher.EXPECT().Fetch(mock.Anything, "AM").Return(FetchResult{Outcome: OutcomeBlocked, HTTPStatus: 302, Err: errors.New("bloqueio")}).Once()
	m.repo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Times(3)
	m.clock.EXPECT().Sleep(mock.Anything, RequestInterval).Return(nil).Times(2)

	result, err := m.svc.Run(context.Background())
	if !errors.Is(err, ErrBlocked) {
		t.Fatalf("erro = %v, esperado ErrBlocked", err)
	}
	if result != (RunResult{Valid: 1, Failed: 1, Blocked: 1}) {
		t.Errorf("resultado = %+v", result)
	}
	// Nenhuma requisição depois do bloqueio: o mock falha se Fetch for chamado para AP.
}

func TestRunRefusesDuringSuspension(t *testing.T) {
	m := newMocks(t, allUFs)
	m.repo.EXPECT().LastBlockAt(mock.Anything).Return(runAt.Add(-23*time.Hour), true, nil).Once()

	_, err := m.svc.Run(context.Background())
	if !errors.Is(err, ErrSuspended) {
		t.Fatalf("erro = %v, esperado ErrSuspended", err)
	}
	// Sem expectativa de Fetch nem de Save: qualquer requisição faria o teste falhar.
}

func TestRunAfterSuspensionExpires(t *testing.T) {
	m := newMocks(t, []string{"AC"})
	m.repo.EXPECT().LastBlockAt(mock.Anything).Return(runAt.Add(-25*time.Hour), true, nil).Once()
	m.repo.EXPECT().ProbedUFs(mock.Anything, mock.Anything, mock.Anything).Return(nil, nil).Once()
	m.fetcher.EXPECT().Fetch(mock.Anything, "AC").Return(FetchResult{Outcome: OutcomeValid}).Once()
	m.repo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Once()

	if _, err := m.svc.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRunSkipsUFsAlreadyProbedToday(t *testing.T) {
	m := newMocks(t, []string{"AC", "AL", "AM"})
	m.repo.EXPECT().LastBlockAt(mock.Anything).Return(time.Time{}, false, nil).Once()
	start := time.Date(2026, 11, 12, 3, 0, 0, 0, time.UTC) // 00:00 de 12/11 em Brasília
	m.repo.EXPECT().ProbedUFs(mock.Anything, mock.MatchedBy(func(from time.Time) bool { return from.Equal(start) }),
		mock.MatchedBy(func(to time.Time) bool { return to.Equal(start.Add(24 * time.Hour)) })).
		Return([]string{"AC", "AL"}, nil).Once()
	m.fetcher.EXPECT().Fetch(mock.Anything, "AM").Return(FetchResult{Outcome: OutcomeValid}).Once()
	m.repo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Once()

	result, err := m.svc.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result != (RunResult{Valid: 1, Skipped: 2}) {
		t.Errorf("resultado = %+v", result)
	}
}

func TestRunStopsWhenCanceledDuringWait(t *testing.T) {
	m := newMocks(t, []string{"AC", "AL"})
	m.noBlockAndNothingProbed()
	m.fetcher.EXPECT().Fetch(mock.Anything, "AC").Return(FetchResult{Outcome: OutcomeValid}).Once()
	m.repo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Once()
	m.clock.EXPECT().Sleep(mock.Anything, RequestInterval).Return(context.Canceled).Once()

	if _, err := m.svc.Run(context.Background()); !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v, esperado context.Canceled", err)
	}
}

// Uma requisição interrompida por nós (Ctrl+C, encerramento) não conta como tentativa:
// se contasse, a UF seria pulada pelo resto do dia.
func TestRunDoesNotSaveRequestInterruptedByUs(t *testing.T) {
	m := newMocks(t, []string{"AC"})
	m.noBlockAndNothingProbed()
	ctx, cancel := context.WithCancel(context.Background())
	m.fetcher.EXPECT().Fetch(mock.Anything, "AC").RunAndReturn(func(context.Context, string) FetchResult {
		cancel()
		return FetchResult{Outcome: OutcomeFailed, Err: context.Canceled}
	}).Once()

	if _, err := m.svc.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v, esperado context.Canceled", err)
	}
}

func TestRunPropagatesRepositoryError(t *testing.T) {
	m := newMocks(t, allUFs)
	boom := errors.New("banco fora")
	m.repo.EXPECT().LastBlockAt(mock.Anything).Return(time.Time{}, false, boom).Once()
	if _, err := m.svc.Run(context.Background()); !errors.Is(err, boom) {
		t.Errorf("erro = %v, esperado %v", err, boom)
	}
}

func TestReport(t *testing.T) {
	m := newMocks(t, threeUFs)
	m.repo.EXPECT().Attempts(mock.Anything).Return(fullDays(2, threeUFs), nil).Once()
	s, err := m.svc.Report(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.ValidPairs != 6 || s.TotalPairs != 6 {
		t.Errorf("relatório = %d/%d", s.ValidPairs, s.TotalPairs)
	}
}
