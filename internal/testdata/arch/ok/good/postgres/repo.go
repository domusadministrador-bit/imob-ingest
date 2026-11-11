package postgres

import (
	"time"

	"github.com/jackc/pgx/v5"

	"imob/internal/good"
	"imob/internal/platform/db"
)

var _ pgx.Rows
var _ = good.Run
var _ = db.Open
var _ = time.Now
