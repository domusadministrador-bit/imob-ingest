package db

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/platform/clock"
)

var _ pgxpool.Pool
var _ = clock.System
