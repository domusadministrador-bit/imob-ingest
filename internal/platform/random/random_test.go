package random

import (
	"regexp"
	"testing"
)

func TestNewCode(t *testing.T) {
	six := regexp.MustCompile(`^\d{6}$`)
	seen := map[string]bool{}
	for range 200 {
		c := Codes{}.NewCode()
		if !six.MatchString(c) {
			t.Fatalf("código %q não tem 6 dígitos", c)
		}
		seen[c] = true
	}
	if len(seen) < 190 {
		t.Errorf("só %d códigos diferentes em 200", len(seen))
	}
}
