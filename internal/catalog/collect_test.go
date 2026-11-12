package catalog

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/stretchr/testify/mock"
)

// 04:30 de 12/11/2026 em Brasília.
var collectAt = time.Date(2026, 11, 12, 7, 30, 0, 0, time.UTC)

type collectMocks struct {
	apply  *MockFileApplier
	fetch  *MockFetcher
	raw    *MockRawStore
	repo   *MockRepository
	runs   *MockRunRepository
	notify *MockNotifier
	clock  *MockClock
	c      *Collector
	sleeps []time.Duration
	runsOK []Run // tentativas gravadas
}

func newCollectMocks(t *testing.T, ufs ...string) *collectMocks {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	m := &collectMocks{apply: NewMockFileApplier(t), fetch: NewMockFetcher(t), raw: NewMockRawStore(t),
		repo: NewMockRepository(t), runs: NewMockRunRepository(t), notify: NewMockNotifier(t), clock: NewMockClock(t)}
	now := collectAt
	m.clock.EXPECT().Now().RunAndReturn(func() time.Time { now = now.Add(time.Second); return now }).Maybe()
	m.clock.EXPECT().Sleep(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, d time.Duration) error {
		m.sleeps = append(m.sleeps, d)
		return nil
	}).Maybe()
	m.runs.EXPECT().RecordRun(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, r Run) error {
		m.runsOK = append(m.runsOK, r)
		return nil
	}).Maybe()
	m.c = NewCollector(m.apply, m.fetch, m.raw, m.repo, m.runs, m.notify, m.clock, ufs, loc)
	return m
}

// noBreaker: nenhum bloqueio recente, nem no banco nem no arquivo do coletor.
func (m *collectMocks) noBreaker() {
	m.runs.EXPECT().LastBlockAt(mock.Anything).Return(time.Time{}, false, nil).Once()
	m.raw.EXPECT().CollectorBlockedUntil(mock.Anything, mock.Anything).Return(time.Time{}, false, nil).Once()
}

// today define as tentativas já feitas hoje para uma UF.
func (m *collectMocks) today(uf string, runs ...Run) {
	start := time.Date(2026, 11, 12, 3, 0, 0, 0, time.UTC) // 00:00 de Brasília
	m.runs.EXPECT().RunsBetween(mock.Anything, uf, mock.MatchedBy(func(t time.Time) bool { return t.Equal(start) }), mock.Anything).
		Return(runs, nil).Once()
}

// yesterday define as tentativas de ontem para uma UF.
func (m *collectMocks) yesterday(uf string, runs ...Run) {
	start := time.Date(2026, 11, 11, 3, 0, 0, 0, time.UTC)
	m.runs.EXPECT().RunsBetween(mock.Anything, uf, mock.MatchedBy(func(t time.Time) bool { return t.Equal(start) }), mock.Anything).
		Return(runs, nil).Once()
}

func valid(uf string) FetchResult {
	return FetchResult{HTTPStatus: 200, Body: []byte("lista de " + uf), Outcome: OutcomeValid, ListDate: day(12)}
}

// expectStore: a lista válida é guardada (nova ou não), registrada e aplicada.
func (m *collectMocks) expectStore(uf string, created bool) {
	f := SourceFile{SHA256: "sha-" + uf, UF: uf, ListDate: day(12), Path: uf + "/x.csv"}
	m.raw.EXPECT().Save(mock.Anything, uf, day(12), []byte("lista de "+uf)).Return(f, created, nil).Once()
	m.repo.EXPECT().RegisterSourceFile(mock.Anything, mock.MatchedBy(func(s SourceFile) bool { return s.SHA256 == f.SHA256 && !s.CollectedAt.IsZero() })).Return(nil).Once()
	m.apply.EXPECT().ApplyFile(mock.Anything, mock.MatchedBy(func(s SourceFile) bool { return s.SHA256 == f.SHA256 })).
		Return(ApplyResult{Applied: created, Rows: 10}, nil).Once()
}

func statuses(results []UFResult) string {
	var out []string
	for _, r := range results {
		out = append(out, r.UF+":"+r.Status)
	}
	return strings.Join(out, " ")
}

