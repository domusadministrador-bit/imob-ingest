package health

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

var checkedAt = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

func newService(t *testing.T, pingErr error) *Service {
	db := NewMockPinger(t)
	db.EXPECT().
		Ping(mock.MatchedBy(func(ctx context.Context) bool {
			_, hasDeadline := ctx.Deadline()
			return hasDeadline // a espera pelo banco tem limite
		})).
		Return(pingErr).
		Once()
	clock := NewMockClock(t)
	clock.EXPECT().Now().Return(checkedAt).Once()
	return NewService(db, clock)
}

func TestCheckReportsOK(t *testing.T) {
	report := newService(t, nil).Check(context.Background())
	want := Report{Status: StatusOK, Database: StatusOK, CheckedAt: checkedAt}
	if report != want {
		t.Errorf("Check = %+v, esperado %+v", report, want)
	}
	if !report.Ready() {
		t.Error("relatório ok deveria estar pronto")
	}
}

func TestCheckReportsDatabaseDown(t *testing.T) {
	cause := errors.New("conexão recusada")
	report := newService(t, cause).Check(context.Background())
	if report.Status != StatusDown || report.Database != StatusDown || report.Ready() {
		t.Errorf("Check = %+v, esperado down", report)
	}
	if !errors.Is(report.Err, cause) {
		t.Errorf("motivo = %v, esperado %v", report.Err, cause)
	}
	if !report.CheckedAt.Equal(checkedAt) {
		t.Errorf("hora = %v, esperado a do relógio", report.CheckedAt)
	}
}
