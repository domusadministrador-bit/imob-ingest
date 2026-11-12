package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"imob/internal/accounts"
	"imob/internal/platform/db/dbtest"
)

func TestLoginCreatesPersonalOrgOnce(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(dbtest.New(t))

	first, err := repo.Login(ctx, "maria@exemplo.com")
	if err != nil || first.UserID == "" || first.OrgID == "" {
		t.Fatalf("primeiro login = %+v, %v", first, err)
	}
	again, err := repo.Login(ctx, "maria@exemplo.com")
	if err != nil || again != first {
		t.Fatalf("segundo login = %+v, %v; esperado %+v", again, err, first)
	}
	me, err := repo.Me(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	if me.Email != "maria@exemplo.com" || me.OrgKind != "personal" || me.OrgName != accounts.PersonalOrgName || me.Role != "owner" {
		t.Errorf("me = %+v", me)
	}

	other, _ := repo.Login(ctx, "joao@exemplo.com")
	if _, err := repo.Me(ctx, accounts.Identity{UserID: first.UserID, OrgID: other.OrgID}); !errors.Is(err, accounts.ErrNotFound) {
		t.Errorf("Maria não é membro da organização do João: erro = %v", err)
	}
	if _, err := repo.Me(ctx, accounts.Identity{UserID: "x", OrgID: "y"}); !errors.Is(err, accounts.ErrNotFound) {
		t.Errorf("IDs inválidos: erro = %v", err)
	}
}

func TestCodes(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(dbtest.New(t))
	now := time.Now().UTC().Truncate(time.Second)

	if _, err := repo.LatestCode(ctx, "a@b.co", now); !errors.Is(err, accounts.ErrNotFound) {
		t.Fatalf("sem código: erro = %v", err)
	}
	if err := repo.CreateCode(ctx, "a@b.co", "velho", now.Add(-time.Minute)); err != nil { // vencido
		t.Fatal(err)
	}
	if err := repo.CreateCode(ctx, "a@b.co", "novo", now.Add(accounts.CodeTTL)); err != nil {
		t.Fatal(err)
	}
	if n, err := repo.CountCodesSince(ctx, "a@b.co", now.Add(-time.Hour)); err != nil || n != 2 {
		t.Errorf("contagem = %d, %v", n, err)
	}
	c, err := repo.LatestCode(ctx, "a@b.co", now)
	if err != nil || c.Hash != "novo" || c.Attempts != 0 {
		t.Fatalf("código = %+v, %v", c, err)
	}
	if err := repo.AddAttempt(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if c, _ = repo.LatestCode(ctx, "a@b.co", now); c.Attempts != 1 {
		t.Errorf("tentativas = %d", c.Attempts)
	}
	if ok, err := repo.UseCode(ctx, c.ID, now); !ok || err != nil {
		t.Fatalf("primeiro uso = %v, %v", ok, err)
	}
	if ok, _ := repo.UseCode(ctx, c.ID, now); ok {
		t.Error("o código não pode ser usado duas vezes")
	}
	if _, err := repo.LatestCode(ctx, "a@b.co", now); !errors.Is(err, accounts.ErrNotFound) {
		t.Errorf("código usado ainda aparece: erro = %v", err)
	}
}
