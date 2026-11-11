package good

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

var _ mock.Mock
var _ = os.Getenv

func TestX(t *testing.T) { _ = time.Now() }
