package probe

import (
	"errors"
	"slices"
	"testing"
	"time"
	_ "time/tzdata"
)

func brasilia(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestNewAttempt(t *testing.T) {
	at := time.Date(2026, 11, 12, 6, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		result FetchResult
		want   Attempt
	}{
		{
			"lista válida",
			FetchResult{URL: "u", HTTPStatus: 200, ContentType: "text/csv", Bytes: 900, Outcome: OutcomeValid},
			Attempt{At: at, UF: "RJ", URL: "u", SourceIP: "203.0.113.7", HTTPStatus: 200, ContentType: "text/csv", Bytes: 900, Valid: true, Latency: time.Second},
		},
		{
			"bloqueio",
			FetchResult{URL: "u", HTTPStatus: 302, Outcome: OutcomeBlocked, Err: errors.New("desafio")},
			Attempt{At: at, UF: "RJ", URL: "u", SourceIP: "203.0.113.7", HTTPStatus: 302, Blocked: true, Latency: time.Second, Error: "desafio"},
		},
		{
			"falha sem resposta",
			FetchResult{URL: "u", Outcome: OutcomeFailed, Err: errors.New("tempo esgotado")},
			Attempt{At: at, UF: "RJ", URL: "u", SourceIP: "203.0.113.7", Latency: time.Second, Error: "tempo esgotado"},
		},
	}
	for _, c := range cases {
		if got := NewAttempt("RJ", "203.0.113.7", at, time.Second, c.result); got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}

	if got := NewAttempt("RJ", "", at, -time.Second, FetchResult{Outcome: OutcomeValid}); got.Latency != 0 {
		t.Errorf("latência negativa (relógio voltou) deveria virar zero, veio %v", got.Latency)
	}
}

func TestSuspension(t *testing.T) {
	now := time.Date(2026, 11, 12, 6, 0, 0, 0, time.UTC)
	if _, suspended := Suspension(time.Time{}, false, now); suspended {
		t.Error("sem bloqueio registrado não há suspensão")
	}
	until, suspended := Suspension(now.Add(-23*time.Hour), true, now)
	if !suspended || !until.Equal(now.Add(time.Hour)) {
		t.Errorf("bloqueio há 23 h: suspenso = %v até %v", suspended, until)
	}
	if _, suspended := Suspension(now.Add(-24*time.Hour), true, now); suspended {
		t.Error("bloqueio há exatamente 24 h já não suspende")
	}
}

func TestDayUsesBrasilia(t *testing.T) {
	loc := brasilia(t)
	// 02:30 UTC de 12/11 ainda é 23:30 de 11/11 em Brasília.
	at := time.Date(2026, 11, 12, 2, 30, 0, 0, time.UTC)
	if got := Day(at, loc); got != "2026-11-11" {
		t.Errorf("Day = %s, esperado 2026-11-11", got)
	}
	start, end := DayBounds(at, loc)
	if want := time.Date(2026, 11, 11, 3, 0, 0, 0, time.UTC); !start.Equal(want) {
		t.Errorf("início = %v, esperado %v", start.UTC(), want)
	}
	if end.Sub(start) != 24*time.Hour {
		t.Errorf("o dia tem %v", end.Sub(start))
	}
}

func TestPendingKeepsOrder(t *testing.T) {
	got := Pending([]string{"AC", "AL", "AM", "AP"}, []string{"AM", "AC"})
	if want := []string{"AL", "AP"}; !slices.Equal(got, want) {
		t.Errorf("Pending = %v, esperado %v", got, want)
	}
	if got := Pending([]string{"AC"}, []string{"AC"}); len(got) != 0 {
		t.Errorf("tudo sondado: Pending = %v", got)
	}
}
