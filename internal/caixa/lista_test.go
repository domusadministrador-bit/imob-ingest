package caixa

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func sample(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "Lista_imoveis_RJ_amostra.csv"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestValidateAcceptsRealSample(t *testing.T) {
	meta, err := Validate(sample(t))
	if err != nil {
		t.Fatalf("amostra real recusada: %v", err)
	}
	if meta.GeneratedOn != "2026-11-06" {
		t.Errorf("data de geração = %q, esperado 2026-11-06", meta.GeneratedOn)
	}
	if meta.Rows != 5 {
		t.Errorf("imóveis = %d, esperado 5", meta.Rows)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]string{
		"html":           "<html><body>Access denied</body></html>",
		"vazio":          "",
		"sem assinatura": "a;b;c\n1;2;3\n",
		"sem imóveis":    "\n Lista de Imóveis da Caixa;;Data de geração:;06/11/2026\n N° do imóvel;UF;Modalidade de venda;Link de acesso\n\n",
		"sem data":       "\n Lista de Imóveis da Caixa\n N° do imóvel;UF;Modalidade de venda;Link de acesso\n\n 1;RJ;Venda;https://x/?hdnimovel=1\n",
	}
	for name, body := range cases {
		if _, err := Validate([]byte(body)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: erro = %v, esperado ErrInvalid", name, err)
		}
	}
}

func TestLooksBlocked(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		location string
		body     string
		want     bool
	}{
		{"lista normal", 200, "", string("Lista de Im"), false},
		{"redirecionamento", 302, "https://validate.perfdrive.com/x", "", true},
		{"página de desafio", 200, "", "<html>Radware Bot Manager Captcha</html>", true},
		{"erro do servidor", 502, "", "Bad Gateway", false},
		{"erro do servidor em HTML", 502, "", "<html><body>502 Bad Gateway</body></html>", false},
		{"HTML genérico no lugar da lista", 200, "", "<html><body>Acesso negado</body></html>", true},
		{"HTML com doctype e espaços", 200, "", "\r\n  <!DOCTYPE html><title>Aguarde</title>", true},
		{"HTML depois de linha vazia", 200, "", "\n\n<HTML><body>x</body></HTML>", true},
		{"proibido", 403, "", "Forbidden", true},
		{"excesso de requisições", 429, "", "Too Many Requests", true},
		{"não encontrado", 404, "", "Not Found", false},
	}
	for _, c := range cases {
		if got := LooksBlocked(c.status, c.location, []byte(c.body)); got != c.want {
			t.Errorf("%s: LooksBlocked = %v, esperado %v", c.name, got, c.want)
		}
	}
}
