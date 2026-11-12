package savedhttp

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/mock"

	applog "imob/internal/platform/log"
	"imob/internal/saved"
)

var scope = saved.Scope{OrgID: "o1", UserID: "u1"}

func setup(t *testing.T, loggedIn bool) (*mockservice, humatest.TestAPI) {
	svc, sc := newMockservice(t), newMockscopes(t)
	sc.EXPECT().Current(mock.Anything).Return(scope, loggedIn, nil).Maybe()
	_, api := humatest.New(t)
	New(svc, sc, applog.Discard()).Register(api)
	return svc, api
}

func TestRequiresLogin(t *testing.T) {
	_, api := setup(t, false) // o serviço não pode ser chamado
	for _, code := range []int{api.Get("/saved").Code, api.Put("/saved/l1").Code, api.Delete("/saved/l1").Code} {
		if code != http.StatusUnauthorized {
			t.Errorf("sem login: %d, esperado 401", code)
		}
	}
}

func TestList(t *testing.T) {
	svc, api := setup(t, true)
	area, lat, lon := int64(5201), -22.8, -42.3
	removed := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	svc.EXPECT().List(mock.Anything, scope).Return([]saved.Item{{
		ListingID: "l1", CaixaID: "844", UF: "RJ", CityLabel: "Araruama", DistrictLabel: "Centro", PriceCents: 6496297,
		PropertyType: "house", SaleMode: "direct_online", AreaDM2: &area, ListingStatus: saved.ListingRemoved,
		RemovedOn: &removed, Lat: &lat, Lon: &lon, Precision: "district",
	}}, nil).Once()

	resp := api.Get("/saved")
	var body struct{ Items []SavedListing }
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || resp.Code != http.StatusOK {
		t.Fatalf("%d %s", resp.Code, resp.Body.String())
	}
	got := body.Items[0]
	if got.City != "Araruama" || got.District != "Centro" || *got.AreaM2 != 52.01 || got.RemovedOn != "2026-11-08" ||
		got.ListingStatus != "removed" || got.Location == nil || got.Location.Precision != "district" {
		t.Errorf("item = %+v", got)
	}
}

func TestSaveAndRemoveErrors(t *testing.T) {
	svc, api := setup(t, true)
	svc.EXPECT().Save(mock.Anything, scope, "l1").Return(nil).Once()
	svc.EXPECT().Save(mock.Anything, scope, "nada").Return(saved.ErrListingNotFound).Once()
	svc.EXPECT().Remove(mock.Anything, scope, "l2").Return(saved.ErrNotFound).Once()
	svc.EXPECT().Remove(mock.Anything, scope, "l3").Return(errors.New("banco fora")).Once()

	for _, c := range []struct {
		name string
		code int
		want int
	}{
		{"salvar", api.Put("/saved/l1").Code, http.StatusNoContent},
		{"salvar inexistente", api.Put("/saved/nada").Code, http.StatusNotFound},
		{"remover o que não está salvo", api.Delete("/saved/l2").Code, http.StatusNotFound},
		{"falha do banco", api.Delete("/saved/l3").Code, http.StatusInternalServerError},
	} {
		if c.code != c.want {
			t.Errorf("%s: %d, esperado %d", c.name, c.code, c.want)
		}
	}
}
