package clock

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNowIsUTC(t *testing.T) {
	if loc := (System{}).Now().Location(); loc != time.UTC {
		t.Errorf("Now() em %v, esperado UTC", loc)
	}
}

func TestSleepStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := (System{}).Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v, esperado context.Canceled", err)
	}
	if time.Since(start) > time.Second {
		t.Error("Sleep não respeitou o cancelamento")
	}
}

func TestSleepWaits(t *testing.T) {
	if err := (System{}).Sleep(context.Background(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
}
