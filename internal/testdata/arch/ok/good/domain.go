package good

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("não encontrado")

const Interval = 10 * time.Second
