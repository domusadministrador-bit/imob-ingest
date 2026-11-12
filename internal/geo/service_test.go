package geo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

func TestSync(t *testing.T) {
	repo, clock := NewMockRepository(t), NewMockClock(t)
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	clock.EXPECT().Now().Return(now).Once()
	repo.EXPECT().RequeueStuck(mock.Anything, now.Add(-time.Hour)).Return(1, nil).Once()
	repo.EXPECT().ListingsToQueue(mock.Anything, batchSize).Return([]ListingAddress{
		{ID: "a", UF: "RJ", City: "ARARUAMA", Address: "RUA A, N. 1"},
		{ID: "b", UF: "RJ", City: "ARARUAMA", Address: "RUA B, N. SN"},
	}, nil).Once()
	repo.EXPECT().QueueJobs(mock.Anything, mock.MatchedBy(func(jobs []Job) bool {
		return len(jobs) == 2 && jobs[0].ListingID == "a" && jobs[0].Input.Logradouro == "RUA A"
	})).Return(nil).Once()
	repo.EXPECT().FinishedJobs(mock.Anything, batchSize).Return([]FinishedJob{
		{ListingID: "a", Result: []byte(`{"lat":-22.8,"lon":-42.3,"precisao":"numero"}`)},
		{ListingID: "b", Failed: true},
	}, nil).Once()
	repo.EXPECT().ApplyLocations(mock.Anything, mock.MatchedBy(func(locs []Location) bool {
		return len(locs) == 2 && locs[0].Precision == PrecisionNumber && locs[1].Precision == PrecisionNone
	})).Return(nil).Once()

	rep, err := NewService(repo, clock).Sync(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep != (SyncReport{Queued: 2, Applied: 2, Requeued: 1}) {
		t.Errorf("relatório = %+v", rep)
	}
}

func TestSyncStopsOnError(t *testing.T) {
	repo, clock := NewMockRepository(t), NewMockClock(t)
	clock.EXPECT().Now().Return(time.Now()).Once()
	boom := errors.New("banco fora")
	repo.EXPECT().RequeueStuck(mock.Anything, mock.Anything).Return(0, nil).Once()
	repo.EXPECT().ListingsToQueue(mock.Anything, mock.Anything).Return(nil, boom).Once()
	if _, err := NewService(repo, clock).Sync(context.Background()); !errors.Is(err, boom) {
		t.Errorf("erro = %v", err)
	}
}
