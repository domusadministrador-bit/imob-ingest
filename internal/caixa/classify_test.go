package caixa

import (
	"errors"
	"testing"
)

func TestClassify(t *testing.T) {
	body := sample(t)
	cases := []struct {
		name     string
		status   int
		location string
		body     []byte
		want     Outcome
		wantErr  error
	}{
		{"lista válida", 200, "", body, OutcomeValid, nil},
		{"redirecionamento", 302, "https://validate.perfdrive.com/x", nil, OutcomeBlocked, ErrBlocked},
		{"HTML no lugar da lista", 200, "", []byte("<html>aguarde</html>"), OutcomeBlocked, ErrBlocked},
		{"erro do servidor", 502, "", []byte("Bad Gateway"), OutcomeFailed, nil},
		{"conteúdo que não é lista", 200, "", []byte("a;b;c\n"), OutcomeFailed, ErrInvalid},
	}
	for _, c := range cases {
		got, meta, err := Classify(c.status, c.location, c.body)
		if got != c.want {
			t.Errorf("%s: resultado %s, esperado %s (erro %v)", c.name, got, c.want, err)
		}
		if c.wantErr != nil && !errors.Is(err, c.wantErr) {
			t.Errorf("%s: erro %v, esperado %v", c.name, err, c.wantErr)
		}
		if got == OutcomeValid && (err != nil || meta.Rows != 5) {
			t.Errorf("%s: meta %+v, erro %v", c.name, meta, err)
		}
		if got != OutcomeValid && err == nil {
			t.Errorf("%s: resultado não válido sem motivo", c.name)
		}
	}
}
