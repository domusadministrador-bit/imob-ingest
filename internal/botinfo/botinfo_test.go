package botinfo

import (
	"errors"
	"strings"
	"testing"
)

// Sem URL, o User-Agent é idêntico ao que o coletor enviava antes deste pacote existir,
// para não mudar a identidade do robô no meio da coleta diária.
func TestUserAgentWithoutURLMatchesCollectorHistory(t *testing.T) {
	bot, err := New(" equipe@exemplo.com ", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "ImobBot/0.1 (coleta diaria da lista publica; contato: equipe@exemplo.com)"
	if got := bot.UserAgent(); got != want {
		t.Errorf("UserAgent = %q\nesperado    %q", got, want)
	}
}

func TestUserAgentWithURL(t *testing.T) {
	bot, err := New("equipe@exemplo.com", "https://exemplo.com/robo")
	if err != nil {
		t.Fatal(err)
	}
	want := "ImobBot/0.1 (+https://exemplo.com/robo; coleta diaria da lista publica; contato: equipe@exemplo.com)"
	if got := bot.UserAgent(); got != want {
		t.Errorf("UserAgent = %q\nesperado    %q", got, want)
	}
	if bot.Contact() != "equipe@exemplo.com" || bot.InfoURL() != "https://exemplo.com/robo" {
		t.Errorf("campos = %q, %q", bot.Contact(), bot.InfoURL())
	}
}

func TestNewRejects(t *testing.T) {
	cases := []struct {
		name, contact, url string
		want               error
	}{
		{"sem contato", "", "", ErrNoContact},
		{"contato só com espaços", "   ", "", ErrNoContact},
		{"quebra de linha no contato", "a@b.com\r\nX-Injetado: 1", "", ErrBadContact},
		{"acento no contato", "joão@exemplo.com", "", ErrBadContact},
		{"parêntese no contato", "a@b.com)", "", ErrBadContact},
		{"contato longo demais", strings.Repeat("a", 201), "", ErrBadContact},
		{"URL sem esquema", "a@b.com", "exemplo.com/robo", ErrBadInfoURL},
		{"URL de outro esquema", "a@b.com", "ftp://exemplo.com/robo", ErrBadInfoURL},
	}
	for _, c := range cases {
		if _, err := New(c.contact, c.url); !errors.Is(err, c.want) {
			t.Errorf("%s: erro = %v, esperado %v", c.name, err, c.want)
		}
	}
}
