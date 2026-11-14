package search

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

func TestGetManyKeepsOrderAndSkipsUnknown(t *testing.T) {
	r := NewMockDetailReader(t)
	latest := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	r.EXPECT().LatestListDate(mock.Anything).Return(latest, true, nil).Once()
	r.EXPECT().Listings(mock.Anything, []string{"b", "a", "x"}, latest.Add(-NewWindow)).Return([]DetailRow{
		{Row: Row{ID: "a", City: "ARARUAMA", CityName: "Araruama", District: "CENTRO", FirstSeenOn: latest}, DetailFields: DetailFields{Status: StatusActive}},
		{Row: Row{ID: "b", City: "NITEROI", District: "ICARAI", FromInitialLoad: true}, DetailFields: DetailFields{Status: StatusRemoved}},
	}, nil).Once()

	got, err := NewDetails(r).GetMany(context.Background(), []string{"b", "a", "b", "", "x"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("ordem = %+v", got)
	}
	if got[1].CityLabel != "Araruama" || got[1].DistrictLabel != "Centro" || !got[1].IsNew || got[0].Status != StatusRemoved {
		t.Errorf("detalhe = %+v", got[1])
	}
}

func TestGetManyLimit(t *testing.T) {
	ids := make([]string, MaxBatch+1)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	var fe *FilterError
	if _, err := NewDetails(NewMockDetailReader(t)).GetMany(context.Background(), ids); !errors.As(err, &fe) {
		t.Fatalf("erro = %v, esperado FilterError", err)
	}
}

func TestGetNotFound(t *testing.T) {
	r := NewMockDetailReader(t)
	r.EXPECT().LatestListDate(mock.Anything).Return(time.Time{}, false, nil).Once()
	r.EXPECT().Listings(mock.Anything, []string{"nada"}, mock.Anything).Return(nil, nil).Once()
	if _, err := NewDetails(r).Get(context.Background(), "nada"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("erro = %v", err)
	}
}

func TestEventsCursor(t *testing.T) {
	r := NewMockDetailReader(t)
	r.EXPECT().EventsAfter(mock.Anything, int64(0), 2).Return([]Event{{ID: 7}, {ID: 9}}, nil).Once()
	r.EXPECT().EventsAfter(mock.Anything, int64(9), 2).Return(nil, nil).Once()
	d := NewDetails(r)

	first, err := d.Events(context.Background(), "", 2)
	if err != nil || !first.HasMore || first.NextCursor == "" {
		t.Fatalf("primeira página = %+v, %v", first, err)
	}
	second, err := d.Events(context.Background(), first.NextCursor, 2)
	if err != nil || second.HasMore || second.NextCursor != first.NextCursor {
		t.Fatalf("sem novidade, o cursor fica igual: %+v, %v", second, err)
	}
	var fe *FilterError
	for _, bad := range []string{"%%%", "eA", encodeEventCursor(1)[1:]} {
		if _, err := d.Events(context.Background(), bad, 2); !errors.As(err, &fe) {
			t.Errorf("cursor %q: erro = %v", bad, err)
		}
	}
}

func TestEventsLimit(t *testing.T) {
	r := NewMockDetailReader(t)
	r.EXPECT().EventsAfter(mock.Anything, int64(0), DefaultEvents).Return(nil, nil).Once()
	r.EXPECT().EventsAfter(mock.Anything, int64(0), MaxEvents).Return(nil, nil).Once()
	d := NewDetails(r)
	d.Events(context.Background(), "", 0)
	d.Events(context.Background(), "", MaxEvents*5)
}
