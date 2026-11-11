package legacy

import (
	"net/http"
	"os"
	"time"
)

var _ = http.Get
var _ = os.Getenv

func Now() time.Time { return time.Now() }
