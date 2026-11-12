package geo

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
)

func TestBuildQuality(t *testing.T) {
	q := BuildQuality([]PrecisionCount{
		{UF: "SP", Precision: PrecisionNumber, Listings: 6},
		{UF: "RJ", Precision: PrecisionStreet, Listings: 2},
		{UF: "RJ", Precision: PrecisionDistrict, Listings: 1},
		{UF: "SP", Precision: PrecisionCity, Listings: 1},
		{UF: "RJ", Precision: PrecisionNone, Listings: 3},
		{UF: "SP", Precision: PrecisionNumberApprox, Listings: 1},
	}, map[string]int{"pending": 4})

	if len(q.UFs) != 2 || q.UFs[0].UF != "RJ" || q.UFs[1].UF != "SP" {
		t.Fatalf("UFs fora de ordem: %+v", q.UFs)
	}
	rj, sp := q.UFs[0], q.UFs[1]
	if rj.Total != 6 || rj.Pinpoint != 2 || rj.ByLevel[PrecisionNone] != 3 {
		t.Errorf("RJ: %+v", rj)
	}
	if sp.Total != 8 || sp.Pinpoint != 7 {
		t.Errorf("SP: %+v", sp)
	}
	if q.Total.Total != 14 || q.Total.Pinpoint != 9 || q.Total.ByLevel[PrecisionNumber] != 6 {
		t.Errorf("total: %+v", q.Total)
	}
	if q.Queue["pending"] != 4 {
		t.Errorf("fila: %+v", q.Queue)
	}
}

func TestPinpointPercent(t *testing.T) {
	for _, c := range []struct {
		pinpoint, total int
		want            float64
	}{{0, 0, 0}, {7, 8, 87.5}, {2, 3, 66.6}, {70, 100, 70}} {
		if got := (QualityRow{Pinpoint: c.pinpoint, Total: c.total}).PinpointPercent(); got != c.want {
			t.Errorf("%d de %d: %v, esperado %v", c.pinpoint, c.total, got, c.want)
		}
	}
}

func TestAdminQualityStopsOnError(t *testing.T) {
	r := NewMockQualityReader(t)
	r.EXPECT().PrecisionCounts(mock.Anything).Return(nil, errors.New("banco fora")).Once()
	if _, err := NewAdmin(r).Quality(context.Background()); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestAdminQuality(t *testing.T) {
	r := NewMockQualityReader(t)
	r.EXPECT().PrecisionCounts(mock.Anything).Return([]PrecisionCount{{UF: "GO", Precision: PrecisionStreet, Listings: 5}}, nil).Once()
	r.EXPECT().QueueCounts(mock.Anything).Return(map[string]int{"done": 5}, nil).Once()
	q, err := NewAdmin(r).Quality(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if q.Total.Pinpoint != 5 || q.Queue["done"] != 5 {
		t.Errorf("%+v", q)
	}
}
