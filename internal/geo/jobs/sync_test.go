package geojobs

import (
	"context"
	"errors"
	"testing"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/mock"

	"imob/internal/geo"
	applog "imob/internal/platform/log"
)

func TestWorkCallsSync(t *testing.T) {
	s := newMocksyncer(t)
	s.EXPECT().Sync(mock.Anything).Return(geo.SyncReport{Queued: 3}, nil).Once()
	if err := NewSyncWorker(s, applog.Discard()).Work(context.Background(), &river.Job[SyncArgs]{}); err != nil {
		t.Fatal(err)
	}

	boom := errors.New("banco fora")
	s = newMocksyncer(t)
	s.EXPECT().Sync(mock.Anything).Return(geo.SyncReport{}, boom).Once()
	if err := NewSyncWorker(s, applog.Discard()).Work(context.Background(), &river.Job[SyncArgs]{}); !errors.Is(err, boom) {
		t.Errorf("erro = %v", err)
	}
}
