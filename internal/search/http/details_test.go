package searchhttp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/mock"

	"imob/internal/search"
)

func detailsAPI(t *testing.T) (*mockdetailer, humatest.TestAPI) {
	svc := newMockdetailer(t)
	_, api := humatest.New(t)
	NewDetails(svc).Register(api)
	return svc, api
}

func TestGetListing(t *testing.T) {
	svc, api := detailsAPI(t)
	removed := time.Date(2026, 11, 7, 0, 0, 0, 0, time.UTC)
	total := int64(8000)
	svc.EXPECT().Get(mock.Anything, "l1").Return(search.Detail{
		Summary: search.Summary{Row: search.Row{ID: "l1", CaixaID: "844", UF: "RJ", City: "ARARUAMA", District: "CENTRO", PropertyType: "house", SaleMode: "online",
			AreaTotalDM2: &total, FirstSeenOn: removed}, CityLabel: "Araruama", DistrictLabel: "Centro"},
		DetailFields: search.DetailFields{Address: "RUA A, N. 1", Status: search.StatusRemoved, RemovedOn: &removed, LastSeenOn: removed},
	}, nil).Once()
	svc.EXPECT().Get(mock.Anything, "nada").Return(search.Detail{}, search.ErrNotFound).Once()

	resp := api.Get("/listings/l1")
	var body ListingDetail
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || resp.Code != http.StatusOK {
		t.Fatalf("%d %s", resp.Code, resp.Body.String())
	}
	if body.ID != "l1" || body.City != "ARARUAMA" || body.CityLabel != "Araruama" || body.District != "CENTRO" || body.Status != "removed" || *body.RemovedOn != "2026-11-07" ||
		*body.AreaTotalM2 != 80 || body.Address != "RUA A, N. 1" {
		t.Errorf("detalhe = %+v", body)
	}
	if resp := api.Get("/listings/nada"); resp.Code != http.StatusNotFound {
		t.Errorf("inexistente: %d", resp.Code)
	}
}

func TestBatch(t *testing.T) {
	svc, api := detailsAPI(t)
	svc.EXPECT().GetMany(mock.Anything, []string{"a", "b"}).Return([]search.Detail{{Summary: search.Summary{Row: search.Row{ID: "b"}}}}, nil).Once()
	svc.EXPECT().GetMany(mock.Anything, mock.Anything).Return(nil, &search.FilterError{Field: "ids", Reason: "no máximo 100"}).Once()

	resp := api.Get("/listings/batch?ids=a,%20b")
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"id":"b"`) {
		t.Fatalf("%d %s", resp.Code, resp.Body.String())
	}
	if resp := api.Get("/listings/batch?ids=muitos"); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("acima do limite: %d", resp.Code)
	}
}

func TestHistoryAndEvents(t *testing.T) {
	svc, api := detailsAPI(t)
	day := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	svc.EXPECT().History(mock.Anything, "l1").Return(search.History{
		Entries: []search.HistoryEntry{{ListDate: day, PriceCents: 100, DiscountBP: 5000, SaleMode: "online"}},
		Events:  []search.Event{{ListingID: "l1", Kind: "price_down", ListDate: day, Detail: json.RawMessage(`{"from":120,"to":100}`)}},
	}, nil).Once()
	svc.EXPECT().Events(mock.Anything, "c1", 500).Return(search.EventPage{
		Events: []search.Event{{ListingID: "l1", Kind: "removed", ListDate: day, RecordedAt: day}}, NextCursor: "c2", HasMore: false,
	}, nil).Once()

	resp := api.Get("/listings/l1/history")
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"detail":{"from":120,"to":100}`) ||
		!strings.Contains(resp.Body.String(), `"list_date":"2026-11-08"`) {
		t.Fatalf("histórico: %d %s", resp.Code, resp.Body.String())
	}
	resp = api.Get("/events?cursor=c1")
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"next_cursor":"c2"`) ||
		!strings.Contains(resp.Body.String(), `"kind":"removed"`) || !strings.Contains(resp.Body.String(), `"detail":{}`) {
		t.Fatalf("feed: %d %s", resp.Code, resp.Body.String())
	}
}