func TestCollectDailyAllValid(t *testing.T) {
	m := newCollectMocks(t, "AC", "AL", "AM")
	m.noBreaker()
	for _, uf := range []string{"AC", "AL", "AM"} {
		m.today(uf)
		m.fetch.EXPECT().Fetch(mock.Anything, uf).Return(valid(uf)).Once()
		m.expectStore(uf, true)
	}
	results, err := m.c.RunDaily(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := statuses(results); got != "AC:ok AL:ok AM:ok" {
		t.Errorf("resultado = %s", got)
	}
	if len(m.sleeps) != 2 || m.sleeps[0] != RequestInterval || m.sleeps[1] != RequestInterval {
		t.Errorf("esperas = %v, esperado duas de 10 s", m.sleeps)
	}
	if len(m.runsOK) != 3 || m.runsOK[0].SHA256 != "sha-AC" || m.runsOK[0].Rows != 10 {
		t.Errorf("tentativas gravadas = %+v", m.runsOK)
	}
}

func TestCollectStopsAtFirstBlock(t *testing.T) {
	m := newCollectMocks(t, "AC", "AL", "AM")
	m.noBreaker()
	m.today("AC")
	m.fetch.EXPECT().Fetch(mock.Anything, "AC").Return(valid("AC")).Once()
	m.expectStore("AC", true)
	m.today("AL")
	m.fetch.EXPECT().Fetch(mock.Anything, "AL").Return(FetchResult{HTTPStatus: 302, Outcome: OutcomeBlocked, Err: errors.New("redirecionamento")}).Once()
	m.notify.EXPECT().Notify(mock.Anything, mock.MatchedBy(func(s string) bool { return strings.Contains(s, "AL") }), mock.Anything).Return(nil).Once()
	// Sem expectativa para AM: qualquer requisição depois do bloqueio faz o teste falhar.

	results, err := m.c.RunDaily(context.Background())
	if !errors.Is(err, ErrBlocked) {
		t.Fatalf("erro = %v, esperado ErrBlocked", err)
	}
	if got := statuses(results); got != "AC:ok AL:blocked" {
		t.Errorf("resultado = %s", got)
	}
	if last := m.runsOK[len(m.runsOK)-1]; last.Status != RunBlocked || last.HTTPStatus != 302 || last.Error == "" {
		t.Errorf("bloqueio gravado = %+v", last)
	}
}

func TestCollectSuspendedByRecentBlock(t *testing.T) {
	m := newCollectMocks(t, "AC")
	m.runs.EXPECT().LastBlockAt(mock.Anything).Return(collectAt.Add(-23*time.Hour), true, nil).Once()
	if _, err := m.c.RunDaily(context.Background()); !errors.Is(err, ErrSuspended) {
		t.Errorf("erro = %v, esperado ErrSuspended", err)
	}
}

func TestCollectSuspendedByCollectorFile(t *testing.T) {
	m := newCollectMocks(t, "AC")
	m.runs.EXPECT().LastBlockAt(mock.Anything).Return(collectAt.Add(-25*time.Hour), true, nil).Once()
	m.raw.EXPECT().CollectorBlockedUntil(mock.Anything, mock.Anything).Return(collectAt.Add(time.Hour), true, nil).Once()
	if _, err := m.c.RunUF(context.Background(), "AC"); !errors.Is(err, ErrSuspended) {
		t.Errorf("erro = %v, esperado ErrSuspended", err)
	}
}

func TestCollectRetriesOnceAfter30s(t *testing.T) {
	m := newCollectMocks(t, "AC")
	m.noBreaker()
	m.today("AC")
	m.fetch.EXPECT().Fetch(mock.Anything, "AC").Return(FetchResult{HTTPStatus: 502, Outcome: OutcomeFailed, Err: errors.New("HTTP 502")}).Once()
	m.fetch.EXPECT().Fetch(mock.Anything, "AC").Return(valid("AC")).Once()
	m.expectStore("AC", true)

	results, err := m.c.RunUF(context.Background(), "AC")
	if err != nil || statuses(results) != "AC:ok" {
		t.Fatalf("resultado = %s, erro %v", statuses(results), err)
	}
	if len(m.sleeps) != 1 || m.sleeps[0] != RetryWait {
		t.Errorf("esperas = %v, esperado uma de 30 s", m.sleeps)
	}
	if len(m.runsOK) != 2 || m.runsOK[0].Status != RunFailed || m.runsOK[0].Error != "HTTP 502" {
		t.Errorf("tentativas = %+v", m.runsOK)
	}
}

// No máximo 2 tentativas por UF por dia, contando as que já estão no banco.
func TestCollectRespectsDailyCap(t *testing.T) {
	m := newCollectMocks(t, "AC", "AL")
	m.noBreaker()
	m.today("AC", Run{UF: "AC", Status: RunFailed})
	m.fetch.EXPECT().Fetch(mock.Anything, "AC").Return(FetchResult{Outcome: OutcomeFailed, Err: errors.New("tempo esgotado")}).Once()
	m.today("AL", Run{UF: "AL", Status: RunFailed}, Run{UF: "AL", Status: RunFailed})
	// AL já tem duas tentativas: nenhuma requisição.

	results, err := m.c.RunUF(context.Background(), "AC")
	if err != nil || statuses(results) != "AC:failed" {
		t.Fatalf("AC: %s, %v", statuses(results), err)
	}
	m.noBreaker()
	results, err = m.c.RunUF(context.Background(), "AL")
	if err != nil || statuses(results) != "AL:capped" {
		t.Errorf("AL: %s, %v", statuses(results), err)
	}
}

func TestCollectSkipsUFAlreadyCollectedToday(t *testing.T) {
	m := newCollectMocks(t, "AC", "AL")
	m.noBreaker()
	m.today("AC", Run{UF: "AC", Status: RunUnchanged})
	m.today("AL")
	m.fetch.EXPECT().Fetch(mock.Anything, "AL").Return(valid("AL")).Once()
	m.expectStore("AL", false)

	results, err := m.c.RunDaily(context.Background())
	if err != nil || statuses(results) != "AC:skipped AL:unchanged" {
		t.Errorf("resultado = %s, erro %v", statuses(results), err)
	}
	if len(m.sleeps) != 0 {
		t.Errorf("esperas = %v; a UF pulada não conta como requisição", m.sleeps)
	}
}

func TestCollectDailyNotifiesTwoDaysOfFailure(t *testing.T) {
	m := newCollectMocks(t, "AC", "AL")
	m.noBreaker()
	fail := FetchResult{HTTPStatus: 502, Outcome: OutcomeFailed, Err: errors.New("HTTP 502")}
	m.today("AC")
	m.fetch.EXPECT().Fetch(mock.Anything, "AC").Return(fail).Twice()
	m.today("AL")
	m.fetch.EXPECT().Fetch(mock.Anything, "AL").Return(fail).Twice()
	m.yesterday("AC", Run{UF: "AC", Status: RunFailed}, Run{UF: "AC", Status: RunFailed})
	m.yesterday("AL", Run{UF: "AL", Status: RunFailed}, Run{UF: "AL", Status: RunOK})
	m.notify.EXPECT().Notify(mock.Anything, mock.Anything, mock.MatchedBy(func(body string) bool {
		return strings.Contains(body, "- AC") && !strings.Contains(body, "- AL")
	})).Return(nil).Once()

	if _, err := m.c.RunDaily(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCollectDoesNotRecordRequestInterruptedByUs(t *testing.T) {
	m := newCollectMocks(t, "AC")
	m.noBreaker()
	m.today("AC")
	ctx, cancel := context.WithCancel(context.Background())
	m.fetch.EXPECT().Fetch(mock.Anything, "AC").RunAndReturn(func(context.Context, string) FetchResult {
		cancel()
		return FetchResult{Outcome: OutcomeFailed, Err: context.Canceled}
	}).Once()

	if _, err := m.c.RunUF(ctx, "AC"); !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v", err)
	}
	if len(m.runsOK) != 0 {
		t.Errorf("tentativa interrompida foi gravada: %+v", m.runsOK)
	}
}
