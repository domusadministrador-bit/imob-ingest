package caixahttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"imob/internal/caixa"
)

func TestFetchClassifiesResponses(t *testing.T) {
	body := sample(t)
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    caixa.Outcome
		wantErr error
	}{
		{"lista válida", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/csv")
			w.Write(body)
		}, caixa.OutcomeValid, nil},
		{"página de desafio", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("<html>Radware Bot Manager</html>"))
		}, caixa.OutcomeBlocked, caixa.ErrBlocked},
		{"HTML genérico", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("<!doctype html><p>Aguarde</p>"))
		}, caixa.OutcomeBlocked, caixa.ErrBlocked},
		{"proibido", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Forbidden", http.StatusForbidden)
		}, caixa.OutcomeBlocked, caixa.ErrBlocked},
		{"redirecionamento", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://validate.perfdrive.com/x", http.StatusFound)
		}, caixa.OutcomeBlocked, caixa.ErrBlocked},
		{"erro do servidor", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
		}, caixa.OutcomeFailed, nil},
		{"conteúdo que não é lista", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("a;b;c\n"))
		}, caixa.OutcomeFailed, caixa.ErrInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server := httptest.NewServer(c.handler)
			defer server.Close()

			resp := Fetch(context.Background(), NewHTTPClient(), server.URL+"/listaweb/", "RJ", "ImobBot/teste")
			if resp.Outcome != c.want {
				t.Errorf("resultado = %s, esperado %s (erro: %v)", resp.Outcome, c.want, resp.Err)
			}
			if c.wantErr != nil && !errors.Is(resp.Err, c.wantErr) {
				t.Errorf("erro = %v, esperado %v", resp.Err, c.wantErr)
			}
			if resp.Outcome == caixa.OutcomeValid {
				if resp.Err != nil || resp.Meta.Rows != 5 || resp.Meta.GeneratedOn != "2026-11-06" || resp.ContentType != "text/csv" {
					t.Errorf("resposta válida incompleta: %+v", resp)
				}
			} else if resp.Err == nil {
				t.Error("resposta não válida precisa de motivo")
			}
			if resp.URL != server.URL+"/listaweb/Lista_imoveis_RJ.csv" {
				t.Errorf("URL = %s", resp.URL)
			}
		})
	}
}

func TestFetchSendsUserAgentAndDoesNotFollowRedirects(t *testing.T) {
	var followed bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		followed = true
	}))
	defer target.Close()

	var agent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer server.Close()

	resp := Fetch(context.Background(), NewHTTPClient(), server.URL, "SP", "ImobBot/0.1 (contato: x)")
	if followed {
		t.Error("o redirecionamento foi seguido")
	}
	if agent != "ImobBot/0.1 (contato: x)" {
		t.Errorf("user-agent = %q", agent)
	}
	if resp.HTTPStatus != http.StatusFound || resp.Outcome != caixa.OutcomeBlocked {
		t.Errorf("resposta = %+v", resp)
	}
}

func TestFetchNetworkError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close() // nada escutando nesse endereço

	resp := Fetch(context.Background(), NewHTTPClient(), url, "AC", "ImobBot/teste")
	if resp.Outcome != caixa.OutcomeFailed || resp.HTTPStatus != 0 || resp.Err == nil {
		t.Errorf("resposta = %+v, esperado falha sem status HTTP", resp)
	}
}

func sample(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile("../testdata/Lista_imoveis_RJ_amostra.csv")
	if err != nil {
		t.Fatal(err)
	}
	return body
}
