package postgres

import (
	"context"
	"slices"
	"testing"
	"time"

	"imob/db/sqlc"
	"imob/internal/platform/db/dbtest"
	"imob/internal/probe"
)

func TestRepositoryRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(sqlc.New(dbtest.New(t)))

	if _, found, err := repo.LastBlockAt(ctx); err != nil || found {
		t.Fatalf("banco vazio: found = %v, erro %v", found, err)
	}

	day1 := time.Date(2026, 11, 12, 6, 0, 0, 0, time.UTC)
	attempts := []probe.Attempt{
		{At: day1, UF: "AC", URL: "https://x/AC", SourceIP: "203.0.113.7", HTTPStatus: 200, Bytes: 900,
			ContentType: "text/csv", Valid: true, Latency: 1500 * time.Millisecond},
		{At: day1.Add(10 * time.Second), UF: "AL", URL: "https://x/AL", SourceIP: "203.0.113.7",
			Latency: 90 * time.Second, Error: "tempo esgotado"},
		{At: day1.Add(20 * time.Second), UF: "AM", URL: "https://x/AM", HTTPStatus: 302,
			Blocked: true, Latency: 40 * time.Millisecond, Error: "bloqueio"},
		{At: day1.Add(24 * time.Hour), UF: "AC", URL: "https://x/AC", HTTPStatus: 200, Valid: true},
	}
	for _, a := range attempts {
		if err := repo.Save(ctx, a); err != nil {
			t.Fatalf("salvar %s: %v", a.UF, err)
		}
	}

	got, err := repo.Attempts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, attempts) {
		t.Errorf("ida e volta pelo banco mudou as tentativas:\n got %+v\nwant %+v", got, attempts)
	}

	last, found, err := repo.LastBlockAt(ctx)
	if err != nil || !found || !last.Equal(attempts[2].At) {
		t.Errorf("último bloqueio = %v (found %v, erro %v), esperado %v", last, found, err, attempts[2].At)
	}

	ufs, err := repo.ProbedUFs(ctx, day1, day1.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"AC", "AL", "AM"}; !slices.Equal(ufs, want) {
		t.Errorf("UFs sondadas no dia 1 = %v, esperado %v", ufs, want)
	}
	ufs, _ = repo.ProbedUFs(ctx, day1.Add(24*time.Hour), day1.Add(48*time.Hour))
	if want := []string{"AC"}; !slices.Equal(ufs, want) {
		t.Errorf("UFs sondadas no dia 2 = %v, esperado %v", ufs, want)
	}
}
