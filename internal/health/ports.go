package health

import (
	"context"
	"time"
)

// Pinger confere se o banco responde.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Clock dá a hora da verificação.
type Clock interface {
	Now() time.Time
}
