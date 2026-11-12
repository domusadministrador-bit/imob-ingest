package accounts

import (
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	for in, want := range map[string]string{
		"  Maria@Exemplo.com.br ": "maria@exemplo.com.br",
		"a@b.co":                  "a@b.co",
	} {
		if got, err := NormalizeEmail(in); err != nil || got != want {
			t.Errorf("%q = %q, %v; esperado %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "maria", "@exemplo.com", "maria@", "maria@exemplo", "maria@.com", "a@b@c.com", "a b@c.com", "a@c.com."} {
		if _, err := NormalizeEmail(in); err != ErrInvalidEmail {
			t.Errorf("%q deveria ser inválido, veio %v", in, err)
		}
	}
}

func TestHashCode(t *testing.T) {
	h := HashCode("a@b.co", "123456")
	if h == "123456" || len(h) != 64 {
		t.Fatalf("hash = %q", h)
	}
	if HashCode("a@b.co", " 123456 ") != h {
		t.Error("espaços em volta do código deveriam ser ignorados")
	}
	if HashCode("c@d.co", "123456") == h {
		t.Error("o mesmo código de outra pessoa não pode ter o mesmo hash")
	}
	if !codeMatches(h, "a@b.co", "123456") || codeMatches(h, "a@b.co", "123457") {
		t.Error("comparação errada")
	}
}

func TestCodeEmailCarriesCode(t *testing.T) {
	subject, body := CodeEmail("042917")
	for _, s := range []string{subject, body} {
		if !strings.Contains(s, "042917") {
			t.Errorf("código ausente em %q", s)
		}
	}
}
