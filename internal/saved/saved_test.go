package saved

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
)

func TestServiceRefusesEmptyScope(t *testing.T) {
	svc := NewService(NewMockRepository(t)) // o repositório não pode ser chamado
	ctx := context.Background()
	for _, scope := range []Scope{{}, {OrgID: "o"}, {UserID: "u"}} {
		if _, err := svc.List(ctx, scope); !errors.Is(err, ErrNoScope) {
			t.Errorf("List(%+v) = %v", scope, err)
		}
		if err := svc.Save(ctx, scope, "l"); !errors.Is(err, ErrNoScope) {
			t.Errorf("Save(%+v) = %v", scope, err)
		}
		if err := svc.Remove(ctx, scope, "l"); !errors.Is(err, ErrNoScope) {
			t.Errorf("Remove(%+v) = %v", scope, err)
		}
	}
}

func TestServicePassesScope(t *testing.T) {
	repo := NewMockRepository(t)
	scope := Scope{OrgID: "o1", UserID: "u1"}
	repo.EXPECT().Save(mock.Anything, scope, "l1").Return(nil).Once()
	repo.EXPECT().Remove(mock.Anything, scope, "l1").Return(ErrNotFound).Once()
	repo.EXPECT().List(mock.Anything, scope).Return([]Item{{ListingID: "l1", City: "ARARUAMA", CityName: "Araruama", District: "CENTRO (MORRO GRANDE)"}}, nil).Once()
	svc := NewService(repo)
	ctx := context.Background()
	if err := svc.Save(ctx, scope, "l1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Remove(ctx, scope, "l1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Remove = %v", err)
	}
	items, err := svc.List(ctx, scope)
	if err != nil || len(items) != 1 {
		t.Fatalf("List = %v, %v", items, err)
	}
	if items[0].CityLabel != "Araruama" || items[0].DistrictLabel != "Centro (Morro Grande)" {
		t.Errorf("nomes = %q, %q", items[0].CityLabel, items[0].DistrictLabel)
	}
}
